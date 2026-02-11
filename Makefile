.PHONY: build clean vet test install uninstall

OUTPUT = dist/projector
SOURCES = $(shell find . -name '*.go')

BINARY ?= projector
PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

DESTDIR ?=

build: $(OUTPUT)

clean:
	@rm -rf dist

vet:
	@go vet ./...

test:
	@go test ./... -cover

install: build
	@install -D -m 0755 $(OUTPUT) $(DESTDIR)$(BINDIR)/$(BINARY)

uninstall:
	@rm -f $(DESTDIR)$(BINDIR)/$(BINARY)

$(OUTPUT): $(SOURCES)
	@go build -o $(OUTPUT) cmd/main.go
