#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"
export GOPROXY=off
mkdir -p build
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o build/inspector.wasm ./cmd/inspector
go run -buildvcs=false ./cmd/pack
go test -tags inspector -buildvcs=false -count=1 ./...
go vet -tags inspector -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags inspector -buildvcs=false -trimpath -o build/ExposureLens.exe .
(cd build && sha256sum ExposureLens.exe Exposure-Lens-Metadata.html > SHA256SUMS.txt)
echo "Built build/ExposureLens.exe and build/Exposure-Lens-Metadata.html"
