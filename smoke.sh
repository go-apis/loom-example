#!/bin/sh
set -eu
cd "$(dirname "$0")"
version=$(go list -m -f '{{.Version}}' github.com/go-apis/loom)
for service in orders billing; do
    go run github.com/go-apis/loom/cmd/loom@"$version" generate --dir "$service" --check
done
go test ./...
go run ./cmd/demo
