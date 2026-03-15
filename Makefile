.PHONY: build install test clean

BINARY_NAME=magit

build:
	go build -o $(BINARY_NAME) ./cmd/magit

install:
	go install ./cmd/magit

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME)
	rm -rf testdata/
	rm -rf agents/
	rm -rf .magit/
