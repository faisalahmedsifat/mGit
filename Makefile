.PHONY: build install test clean

GO ?= go
BINARY_NAME=mgit
GOCACHE ?= $(CURDIR)/.cache/go-build
GOBIN ?= $(CURDIR)/bin

build:
	mkdir -p $(GOCACHE)
	GOCACHE=$(GOCACHE) $(GO) build -o $(BINARY_NAME) ./cmd/mgit

install:
	mkdir -p $(GOCACHE) $(GOBIN)
	GOCACHE=$(GOCACHE) GOBIN=$(GOBIN) $(GO) install ./cmd/mgit

install-global:
	mkdir -p $(GOCACHE)
	GOCACHE=$(GOCACHE) $(GO) install ./cmd/mgit

test:
	mkdir -p $(GOCACHE)
	GOCACHE=$(GOCACHE) $(GO) test -v ./...

clean:
	rm -f $(BINARY_NAME)
	rm -rf testdata/
	rm -rf agents/
	rm -rf .mgit/
	rm -rf .cache/
