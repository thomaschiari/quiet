ifeq ($(shell uname -s),Darwin)
export MACOSX_DEPLOYMENT_TARGET := 14.0
export CGO_ENABLED := 1
export GOARCH := arm64
endif

.PHONY: build test smoke
build:
	go build -trimpath -o bin/ ./cmd/...
test:
	go test -race ./...
	go vet ./...
smoke: build
	sh scripts/smoke.sh

.PHONY: verify-macos
verify-macos:
	sh scripts/verify-macos.sh
