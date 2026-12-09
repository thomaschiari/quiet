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

.PHONY: install install-dry-run uninstall
install-dry-run: verify-macos
	sh scripts/install.sh --dry-run
install: install-dry-run
	sudo /bin/sh scripts/install.sh
	@for n in 1 2 3 4 5; do /private/var/db/quiet/bin/quiet --system doctor && exit 0; sleep 1; done; echo "Health check failed. See docs/SYSTEM.md"; exit 1
uninstall:
	sudo /bin/sh /private/var/db/quiet/state/remove.sh uninstall
