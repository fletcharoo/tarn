# Makefile

.PHONY: help test test/go com build/cli build/go build/go/cli build/go/lsp

ifeq (com,$(firstword $(MAKECMDGOALS)))
export COM_MSG := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))

com: ## Run tests; if pass, stage all + commit.
	@if [ -z "$$COM_MSG" ]; then echo 'error: no commit message. usage: make com "msg"'; exit 1; fi
	@$(MAKE) --no-print-directory test || { echo 'error: tests failed, not committing'; exit 1; }
	@git add -A
	@git commit -m "$$COM_MSG"

%:
	@:
else

default: help

help: ## Show this help.
	@egrep '^(.+)\:\ .*##\ (.+)' ${MAKEFILE_LIST} | sed 's/:.*##/#/' | column -t -c 2 -s '#'

test: test/go ## Run all tests.

test/go: ## Run the Go implementation's tests.
	go test -count 1 ./...

build/cli: ## Build the tarn CLI from compiler/ into bin/ (needs go/bin/tarn).
	@test -x go/bin/tarn || { echo 'error: go/bin/tarn not found. run: make build/go/cli'; exit 1; }
	@mkdir -p bin
	go/bin/tarn build compiler/main.tarn -o bin/tarn

build/go: build/go/cli build/go/lsp ## Build the Go tarn CLI and LSP into go/bin/.

build/go/cli: ## Build the Go tarn CLI into go/bin/.
	go build -o go/bin/tarn ./go/cmd/tarn

build/go/lsp: ## Build tarn-lsp into go/bin/ and package tarn-lsp-0.1.0.vsix.
	go build -o go/bin/tarn-lsp ./go/cmd/tarn-lsp
	@tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	mkdir -p "$$tmp/extension"; \
	cp editors/vscode/package.json editors/vscode/language-configuration.json editors/vscode/extension.js "$$tmp/extension/"; \
	cp 'editors/vscode/[Content_Types].xml' editors/vscode/extension.vsixmanifest "$$tmp/"; \
	rm -f tarn-lsp-0.1.0.vsix; \
	(cd "$$tmp" && zip -qr "$(CURDIR)/tarn-lsp-0.1.0.vsix" '[Content_Types].xml' extension extension.vsixmanifest)

com:
	@echo 'error: no commit message. usage: make com "msg"'; exit 1

endif
