# Makefile
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -X github.com/felix-wang/glic-switch/cmd.version=$(VERSION)

.PHONY: build clean test

build:
	go build -ldflags "$(LDFLAGS)" -o glic-switch .

clean:
	rm -f glic-switch

test:
	go test ./... -v

install: build
	cp glic-switch /usr/local/bin/
