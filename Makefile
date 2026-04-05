APP_NAME=agent

.PHONY: build run check list tidy

build:
	go build -o $(APP_NAME) ./cmd/agent

run:
	go run ./cmd/agent

check:
	go run ./cmd/agent check

list:
	go run ./cmd/agent list

tidy:
	go mod tidy
