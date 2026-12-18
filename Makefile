SHELL := /bin/bash
.PHONY: help build install test lint

help: ## show help
	@echo -e "$$(grep -hE '^\S+:.*##' $(MAKEFILE_LIST) | sed -e 's/:.*##\s*/:/' -e 's/^\(.\+\):\(.*\)/\\x1b[36m\1\\x1b[m:\2/' | column -c2 -t -s :)"

build: ## build gitugo binary
	@go build -o dist/gitugo

install: build ## install binary to /usr/local/bin
	@sudo cp dist/gitugo /usr/local/bin/

test: ## run tests
	@go test -cover ./...

lint: ## run golangci-lint
	@golangci-lint run
