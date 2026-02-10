OUTPUT = dist/projector
SOURCES = $(shell find . -name '*.go')

build: $(OUTPUT)

clean:
	rm -rf dist

vet:
	go vet ./...

test:
	go test ./...

$(OUTPUT): $(SOURCES)
	go build -o $(OUTPUT) cmd/main.go
