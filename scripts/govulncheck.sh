#!/bin/bash
#
# The script runs the tool that reports known vulnerabilities
# that affect Go code. It uses static analysis of source code
# or a binary's symbol table to narrow down reports to only
# those that could affect the application.

VERSION=${1:-v1.1.3}

export GOBIN="$PWD/bin"

TARGET_BINARY="$GOBIN/govulncheck"
VERSIONED_BINARY="$TARGET_BINARY-$VERSION"

if [[ ! -f $VERSIONED_BINARY ]]; then
    go install "golang.org/x/vuln/cmd/govulncheck@$VERSION"
    mv "$TARGET_BINARY" "$VERSIONED_BINARY"
fi

$VERSIONED_BINARY ./...
