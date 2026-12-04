.PHONY: lint test coverage check build
COVERAGE_MIN ?= 100
lint:
	go vet ./...
test:
	go test ./...
coverage:
	go test -coverprofile=go-coverage.out ./...
	go tool cover -func=go-coverage.out
	go tool cover -func=go-coverage.out | awk -v min=$(COVERAGE_MIN) '/^total:/ {found=1; if ($$3+0 < min) exit 1} END {if (!found) exit 1}'
build:
	go build -o dist/git-unreleased ./cmd/git-unreleased
check: lint coverage build
	./dist/git-unreleased --help
	./dist/git-unreleased --version
	bash scripts/test_release_notes.sh
