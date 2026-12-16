# =============================================================================
# {{REPO_NAME}} - Makefile
# =============================================================================
# Go (runtime) + TypeScript (Flogo V3 UI modules)
# Usage: make <target>
# =============================================================================

.PHONY: help validate validate-go validate-ts test-unit check-env clean

GO_MODULE_DIR := src/app/{{CATEGORY}}
PKG_MGR       := pnpm

help:
	@echo "Targets:"
	@echo "  validate     Go vet/build + TypeScript typecheck/compile"
	@echo "  validate-go  Go vet and build"
	@echo "  validate-ts  TypeScript typecheck and Vite compile"
	@echo "  test-unit    Go unit tests"
	@echo "  check-env    Show tool versions"
	@echo "  clean        Remove build output"

validate: validate-go validate-ts

validate-go:
	@echo "==> Go: vet, build"
	cd $(GO_MODULE_DIR) && go vet ./...
	cd $(GO_MODULE_DIR) && go build ./...

validate-ts:
	@echo "==> TypeScript: typecheck, compile"
	$(PKG_MGR) typecheck
	$(PKG_MGR) compile

test-unit:
	@echo "==> Go unit tests"
	cd $(GO_MODULE_DIR) && go test ./...

check-env:
	@go version
	@node --version
	@$(PKG_MGR) --version

clean:
	cd $(GO_MODULE_DIR) && go clean
	rm -rf dist contribution.zip
