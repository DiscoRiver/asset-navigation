ARG GO_VERSION="1.23.3"

FROM golang:$GO_VERSION-alpine AS builder

WORKDIR /app

RUN apk update && apk add --no-cache git bash

ARG TASK_VERSION="v3.38.0"
RUN go install github.com/go-task/task/v3/cmd/task@$TASK_VERSION

COPY . .
RUN task build \
    TARGET_SERVER_PATH=/build/asset-navigation

FROM ubuntu:22.04

RUN apt update && apt install ca-certificates -y && apt clean
COPY --from=builder /go/bin/task /go/bin/task
COPY --from=builder /build/asset-navigation /asset-navigation

CMD [ "/asset-navigation" ]
