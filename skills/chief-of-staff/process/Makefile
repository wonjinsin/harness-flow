.PHONY: build test test-integration vet lint check

# cos finds its skill and its mod from the real place of this binary: link to it, never copy it.
build:
	go build -o bin/cos ./cmd/cos

test:
	go test -race ./internal/...

# Runs the built program against stand-ins for herdr and gh, and against real git in temporary repositories.
test-integration:
	go test -tags=integration -count=1 ./test/integration/...

vet:
	go vet -tags=integration ./...

# golangci-lint v2.15.0, installed into bin/ from its release archive.
lint:
	./bin/golangci-lint config verify --config .golangci.yml
	./bin/golangci-lint run --config .golangci.yml ./...

check: build vet lint test test-integration
