#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"
export GOPROXY=off
go test -buildvcs=false -count=1 ./...
go vet -buildvcs=false ./...
mkdir -p build
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -o build/ExposureLens.exe .
(cd build && sha256sum ExposureLens.exe > SHA256SUMS.txt)
echo "Built build/ExposureLens.exe"
