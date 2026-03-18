.PHONY: build install test clean

BINARY_NAME=mgit

build:
	go build -o $(BINARY_NAME) ./cmd/mgit

install:
	go install ./cmd/mgit

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME)
	rm -rf testdata/
	rm -rf agents/
	rm -rf .mgit/
