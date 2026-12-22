VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  = -s -w -X main.version=$(VERSION)
GO      ?= go

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o coco ./cmd/coco

# static binaries for other machines (e.g. the Raspberry Pi: arm64)
dist:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/coco-linux-amd64 ./cmd/coco
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/coco-linux-arm64 ./cmd/coco

install: build
	install -Dm755 coco $(HOME)/.local/bin/coco

clean:
	rm -rf coco dist

.PHONY: build dist install clean
