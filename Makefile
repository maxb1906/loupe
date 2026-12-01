# Loupe — diagnostic de lenteurs, d'écrans bleus et de consommation (suite Casse).
# Go pur, CGO_ENABLED=0, compilation croisée vers Windows amd64 et arm64.

VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//' || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)
WINTAGS  := desktop,production
export CGO_ENABLED := 0

.PHONY: all fmt fmt-check vet test build-all windows clean

all: fmt-check vet test build-all

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "Fichiers non formatés :"; echo "$$out"; exit 1; fi

vet:
	go vet ./...
	GOOS=windows GOARCH=amd64 go vet -tags $(WINTAGS) ./...
	GOOS=windows GOARCH=arm64 go vet -tags $(WINTAGS) ./...
	GOOS=windows GOARCH=amd64 go vet -tags integration ./...

test:
	go test ./...

## build-all : dist/loupe-windows-amd64.exe et dist/loupe-windows-arm64.exe
build-all:
	GOOS=windows GOARCH=amd64 go build -trimpath -tags $(WINTAGS) -ldflags "$(LDFLAGS)" -o dist/loupe-windows-amd64.exe .
	GOOS=windows GOARCH=arm64 go build -trimpath -tags $(WINTAGS) -ldflags "$(LDFLAGS)" -o dist/loupe-windows-arm64.exe .

windows: build-all

clean:
	rm -rf dist
