GO := go
.DEFAULT_GOAL := build
export GOTOOLCHAIN := local
VERSION := $(shell cat .go-version)

.PHONY: check-go build test release
check-go:
	@test "$$($(GO) env GOVERSION)" = "go$(VERSION)" || { echo "Go $(VERSION) required" >&2; exit 1; }

build: check-go
	$(GO) build -trimpath -o dist/bocha .

test: check-go
	$(GO) test ./...

release: check-go
	@mkdir -p dist
	@set -e; for os in darwin linux windows; do \
	  for arch in amd64 arm64; do \
	    out=dist/bocha-$$os-$$arch; if [ "$$os" = windows ]; then out=$$out.exe; fi; \
	    CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -o $$out .; \
	  done; \
	done
