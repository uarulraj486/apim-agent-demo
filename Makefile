.PHONY: build test backend agent run-backend deploy clean

build: backend agent

test:
	go vet ./...
	go test ./...

backend:
	go build -o bin/hello-backend ./backend

agent:
	go build -o bin/apim-agent ./agent

run-backend: backend
	./bin/hello-backend

deploy: agent
	./bin/apim-agent

clean:
	rm -rf bin
