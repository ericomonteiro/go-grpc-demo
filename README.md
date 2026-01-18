# gRPC Customer Management Demo

A complete gRPC application demonstrating customer management with PostgreSQL persistence. This project includes a gRPC server and a client application that supports both CLI and REST API modes.

## Features

- **Upsert Customer**: Create or update customer records
- **Get Customer**: Retrieve a customer by ID
- **List Customers**: List all customers with pagination support
- **PostgreSQL Integration**: Persistent data storage
- **Docker Compose**: Easy infrastructure setup
- **Dual Client Modes**: CLI for testing and REST API for integration
- **REST API Gateway**: HTTP endpoints that communicate via gRPC internally

## Project Structure

```
.
├── proto/
│   └── customer.proto          # Protocol Buffer definitions
├── server/
│   └── main.go                 # gRPC server implementation
├── client/
│   ├── main.go                 # Client entry point (CLI/REST mode selector)
│   ├── cli.go                  # CLI implementation
│   └── rest_server.go          # REST API server implementation
├── docker-compose.yml          # PostgreSQL container setup
├── init.sql                    # Database initialization script
├── Makefile                    # Build and run commands
├── README.md                   # This file
└── REST_API.md                 # REST API documentation
```

## Prerequisites

- Go 1.25 or higher
- Docker and Docker Compose
- Protocol Buffer Compiler (protoc)
- protoc-gen-go and protoc-gen-go-grpc plugins

## Setup

### 1. Install Dependencies

```bash
# Install Go dependencies and protoc plugins
make install-deps

# Or manually:
go mod download
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 2. Generate Protocol Buffer Code

```bash
make proto
```

### 3. Start PostgreSQL

```bash
make docker-up
```

Wait a few seconds for PostgreSQL to initialize. You can check the logs:

```bash
make docker-logs
```

### 4. Build Applications

```bash
# Build both server and client
make build

# Or build individually
make build-server
make build-client
```

## Running the Applications

### Start the Server

```bash
# Using make
make run-server

# Or using the binary
./bin/server

# Or directly with go run
go run ./server/main.go
```

The server will start on port `50051` by default.

### Using the Client

The client supports two modes: **CLI mode** (for direct testing) and **REST API mode** (for HTTP integration).

#### CLI Mode (Default)

##### Create a Customer

```bash
./bin/client upsert "John Doe" "john@example.com" "+1234567890"
```

##### Update a Customer

```bash
./bin/client upsert "John Doe Updated" "john@example.com" "+1234567890" 1
```

##### Get a Customer by ID

```bash
./bin/client get 1
```

##### List Customers

```bash
# List first page (10 customers per page)
./bin/client list

# List page 2 with 20 customers per page
./bin/client list 2 20
```

#### REST API Mode

Start the client as a REST API server:

```bash
# Using make
make run-client-rest

# Or using the binary
./bin/client -rest -rest-port=8080

# Or with custom gRPC server address
./bin/client -rest -rest-port=8080 -grpc-addr=localhost:50051
```

The REST API provides HTTP endpoints that communicate with the gRPC server internally:

- `GET /health` - Health check
- `POST /api/customers/upsert` - Create or update customer
- `GET /api/customers/get?id=<id>` - Get customer by ID
- `GET /api/customers/list?page=<page>&page_size=<size>` - List customers

**Example REST API calls:**

```bash
# Create a customer
curl -X POST http://localhost:8080/api/customers/upsert \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com", "phone": "+1234567890"}'

# Get a customer
curl http://localhost:8080/api/customers/get?id=1

# List customers
curl http://localhost:8080/api/customers/list?page=1&page_size=10
```

For complete REST API documentation, see [REST_API.md](REST_API.md).

## Environment Variables

Create a `.env` file based on `.env.example`:

```bash
cp .env.example .env
```

Available variables:

- `DB_HOST`: PostgreSQL host (default: localhost)
- `DB_PORT`: PostgreSQL port (default: 5432)
- `DB_USER`: Database user (default: grpc_user)
- `DB_PASSWORD`: Database password (default: grpc_password)
- `DB_NAME`: Database name (default: grpc_demo)
- `GRPC_SERVER_PORT`: gRPC server port (default: 50051)
- `GRPC_SERVER_ADDR`: gRPC server address for client (default: localhost:50051)
- `REST_API_PORT`: REST API server port (default: 8080)

## Database Schema

```sql
CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## API Reference

### UpsertCustomer

Creates a new customer or updates an existing one.

**Request:**
```protobuf
message UpsertCustomerRequest {
  int32 id = 1;        // Optional: 0 for create, >0 for update
  string name = 2;
  string email = 3;
  string phone = 4;
}
```

**Response:**
```protobuf
message UpsertCustomerResponse {
  Customer customer = 1;
  bool created = 2;    // true if created, false if updated
}
```

### GetCustomer

Retrieves a customer by ID.

**Request:**
```protobuf
message GetCustomerRequest {
  int32 id = 1;
}
```

**Response:**
```protobuf
message GetCustomerResponse {
  Customer customer = 1;
}
```

### ListCustomers

Lists customers with pagination.

**Request:**
```protobuf
message ListCustomersRequest {
  int32 page = 1;       // Default: 1
  int32 page_size = 2;  // Default: 10, Max: 100
}
```

**Response:**
```protobuf
message ListCustomersResponse {
  repeated Customer customers = 1;
  int32 total = 2;
}
```

## Development

### Regenerate Proto Files

After modifying `proto/customer.proto`:

```bash
make proto
```

### Clean Build Artifacts

```bash
make clean
```

### Stop PostgreSQL

```bash
make docker-down
```

## Testing Examples

```bash
# Start the infrastructure
make docker-up

# In terminal 1: Start the server
make run-server

# In terminal 2: Test the client
./bin/client upsert "Alice Smith" "alice@example.com" "+1111111111"
./bin/client upsert "Bob Johnson" "bob@example.com" "+2222222222"
./bin/client upsert "Charlie Brown" "charlie@example.com" "+3333333333"
./bin/client list
./bin/client get 1
./bin/client upsert "Alice Smith Updated" "alice@example.com" "+1111111111" 1
```

## Troubleshooting

### Connection Refused Error

If you get a connection refused error, ensure:
1. PostgreSQL is running: `docker-compose ps`
2. Server is running on the correct port
3. Environment variables are set correctly

### Database Connection Issues

Check PostgreSQL logs:
```bash
make docker-logs
```

### Proto Generation Errors

Ensure protoc plugins are installed:
```bash
which protoc-gen-go
which protoc-gen-go-grpc
```

If not found, run:
```bash
make install-deps
```

## License

This is a demo project for learning purposes.
