"""Embed a validated release tag in a standalone CLI artifact."""
import re
import sys
from pathlib import Path

STABLE = re.compile(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)")
PLACEHOLDER = "VERSION = '0.0.0-dev'"


def stamp(tag, path):
    if not STABLE.fullmatch(tag):
        raise ValueError("Expected a stable vMAJOR.MINOR.PATCH tag")
    source = path.read_text(encoding="utf-8")
    if source.count(PLACEHOLDER) != 1:
        raise ValueError("Expected exactly one development version placeholder")
    path.write_text(source.replace(PLACEHOLDER, f"VERSION = '{tag[1:]}'"), encoding="utf-8")


if __name__ == "__main__":
    stamp(sys.argv[1], Path(sys.argv[2]))
