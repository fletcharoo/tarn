# Makefile

.PHONY: help test com build/cli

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

test: ## Run all tests.
	go test -count 1 ./...

build/cli: ## Build the tarn CLI into bin/.
	go build -o bin/tarn ./cmd/tarn

com:
	@echo 'error: no commit message. usage: make com "msg"'; exit 1

endif
