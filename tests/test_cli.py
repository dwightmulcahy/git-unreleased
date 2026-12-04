import importlib.machinery
import importlib.util
import json
import runpy
import subprocess
import sys
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from unittest.mock import Mock

import pytest

PATH = Path(__file__).resolve().parents[1] / 'git-unreleased'
loader = importlib.machinery.SourceFileLoader('git_unreleased', str(PATH))
spec = importlib.util.spec_from_loader(loader.name, loader)
cli = importlib.util.module_from_spec(spec)
loader.exec_module(cli)
REPO = {'name': 'demo', 'full_name': 'alice/demo', 'default_branch': 'main',
        'owner': {'login': 'alice'}, 'archived': False, 'fork': False}


@pytest.mark.parametrize('message,kind', [
    ('feat: new', 'feature'), ('fix!: incompatible', 'breaking'),
    ('fix: bug', 'fix'), ('chore(deps): update', 'dependency'),
    ('docs: readme', 'docs'), ('ci: workflow', 'ci'), ('test: case', 'test'),
    ('refactor: cleanup', 'refactor'), ('style: format', 'style'),
    ('build: package', 'build'), ('chore: misc', 'chore'), ('merge', 'other'),
    ('fix: bug\n\nBREAKING CHANGE: api', 'breaking'), ('', 'other')])
def test_classify(message, kind):
    assert cli.classify(message) == kind


@pytest.mark.parametrize('tag,kind,expected', [
    ('v1.2.3', 'breaking', 'v2.0.0'), ('1.2.3', 'feature', '1.3.0'),
    ('v1.2.3', 'fix', 'v1.2.4'), ('v1.2.3', 'docs', 'review'),
    ('latest', 'fix', '-')])
def test_version(tag, kind, expected):
    assert cli.suggest_version(tag, [{'category': kind}]) == expected


def comparison(ahead=1, behind=0):
    return {'ahead_by': ahead, 'behind_by': behind,
            'status': 'ahead' if ahead else ('behind' if behind else 'identical'),
            'commits': [{'sha': 'abc12345', 'commit': {'message': 'feat: new'}}] if ahead else []}


REAL_GET_OPEN_PRS = cli.get_open_prs


@pytest.fixture(autouse=True)
def empty_prs(monkeypatch):
    monkeypatch.setattr(cli, 'get_open_prs', Mock(return_value=[]))
    monkeypatch.setattr(cli, 'AUTH', {'token': None})  # gh CLI path unless a test opts in


def test_release(monkeypatch):
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[
        {'tag_name': 'v1.0.0', 'published_at': '2025-01-01T00:00:00Z'}, comparison()]))
    result = cli.check_repository(REPO)
    assert result['next_version'] == 'v1.1.0'
    assert result['source'] == 'RELEASE'
    assert result['classification'] == {'feature': 1}


def test_fallback(monkeypatch):
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[RuntimeError('HTTP 404'),
        [[{'name': x} for x in ['v1.2.0', 'v1.10.0', 'v2.0.0-rc.1', 'v3']]], comparison(0)]))
    result = cli.check_repository(REPO)
    assert result['tag'] == 'v1.10.0'
    assert result['status'] == 'IDENTICAL'


def test_no_release(monkeypatch):
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[RuntimeError('HTTP 404'), [[]]]))
    assert cli.check_repository(REPO)['status'] == 'NO RELEASE'


def test_error(monkeypatch):
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=RuntimeError('HTTP 403')))
    assert cli.check_repository(REPO)['status'] == 'ERROR'


def test_paginated_comparison(monkeypatch):
    first = comparison(2)
    extra = {'sha': 'def12345', 'commit': {'message': 'fix: bug'}}
    gh = Mock(side_effect=[{'tag_name': 'v1.0.0'}, first, [{'commits': [extra]}]])
    monkeypatch.setattr(cli, 'gh', gh)
    assert len(cli.check_repository(REPO)['commits']) == 2
    assert gh.call_args.args[1].endswith('?per_page=100&page=2')  # page 1 is not fetched twice


def test_incomplete(monkeypatch):
    first = comparison(2)
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[{'tag_name': 'v1.0.0'}, first, [first]]))
    assert cli.check_repository(REPO)['status'] == 'ERROR'


def test_gh(monkeypatch):
    monkeypatch.setattr(cli.subprocess, 'run', Mock(return_value=Mock(returncode=0, stdout='{"ok": true}')))
    assert cli.gh('api', 'user')['ok']
    monkeypatch.setattr(cli.subprocess, 'run', Mock(return_value=Mock(returncode=1, stderr='failed')))
    with pytest.raises(RuntimeError, match='failed'):
        cli.gh('api', 'user')


def test_repo_pagination(monkeypatch):
    monkeypatch.setattr(cli, 'gh', Mock(return_value=[[REPO], [dict(REPO, owner={'login': 'bob'})]]))
    assert cli.get_repositories('ALICE') == [REPO]


@pytest.mark.parametrize('flags', [[], ['--json'], ['--all'], ['--pending-only'], ['--details', '--links']])
def test_main(monkeypatch, capsys, flags):
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', *flags])
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO]))
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[{'tag_name': 'v1.0.0'}, comparison()]))
    assert cli.main() == 0
    out = capsys.readouterr()
    assert 'Checked 1 repositories' in out.err
    if '--json' in flags:
        assert json.loads(out.out)['summary']['pending'] == 1
    else:
        assert 'demo' in out.out and 'v1.1.0' in out.out


def test_main_failure(monkeypatch):
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice'])
    monkeypatch.setattr(cli, 'get_repositories', Mock(side_effect=RuntimeError('failed')))
    assert cli.main() == 1


def test_filter(monkeypatch):
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', '--repo', 'missing'])
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO]))
    assert cli.main() == 1


def test_progress(monkeypatch, capsys):
    monkeypatch.setattr(cli, 'check_repository', Mock(return_value={'repo': 'demo', 'ahead': 1, 'status': 'AHEAD'}))
    assert len(cli.scan([REPO], 1, True, True)) == 1
    assert 'Pending:' in capsys.readouterr().err


def test_escape():
    assert '\x1b' not in cli.safe_text('\x1b[31m')
    assert cli.paint('x', 'green', True) == '\x1b[92mx\x1b[0m'


def test_executable():
    assert subprocess.check_output([str(PATH), '--version'], text=True).strip().endswith(cli.VERSION)

def test_no_commits():
    assert cli.suggest_version('v1.2.3', []) == '-'


@pytest.mark.parametrize('tag', ['v01.2.3', 'v1.02.3', 'v1.2.03', 'v1.2.3-rc.1', 'v1.2.3+build'])
def test_invalid_versions(tag):
    assert cli.version_tuple(tag) is None


def test_paint_plain():
    assert cli.paint('hello', 'green', False) == 'hello'
    assert cli.paint('\nhello', 'green', False) == '\nhello'


@pytest.mark.parametrize('failure', [OSError('missing gh'), ValueError('invalid JSON'),
    KeyError('missing'), subprocess.TimeoutExpired('gh', 60)])
def test_repository_failures(monkeypatch, failure):
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=failure))
    result = cli.check_repository(REPO)
    assert result['status'] == 'ERROR'
    assert result['error']


@pytest.mark.parametrize('flags', [['--workers', '0'], ['--all', '--pending-only']])
def test_invalid_arguments(monkeypatch, flags):
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', *flags])
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO]))
    with pytest.raises(SystemExit) as exc:
        cli.main()
    assert exc.value.code == 2


def test_owner_discovery_and_empty(monkeypatch, capsys):
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--json'])
    monkeypatch.setattr(cli, 'gh', Mock(return_value={'login': 'alice'}))
    get_repositories = Mock(return_value=[])
    monkeypatch.setattr(cli, 'get_repositories', get_repositories)
    assert cli.main() == 0
    get_repositories.assert_called_once_with('alice')
    result = json.loads(capsys.readouterr().out)
    assert result['summary']['scanned'] == 0


def test_repo_filter_and_exclusions(monkeypatch, capsys):
    archived = dict(REPO, name='archive', archived=True)
    fork = dict(REPO, name='fork', fork=True)
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO, archived, fork]))
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[{'tag_name': 'v1.0.0'}, comparison()]))
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', '--repo', 'ALICE/DEMO', '--json'])
    assert cli.main() == 0
    assert json.loads(capsys.readouterr().out)['summary']['scanned'] == 1


def row(name, status, ahead=0, behind=0):
    return {'repo': name, 'branch': 'main', 'tag': 'v1.0.0', 'ahead': ahead,
            'behind': behind, 'released': '-', 'status': status, 'url': 'https://github.com/alice/demo',
            'error': 'test failure' if status == 'ERROR' else None,
            'source': 'TAG', 'age': '-', 'next_version': '-', 'commits': [],
            'classification': {}, 'open_pr_count': 0, 'open_prs': [], 'pr_error': None}


@pytest.mark.parametrize('flags', [[], ['--json'], ['--all'], ['--pending-only']])
def test_summary_categories(monkeypatch, capsys, flags):
    rows = [row('current', 'IDENTICAL'), row('old', 'BEHIND', behind=2),
            row('missing', 'NO RELEASE'), row('failed', 'ERROR'), row('diverged', 'DIVERGED', 2, 1)]
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', *flags])
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO] * len(rows)))
    monkeypatch.setattr(cli, 'scan', Mock(return_value=rows))
    assert cli.main() == 1
    out = capsys.readouterr().out
    if '--json' in flags:
        assert json.loads(out)['summary'] == {'scanned': 5, 'pending': 1, 'current': 1,
            'no_release': 1, 'behind': 1, 'errors': 1, 'unreleased_commits': 2,
            'open_prs': 0, 'repositories_with_open_prs': 0, 'pr_errors': 0}
    else:
        assert 'ERRORS' in out
        assert 'failed' in out
        assert 'SUMMARY' in out


def test_hyperlinks_and_colors(capsys):
    cli.print_table([row('demo', 'AHEAD', ahead=1)], True, hyperlinks=True)
    out = capsys.readouterr().out
    assert '\x1b]8;;https://github.com/alice/demo' in out
    assert '\x1b[93m' in out


def test_empty_text_scan(monkeypatch, capsys):
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice'])
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[]))
    assert cli.main() == 0
    assert 'No repositories found' in capsys.readouterr().out


def test_entrypoint_help(monkeypatch, capsys):
    monkeypatch.setattr(sys, 'argv', [str(PATH), '--help'])
    with pytest.raises(SystemExit) as exc:
        runpy.run_path(str(PATH), run_name='__main__')
    assert exc.value.code == 0
    assert 'usage:' in capsys.readouterr().out


def test_entrypoint_exit_status(monkeypatch, capsys):
    monkeypatch.setattr(sys, 'argv', [str(PATH), '--owner', 'alice', '--json'])
    monkeypatch.setattr(subprocess, 'run', Mock(side_effect=lambda args, **_: Mock(  # no token: gh CLI path
        returncode=1 if args[1] == 'auth' else 0, stdout='' if args[1] == 'auth' else '[[]]')))
    with pytest.raises(SystemExit) as exc:
        runpy.run_path(str(PATH), run_name='__main__')
    assert exc.value.code == 0
    assert json.loads(capsys.readouterr().out)['summary']['scanned'] == 0


def test_open_pr_pagination(monkeypatch):
    pr = {'number': 2, 'title': 'fix: example', 'html_url': 'https://github.com/alice/demo/pull/2', 'draft': False}
    draft = dict(pr, number=1, draft=True)
    gh = Mock(return_value=[[pr], [draft, pr]])
    monkeypatch.setattr(cli, 'gh', gh)
    result = REAL_GET_OPEN_PRS('alice/demo')
    assert [p['number'] for p in result] == [1, 2]
    assert result[0]['draft']
    gh.assert_called_once_with('api', 'repos/alice/demo/pulls?state=open&per_page=100', '--paginate', '--slurp')


def test_open_pr_lookup_failure(monkeypatch):
    monkeypatch.setattr(cli, 'get_open_prs', Mock(side_effect=RuntimeError('HTTP 403')))
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[{'tag_name': 'v1.0.0'}, comparison()]))
    result = cli.check_repository(REPO)
    assert result['status'] == 'AHEAD'
    assert result['open_pr_count'] is None
    assert result['pr_error'] == 'HTTP 403'


@pytest.mark.parametrize('flags', [[], ['--pr-only'], ['--all'], ['--pending-only']])
def test_open_pr_report(monkeypatch, capsys, flags):
    pr = {'number': 7, 'title': 'Update dependency', 'url': 'https://github.com/alice/demo/pull/7', 'draft': True}
    monkeypatch.setattr(cli, 'get_open_prs', Mock(return_value=[pr]))
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO]))
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[{'tag_name': 'v1.0.0'}, comparison(0)]))
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', '--details', *flags])
    assert cli.main() == 0
    out = capsys.readouterr().out
    assert 'Open pull requests' in out
    if '--pending-only' not in flags:
        assert 'OPEN PRs' in out
        assert '#7 [draft]' in out


def test_open_pr_json_no_release(monkeypatch, capsys):
    pr = {'number': 7, 'title': 'First PR', 'url': 'https://github.com/alice/demo/pull/7', 'draft': False}
    monkeypatch.setattr(cli, 'get_open_prs', Mock(return_value=[pr]))
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO]))
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[RuntimeError('HTTP 404'), [[]]]))
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', '--pr-only', '--json'])
    assert cli.main() == 0
    data = json.loads(capsys.readouterr().out)
    assert data['repositories'][0]['open_prs'] == [pr]
    assert data['summary']['open_prs'] == 1
    assert data['summary']['pending'] == 0


def test_open_pr_error_report(monkeypatch, capsys):
    monkeypatch.setattr(cli, 'get_open_prs', Mock(side_effect=RuntimeError('HTTP 403')))
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[REPO]))
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[{'tag_name': 'v1.0.0'}, comparison()]))
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', '--details'])
    assert cli.main() == 1
    out = capsys.readouterr().out
    assert 'PULL REQUEST LOOKUP ERRORS' in out
    assert 'HTTP 403' in out
    assert '?' in out


def test_pr_only_empty(monkeypatch, capsys):
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[]))
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', '--pr-only'])
    assert cli.main() == 0
    assert 'No repositories found with open pull requests' in capsys.readouterr().out


@pytest.mark.parametrize('flag', ['--all', '--pending-only'])
def test_pr_only_conflict(monkeypatch, flag):
    monkeypatch.setattr(cli, 'get_repositories', Mock(return_value=[]))
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '--owner', 'alice', '--pr-only', flag])
    with pytest.raises(SystemExit) as exc:
        cli.main()
    assert exc.value.code == 2


def test_classification_table(capsys):
    rows = [
        {'repo': 'long-repository', 'classification': {'feature': 5, 'fix': 12, 'ci': 3}},
        {'repo': 'short', 'classification': {'docs': 1, 'fix': 2}},
    ]
    cli.print_classification(rows, False)
    lines = capsys.readouterr().out.splitlines()
    assert lines[0].split() == ['REPOSITORY', 'FEAT', 'FIX', 'CI', 'DOCS', 'TOTAL']
    assert lines[2].split() == ['long-repository', '5', '12', '3', '·', '20']
    assert lines[3].split() == ['short', '·', '2', '·', '1', '3']
    assert lines[-1].split() == ['TOTAL', '5', '14', '3', '1', '23']
    assert len({len(line) for line in lines}) == 1


def test_classification_colors(capsys):
    cli.print_classification([{'repo': 'demo', 'classification': {'breaking': 1}}], True)
    out = capsys.readouterr().out
    assert '\x1b[91m' in out
    assert 'BREAK' in out


class FakeAPI(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        if self.headers['Authorization'] != 'Bearer tok' or self.headers['X-GitHub-Api-Version'] != '2022-11-28':
            return self.reply(401, b'{"message": "Bad credentials"}')
        if self.path == '/user':
            return self.reply(200, b'{"login": "demo"}')
        if self.path == '/items?page=2':
            return self.reply(200, b'[2]')
        if self.path == '/items':
            base = f'http://127.0.0.1:{self.server.server_port}'
            return self.reply(200, b'[1]', Link=f'<{base}/items?page=2>; rel="next", <{base}/items?page=2>; rel="last"')
        if self.path == '/missing':
            return self.reply(404, b'{"message": "Not Found"}')
        return self.reply(418, b'nope')

    def reply(self, code, body, **headers):
        self.send_response(code)
        for key, value in headers.items():
            self.send_header(key, value)
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)


@pytest.fixture
def fake_api(monkeypatch):
    server = ThreadingHTTPServer(('127.0.0.1', 0), FakeAPI)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    monkeypatch.setenv('GIT_UNRELEASED_API_URL', f'http://127.0.0.1:{server.server_port}/')
    monkeypatch.setattr(cli, 'AUTH', {'token': 'tok'})
    monkeypatch.setattr(cli.subprocess, 'run', Mock(side_effect=AssertionError('gh spawned')))
    yield server
    server.shutdown()
    server.server_close()


def test_http_api(fake_api):
    assert cli.gh('api', 'user') == {'login': 'demo'}
    assert cli.gh('api', 'items', '--paginate', '--slurp') == [[1], [2]]
    assert cli.gh('api', 'items') == [1]
    with pytest.raises(RuntimeError, match=r'^gh: Not Found \(HTTP 404\)$'):
        cli.gh('api', 'missing')
    with pytest.raises(RuntimeError, match=r"^gh: I'm a Teapot \(HTTP 418\)$|^gh: .* \(HTTP 418\)$"):
        cli.gh('api', 'teapot')


def test_http_unreachable(monkeypatch):
    monkeypatch.setenv('GIT_UNRELEASED_API_URL', 'http://127.0.0.1:1')
    monkeypatch.setattr(cli, 'AUTH', {'token': 'tok'})
    with pytest.raises(RuntimeError, match='^gh: '):
        cli.gh('api', 'user')


def test_auth_token(monkeypatch):
    monkeypatch.setattr(cli, 'AUTH', {})
    monkeypatch.setenv('GH_HOST', 'ghe.example.com')
    run = Mock(return_value=Mock(returncode=0, stdout='tok\n'))
    monkeypatch.setattr(cli.subprocess, 'run', run)
    assert cli.auth_token() == 'tok' and cli.auth_token() == 'tok'
    assert run.call_count == 1 and run.call_args.args[0] == ['gh', 'auth', 'token', '--hostname', 'ghe.example.com']
    for outcome in (Mock(return_value=Mock(returncode=1, stdout='')), Mock(return_value=Mock(returncode=0, stdout=' ')),
                    Mock(side_effect=OSError('no gh')), Mock(side_effect=subprocess.TimeoutExpired('gh', 10))):
        monkeypatch.setattr(cli, 'AUTH', {})
        monkeypatch.setattr(cli.subprocess, 'run', outcome)
        assert cli.auth_token() is None


@pytest.mark.parametrize('env, expected', [
    ({}, 'https://api.github.com'), ({'GH_HOST': 'GitHub.com'}, 'https://api.github.com'),
    ({'GH_HOST': 'ghe.example.com'}, 'https://ghe.example.com/api/v3'),
    ({'GIT_UNRELEASED_API_URL': 'http://x/', 'GH_HOST': 'ghe'}, 'http://x')])
def test_api_base(monkeypatch, env, expected):
    monkeypatch.delenv('GH_HOST', raising=False)
    monkeypatch.delenv('GIT_UNRELEASED_API_URL', raising=False)
    for key, value in env.items():
        monkeypatch.setenv(key, value)
    assert cli.api_base() == expected


@pytest.mark.parametrize('header, expected', [
    (None, None), ('<https://x/a?page=3>; rel="next"', 'https://x/a?page=3'),
    ('<https://x/p>; rel="prev", <https://x/n>; rel="next"', 'https://x/n'), ('<https://x/l>; rel="last"', None)])
def test_next_link(header, expected):
    assert cli.next_link(header) == expected
