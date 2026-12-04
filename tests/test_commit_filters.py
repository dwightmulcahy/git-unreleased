"""Regression tests for conventional commit filters."""
import runpy
import sys
from pathlib import Path

import pytest

MODULE = runpy.run_path(str(Path(__file__).resolve().parents[1] / 'git-unreleased'))
matches = MODULE['matches_commits']


@pytest.mark.parametrize(('kind', 'minimum', 'expected'), [
    ('breaking', 'major', True),
    ('feature', 'minor', True),
    ('fix', 'patch', True),
    ('docs', 'review', True),
    ('docs', 'patch', False),
])
def test_levels(kind, minimum, expected):
    row = {'status': 'AHEAD', 'pr_error': None, 'classification': {kind: 1}}
    assert matches(row, minimum, set()) == expected
    assert matches(row, None, {kind})
    assert not matches(row, None, {'other'})


def test_errors():
    assert matches({'status': 'ERROR'}, 'major', set())
    assert matches({'status': 'AHEAD', 'pr_error': 'offline'}, 'major', set())


def test_invalid_type(monkeypatch):
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '-t', 'invalid'])
    with pytest.raises(SystemExit) as exc:
        MODULE['main']()
    assert exc.value.code == 2


def test_short_filters(monkeypatch, capsys):
    main = MODULE['main']
    monkeypatch.setitem(main.__globals__, 'get_repositories', lambda owner: [])
    monkeypatch.setitem(main.__globals__, 'scan', lambda *args: [])
    monkeypatch.setattr(sys, 'argv', ['git-unreleased', '-o', 'alice', '-m', 'minor', '-t', 'fix,feature', '-j'])
    assert main() == 0
    assert '"repositories": []' in capsys.readouterr().out
