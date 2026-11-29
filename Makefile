.PHONY: lint test coverage check
PYTHON ?= python3
COVERAGE_MIN ?= 100

lint:
	$(PYTHON) -m ruff check git-unreleased tests scripts

test:
	$(PYTHON) -m pytest -q

coverage:
	$(PYTHON) -m pytest -q --cov=. --cov-report=term-missing --cov-fail-under=$(COVERAGE_MIN)

check: lint coverage
	./git-unreleased --help
	./git-unreleased --version
