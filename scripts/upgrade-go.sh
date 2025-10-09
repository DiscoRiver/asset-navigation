#!/bin/sh

TARGET_VERSION=$1

if [ -z "$TARGET_VERSION" ]; then
    echo "target version is not specified"

    exit 1
fi

sed -E -i "s/GO_VERSION:.+$/GO_VERSION: $TARGET_VERSION/g" Taskfile.yml
sed -E -i "s/GO_VERSION=.+$/GO_VERSION=\"$TARGET_VERSION\"/g" docker/Dockerfile
sed -E -i "s/image: golang:.+$/image: golang:$TARGET_VERSION/g" docker/docker-compose.yml

echo "Go upgraded to v$TARGET_VERSION"
