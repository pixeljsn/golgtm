SERVICES := portkey-gateway llm1 llm2 prompt-router policy telemetry-sink

.PHONY: fmt test build run-all docker-build clean

fmt:
	gofmt -w $(shell find . -name '*.go' -not -path './.git/*')

test:
	go test ./...

build:
	mkdir -p bin
	for svc in $(SERVICES); do \
		go build -o bin/$$svc ./services/$$svc; \
	done

run-all:
	@echo "Run each service in separate terminals:"
	@for svc in $(SERVICES); do echo "go run ./services/$$svc"; done

docker-build:
	for svc in $(SERVICES); do \
		docker build -t gofaultline/$$svc:latest -f services/$$svc/Dockerfile .; \
	done

clean:
	rm -rf bin
