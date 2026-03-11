.PHONY: build test

build:
	go build -o pkgscan ./main.go

test:
	go test -race -cover ./...
