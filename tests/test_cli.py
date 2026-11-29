import importlib.machinery
import importlib.util
import json
import subprocess
import sys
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
    monkeypatch.setattr(cli, 'gh', Mock(side_effect=[{'tag_name': 'v1.0.0'}, first,
        [first, {'commits': [extra]}]]))
    assert len(cli.check_repository(REPO)['commits']) == 2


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
    assert subprocess.check_output([str(PATH), '--version'], text=True).strip().endswith('0.1.0')
