"""Offline executable parity check; run with python tests/executable_parity.py."""
import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FIXTURE = r'''#!/usr/bin/env python3
import json, sys
endpoint = sys.argv[2]
def repo(name, **extra):
    return dict(name=name, full_name="alice/"+name, default_branch="main",
                owner={"login":"alice"}, archived=False, fork=False) | extra
def fail(message):
    print(message, file=sys.stderr)
    sys.exit(1)
if endpoint == "user":
    result = {"login":"alice"}
elif endpoint.startswith("user/repos?"):
    result = [[repo("pending"), repo("current"), repo("none")],
              [repo("tag"), repo("behind"), repo("archived", archived=True),
               repo("fork", fork=True)]]
else:
    name = endpoint.split("/")[2]
    if "/pulls?" in endpoint:
        result = [[{"number":2,"title":"Draft","html_url":"https://example.com/2","draft":True}]] if name=="pending" else [[]]
    elif endpoint.endswith("/releases/latest"):
        if name in ("none","tag"):
            fail("HTTP 404")
        result = {"tag_name":"v1.2.3","published_at":"2026-01-01T00:00:00Z"}
    elif "/tags?" in endpoint:
        result = [[{"name":"v1.0.0"},{"name":"v2.0.0-rc.1"}],[{"name":"v1.2.3"}]] if name=="tag" else [[]]
    elif "/compare/" in endpoint:
        commits = [{"sha":"abcdef123","commit":{"message":"feat: example"}},
                   {"sha":"123456abc","commit":{"message":"fix: example"}}]
        if name in ("pending","tag"):
            result = {"ahead_by":2,"behind_by":0,"status":"ahead","commits":commits[:1]}
            if "--paginate" in sys.argv:
                result = [{"commits":commits[:1]},{"commits":commits[1:]}]
        else:
            result = {"ahead_by":0,"behind_by":1 if name=="behind" else 0,
                      "status":"behind" if name=="behind" else "identical","commits":[]}
    else:
        fail("unexpected endpoint "+endpoint)
print(json.dumps(result))
'''

def main():
    with tempfile.TemporaryDirectory() as directory:
        path = Path(directory)
        gh = path / "gh"
        gh.write_text(FIXTURE)
        gh.chmod(0o755)
        binary = path / "git-unreleased-go"
        subprocess.run(["go","build","-o",str(binary),"./cmd/git-unreleased"],cwd=ROOT,check=True)
        env = dict(os.environ, PATH=str(path)+os.pathsep+os.environ["PATH"], NO_COLOR="1", TZ="UTC")
        cases = [[], ["--all"], ["--pending-only"], ["--pr-only"],
                 ["--repo","ALICE/tag"], ["--include-archived","--include-forks"],
                 ["--owner","alice","--workers","1"], ["--repo","missing"],
                 ["--workers","0"], ["--all","--pending-only"],
                 ["--min-bump","major"], ["--min-bump","minor"], ["--min-bump","patch"],
                 ["--min-bump","review"], ["--type","fix,docs"], ["--type","docs","--type","feature"],
                 ["--min-bump","minor","--type","docs"], ["--type","fix","--pr-only"],
                 ["--min-bump","bad"], ["--type","bad"],
                 ["-m","minor","-t","feature"], ["-p","-t","fix"], ["-a","-A","-F"],
                 ["-o","alice","-w","1","-r","pending"], ["-d","-l","-C","-P","-H"], ["-u"]]
        for args in cases:
            commands = [[sys.executable,str(ROOT/"git-unreleased")],[str(binary)]]
            results = [subprocess.run(cmd+["--json","--no-progress"]+args,check=False,env=env,
                                      capture_output=True,text=True,timeout=60) for cmd in commands]
            left,right = results
            assert left.returncode == right.returncode, (args,left.returncode,right.returncode,left.stderr,right.stderr)
            if left.returncode == 0:
                assert json.loads(left.stdout) == json.loads(right.stdout), (args,left.stdout,right.stdout)
        print("Executable JSON and exit-code parity passed:",len(cases),"cases")

if __name__ == "__main__":
    main()
