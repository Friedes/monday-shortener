#!/usr/bin/env bash
set -euo pipefail

echo "==> go mod tidy (check consistency)"
go mod tidy

echo "==> gofmt"
gofmt -w .

echo "==> go vet"
go vet ./...

echo "==> go test -race"
go test -race ./...

echo "==> coverage"
mkdir -p coverage
go test ./... -coverprofile=coverage/cover.out

echo "==> profile (cpu/mem)"
mkdir -p profile
go test ./... -run=^$ -bench=. -benchmem -cpuprofile=profile/cpu.out -memprofile=profile/mem.out

echo "All checks completed."
