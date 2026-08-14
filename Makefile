.PHONY: build test install

build:
	go build -o appdeploy ./cmd/appdeploy

test:
	go test ./...

install:
	go install ./cmd/appdeploy
