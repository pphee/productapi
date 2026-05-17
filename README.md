# Product API

REST API built with Go, Gin, GORM, and PostgreSQL following clean architecture.

## Quick Start

### 1. Install tools & dependencies

```bash
make install-tools
make deps
```

### 2. Start PostgreSQL

```bash
docker-compose up -d postgres
```

### 3. Run the service

```bash
make run
```

Service starts on `http://localhost:8080`.  
Swagger UI → **http://localhost:8080/api-docs/index.html**

### Run everything with Docker Compose

```bash
docker-compose up --build
```

---

## Running Tests

| Command | What it runs | Needs Docker |
|---|---|---|
| `make test` | All tests | Yes (testcontainers) |
| `make test-unit` | Usecase + DTO unit tests | No |
| `make test-integration` | Repository tests vs real Postgres | Yes |
| `make test-component` | E2E HTTP tests vs real Postgres | Yes |

Docker must be running for integration and component tests (testcontainers pulls postgres:16-alpine automatically).

---

## API

### POST /product

Create a product.

```bash
curl -X POST http://localhost:8080/product \
  -H "Content-Type: application/json" \
  -d '{"name":"Widget","description":"A nice widget","sale_price":89.99,"price":99.99}'
```

Response:
```json
{
  "successful": true,
  "error_code": "",
  "data": {
    "data1": "1",
    "data2": "Widget"
  }
}
```

> **Note:** `data1`/`data2` field names are implemented **literally per spec**.
> In production, clarify the actual payload shape with PO before changing.
> Error responses always include `"data": null` to keep the shape consistent.

### PATCH /product/{id}

Partial update. Only fields present in the body are written.  
Send `null` to clear a nullable field. Omit a field to leave it unchanged.

```bash
# Update name only — description untouched
curl -X PATCH http://localhost:8080/product/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Super Widget"}'

# Clear sale_price (set to NULL)
curl -X PATCH http://localhost:8080/product/1 \
  -H "Content-Type: application/json" \
  -d '{"sale_price":null}'
```

Response:
```json
{
  "successful": true,
  "error_code": ""
}
```

---

## Swagger

Regenerate after changing annotations:

```bash
make swagger
```

Then visit `http://localhost:8080/api-docs/index.html`.

---

## Regenerate Mocks

```bash
make mock
```

Mocks are written to `mock/mockrepository/` and `mock/mockusecase/`.
