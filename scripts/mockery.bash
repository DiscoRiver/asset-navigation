#!/bin/bash
#
# `mockery` returns zero exit code for parsing errors. The script
# helps to handle this case and returns the correct exit code.
#
# Usage:
#   bash scripts/mockery.bash <INPUT_DIR> <OUTPUT_DIR> <TASK_COMMAND>

MOCKERY_VER="${MOCKERY_VER:-latest}"

printf "mockery: %s\n" "$MOCKERY_VER"

if ! MOCKERY_OUT=$(eval
    docker run --rm \
        --network none \
        --volume "$PWD":/src \
        --workdir /src \
        vektra/mockery:"$MOCKERY_VER" \
        "$@" 2>&1
); then
    printf "%s\n" "$MOCKERY_OUT"
    exit 1
fi

if echo "$MOCKERY_OUT" | grep -q "ERR"; then
    printf "%s\n" "$MOCKERY_OUT"
    exit 2
fi
