.PHONY: build windows test lint
build:
	go build -o moira ./cmd/moira
windows:
	GOOS=windows GOARCH=amd64 go build -o moira.exe ./cmd/moira
test:
	go test ./...
lint:
	go vet ./... && test -z "$$(gofmt -l .)"
