VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

.PHONY: build test vet fmt install clean

build:
	go build $(LDFLAGS) -o bin/pixelcast .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

install:
	go install $(LDFLAGS) .

clean:
	rm -rf bin
