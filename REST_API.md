# REST API Documentation

The client application can run in REST API mode, providing HTTP endpoints that communicate with the gRPC server internally.

## Architecture

```
External Client (HTTP) → Client REST API → gRPC → Server → PostgreSQL
```

The REST API acts as a gateway, translating HTTP requests to gRPC calls.

## Starting the REST API Server

### Using Make
```bash
make run-client-rest
```

### Using Go Run
```bash
go run ./client/*.go -rest -rest-port=8080
```

### Using the Binary
```bash
./bin/client -rest -rest-port=8080
```

### With Custom gRPC Server Address
```bash
./bin/client -rest -rest-port=8080 -grpc-addr=localhost:50051
```

## API Endpoints

### Health Check

Check if the REST API server is running.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "healthy",
  "time": "2026-01-17T23:36:00Z"
}
```

**Example:**
```bash
curl http://localhost:8080/health
```

---

### Upsert Customer

Create a new customer or update an existing one.

**Endpoint:** `POST /api/customers/upsert`

**Request Body:**
```json
{
  "id": 0,
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+1234567890"
}
```

**Fields:**
- `id` (optional): Customer ID. If 0 or omitted, creates a new customer. If provided, updates the existing customer.
- `name` (required): Customer name
- `email` (required): Customer email
- `phone` (optional): Customer phone number

**Response (201 Created or 200 OK):**
```json
{
  "customer": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "created_at": "2026-01-17T23:36:00Z",
    "updated_at": "2026-01-17T23:36:00Z"
  },
  "created": true
}
```

**Examples:**

Create a new customer:
```bash
curl -X POST http://localhost:8080/api/customers/upsert \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890"
  }'
```

Update an existing customer:
```bash
curl -X POST http://localhost:8080/api/customers/upsert \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "name": "John Doe Updated",
    "email": "john@example.com",
    "phone": "+1234567890"
  }'
```

---

### Get Customer

Retrieve a customer by ID.

**Endpoint:** `GET /api/customers/get?id=<id>`

**Query Parameters:**
- `id` (required): Customer ID

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+1234567890",
  "created_at": "2026-01-17T23:36:00Z",
  "updated_at": "2026-01-17T23:36:00Z"
}
```

**Response (404 Not Found):**
```json
{
  "error": "Failed to get customer: rpc error: code = NotFound desc = customer not found"
}
```

**Example:**
```bash
curl http://localhost:8080/api/customers/get?id=1
```

---

### List Customers

List all customers with pagination.

**Endpoint:** `GET /api/customers/list?page=<page>&page_size=<size>`

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Number of customers per page (default: 10, max: 100)

**Response (200 OK):**
```json
{
  "customers": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "+1234567890",
      "created_at": "2026-01-17T23:36:00Z",
      "updated_at": "2026-01-17T23:36:00Z"
    },
    {
      "id": 2,
      "name": "Jane Smith",
      "email": "jane@example.com",
      "phone": "+9876543210",
      "created_at": "2026-01-17T23:37:00Z",
      "updated_at": "2026-01-17T23:37:00Z"
    }
  ],
  "total": 2,
  "page": 1,
  "page_size": 10
}
```

**Examples:**

List first page (default):
```bash
curl http://localhost:8080/api/customers/list
```

List with custom pagination:
```bash
curl "http://localhost:8080/api/customers/list?page=2&page_size=20"
```

---

## Error Responses

All errors return a JSON object with an `error` field:

```json
{
  "error": "Error message description"
}
```

**Common HTTP Status Codes:**
- `200 OK` - Request successful
- `400 Bad Request` - Invalid request parameters
- `404 Not Found` - Customer not found
- `405 Method Not Allowed` - Wrong HTTP method
- `500 Internal Server Error` - Server error

---

## Complete Usage Example

```bash
# 1. Start PostgreSQL
make docker-up

# 2. Start gRPC server (Terminal 1)
make run-server

# 3. Start REST API server (Terminal 2)
make run-client-rest

# 4. Test the API (Terminal 3)

# Health check
curl http://localhost:8080/health

# Create customers
curl -X POST http://localhost:8080/api/customers/upsert \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Smith", "email": "alice@example.com", "phone": "+1111111111"}'

curl -X POST http://localhost:8080/api/customers/upsert \
  -H "Content-Type: application/json" \
  -d '{"name": "Bob Johnson", "email": "bob@example.com", "phone": "+2222222222"}'

# List all customers
curl http://localhost:8080/api/customers/list

# Get specific customer
curl http://localhost:8080/api/customers/get?id=1

# Update customer
curl -X POST http://localhost:8080/api/customers/upsert \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "name": "Alice Smith Updated", "email": "alice@example.com", "phone": "+1111111111"}'
```

---

## Using with Postman or Insomnia

Import the following collection or create requests manually:

### Collection Structure
```
Customer Management API
├── Health Check (GET /health)
├── Upsert Customer (POST /api/customers/upsert)
├── Get Customer (GET /api/customers/get?id=1)
└── List Customers (GET /api/customers/list?page=1&page_size=10)
```

---

## Environment Variables

- `GRPC_SERVER_ADDR`: gRPC server address (default: `localhost:50051`)
- `REST_API_PORT`: REST API server port (default: `8080`)

---

## CLI Mode vs REST API Mode

The client application supports two modes:

### CLI Mode (Default)
Direct command-line interface for testing:
```bash
./bin/client upsert "John Doe" "john@example.com" "+1234567890"
./bin/client get 1
./bin/client list
```

### REST API Mode
HTTP server for integration with other applications:
```bash
./bin/client -rest -rest-port=8080
```

Both modes communicate with the same gRPC server backend.
