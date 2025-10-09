#!/bin/bash

# Define variables (you'll need to set these according to your needs)
COVER_PROFILE="./.coverage/coverage.out"
COVER_PROFILE_TEMPORARY="./.coverage/coverage.tmp"
COVER_EXCLUDE_PACKAGES="mock|testing"  # adjust pattern as needed

# Create coverage directory
mkdir -p ./.coverage

# Run tests with coverage
go test \
    -parallel 4 \
    -covermode=atomic \
    -coverpkg=./... \
    -coverprofile="$COVER_PROFILE" \
    -race \
    -timeout 20m \
    ./...

# Create temporary copy of coverage file
cp "$COVER_PROFILE" "$COVER_PROFILE_TEMPORARY"

# Filter coverage file
grep -Ev "$COVER_EXCLUDE_PACKAGES" "$COVER_PROFILE_TEMPORARY" > "$COVER_PROFILE"

# Clean up temporary file
rm "$COVER_PROFILE_TEMPORARY" || true

# Show coverage summary
go tool cover -func "$COVER_PROFILE" | grep --color=never "total:"
