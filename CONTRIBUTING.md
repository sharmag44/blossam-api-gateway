# Contributing to Blossam Gateway

Thank you for your interest in contributing!

## Local Setup
```bash
git clone https://github.com/sharmag44/blossam-api-gateway.git
cd blossam-api-gateway
go test -v ./...
go build -o bin/gateway ./cmd/gateway
```

## Pull Request Checklist
- Keep changes focused and well-scoped.
- Run `go fmt ./...`, `go vet ./...`, and `go test -race ./...`.
- Add unit tests for new behavior or bug fixes.
- Update `README.md` or docs when changing configuration schemas or APIs.

## Security Changes
Changes affecting authentication, request parsing, SSRF guards, or plugin isolation require extra review before merging.
