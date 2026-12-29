ifeq ($(shell uname -s),Darwin)
export MACOSX_DEPLOYMENT_TARGET := 14.0
export CGO_ENABLED := 1
export GOARCH := arm64
endif

.PHONY: build test smoke test-maintenance
build:
	@id=$$(openssl rand -hex 16) && test -n "$$id" && go build -trimpath -ldflags "-X github.com/thomaschiari/quiet/internal/preview.BuildID=$$id" -o bin/ ./cmd/...
	cp bin/quiet bin/quietly
test:
	go test -race ./...
	go vet ./...
test-maintenance:
	sh scripts/test-path.sh
	sh scripts/test-update.sh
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
	sh scripts/path.sh
.PHONY: update
update: verify-macos
	sudo /bin/sh scripts/update.sh
	sh scripts/path.sh
uninstall:
	sudo /bin/sh /private/var/db/quiet/state/remove.sh uninstall
	sh scripts/path.sh remove
