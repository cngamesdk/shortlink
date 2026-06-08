APP_NAME=shortlink
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date +%Y-%m-%dT%H:%M:%S)
GO_FLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

.PHONY: build run clean docker

build:
	go build $(GO_FLAGS) -o bin/$(APP_NAME) .

run: build
	./bin/$(APP_NAME) -c config.yaml

clean:
	rm -rf bin/

docker:
	docker build -t $(APP_NAME):$(VERSION) .

lint:
	golangci-lint run ./...

test:
	go test -v ./...
