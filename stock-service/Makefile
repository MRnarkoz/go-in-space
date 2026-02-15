GOBIN ?= $(shell go env GOPATH)/bin
MOCKGEN := $(GOBIN)/mockgen

install-mockgen:
	@echo "Installing gomock mockgen..."
	@GOBIN=$(GOBIN) go install github.com/golang/mock/mockgen@latest

generate-mocks: install-mockgen
	@echo "Generating mocks using local mockgen..."
	@MOCKGEN=$(MOCKGEN) go generate $(shell find . -type d -name "mocks")

generate: generate-mocks
