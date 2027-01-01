.PHONY: build test lint docs man schema clean

BINARY := witr
CMD    := ./cmd/witr

build:
	CGO_ENABLED=0 go build -o $(BINARY) $(CMD)

test:
	go test ./...

test-race:
	go test -race ./...

lint:
	@test -z "$$(find . -name '*.go' -not -path './vendor/*' | xargs gofmt -l)" || { echo 'Unformatted Go files (run gofmt -w):'; find . -name '*.go' -not -path './vendor/*' | xargs gofmt -l; exit 1; }
	go vet ./...

docs: man markdown

man:
	go run ./internal/tools/docgen -format man -out docs/cli

markdown:
	go run ./internal/tools/docgen -format markdown -out docs/cli

# After a change to the --json output: the list of its fields that a test keeps,
# and the schemas in docs/schema.
schema:
	go run ./internal/tools/schemagen
	go test ./internal/app -run TestJSONContract -update

clean:
	rm -f $(BINARY)
