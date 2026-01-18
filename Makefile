.PHONY: proto build-server build-client run-server run-client docker-up docker-down clean

proto:
	export PATH="$$PATH:$$(go env GOPATH)/bin" && \
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/customer.proto

build-server:
	go build -o bin/server ./server

build-client:
	go build -o bin/client ./client

build: build-server build-client

run-server:
	go run ./server/main.go

run-client:
	go run ./client/main.go

run-client-rest:
	go run ./client/*.go -rest -rest-port=8080

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f postgres

clean:
	rm -rf bin/
	rm -f proto/*.pb.go

install-deps:
	go mod download
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

help:
	@echo "Available commands:"
	@echo "  make proto            - Generate Go code from proto files"
	@echo "  make build-server     - Build server binary"
	@echo "  make build-client     - Build client binary"
	@echo "  make build            - Build both server and client"
	@echo "  make run-server       - Run gRPC server"
	@echo "  make run-client       - Run client in CLI mode"
	@echo "  make run-client-rest  - Run client in REST API mode"
	@echo "  make docker-up        - Start PostgreSQL with Docker Compose"
	@echo "  make docker-down      - Stop Docker Compose services"
	@echo "  make docker-logs      - View PostgreSQL logs"
	@echo "  make clean            - Remove generated files"
	@echo "  make install-deps     - Install Go dependencies and tools"
