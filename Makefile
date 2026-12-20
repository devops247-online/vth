BINARY  := vth
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/devops247-online/vth/cmd.Version=$(VERSION)

.PHONY: build test vet lint security tidy snapshot install clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) .

test:
	go test -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run

security:
	scripts/security-scan.sh

tidy:
	go mod tidy

snapshot:
	goreleaser release --snapshot --clean

install: build
	install -m 0755 $(BINARY) $(shell go env GOPATH)/bin/$(BINARY)

clean:
	rm -rf $(BINARY) dist
