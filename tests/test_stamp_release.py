import shutil
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "stamp_release.py"


@pytest.mark.parametrize("tag", ["v0.1.2", "v12.34.56"])
def test_stamp_release(tmp_path, tag):
    executable = tmp_path / "git-unreleased"
    shutil.copy2(ROOT / "git-unreleased", executable)
    subprocess.run([sys.executable, str(SCRIPT), tag, str(executable)], check=True)
    assert subprocess.check_output([str(executable), "--version"], text=True).strip().split()[-1] == tag[1:]
    assert executable.stat().st_mode & 0o111
    assert "VERSION = '0.0.0-dev'" in (ROOT / "git-unreleased").read_text()


@pytest.mark.parametrize("tag", ["latest", "v01.2.3", "v1.2", "v1.2.3-rc.1", "1.2.3"])
def test_stamp_invalid_tag(tmp_path, tag):
    executable = tmp_path / "git-unreleased"
    shutil.copy2(ROOT / "git-unreleased", executable)
    before = executable.read_bytes()
    result = subprocess.run([sys.executable, str(SCRIPT), tag, str(executable)], check=False, capture_output=True)
    assert result.returncode != 0
    assert executable.read_bytes() == before


@pytest.mark.parametrize("source", ["no version", "VERSION = '0.0.0-dev'\nVERSION = '0.0.0-dev'"])
def test_stamp_invalid_placeholder(tmp_path, source):
    executable = tmp_path / "git-unreleased"
    executable.write_text(source)
    result = subprocess.run([sys.executable, str(SCRIPT), "v1.2.3", str(executable)], check=False, capture_output=True)
    assert result.returncode != 0
    assert executable.read_text() == source
