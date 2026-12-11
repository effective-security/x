include .project/gomod-project.mk
export GO111MODULE=on
BUILD_FLAGS=
# -test.v -race
TEST_FLAGS=

# Go modules with own go.mod, ./... of the root module does not include them
SUBMODULES=configloader/awssm configloader/gcpsm

.PHONY: *

.SILENT:

default: help

all: clean tools generate covtest test-submodules

#
# clean produced files
#
clean:
	go clean ./...
	rm -rf \
		${COVPATH} \
		${PROJ_BIN}

tools:
	go install github.com/effective-security/cov-report/cmd/cov-report@latest
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0
	go install golang.org/x/vuln/cmd/govulncheck@latest

build:
	echo "nothing to build yet"

test-submodules:
	for m in ${SUBMODULES}; do \
		echo "Testing in $$m"; \
		(cd $$m && go vet ./... && go test ${TEST_FLAGS} ${TEST_RACEFLAG} ./...) || exit 1; \
	done
