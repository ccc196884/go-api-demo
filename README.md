# go-api-demo

A production-ready Go REST API skeleton demonstrating clean architecture patterns suitable for SaaS and fintech backends.

## Features

- **RESTful user endpoints** — list and create users with JSON request/response
- **Stripe webhook processing** — HMAC signature verification via `ConstructEvent`, handles `charge.succeeded` and `payment_intent.succeeded`
- **Stripe idempotency** — in-handler deduplication using `stripe_event_id` as the key (in-memory `sync.Map`)
- **Idempotency middleware** — generic HTTP-level deduplication via `Idempotency-Key` header
- **OpenAPI 3.0 spec** — machine-readable API documentation in `docs/openapi.yaml`
- **chi router** — lightweight, idiomatic Go HTTP router with middleware support

## Project Structure

```
go-api-demo/
├── main.go                  # Entry point — router setup, server start
├── go.mod                   # Module definition
├── handler/
│   ├── users.go             # GET /api/v1/users, POST /api/v1/users
│   └── webhook.go           # POST /api/v1/webhook/stripe
├── middleware/
│   └── idempotency.go       # Idempotency-Key deduplication middleware
├── docs/
│   └── openapi.yaml         # OpenAPI 3.0 specification
├── .env.example             # Required environment variables
└── .gitignore
```

## Local Setup

### Prerequisites

- Go 1.22+
- A Stripe account (for webhook secret; optional for local testing)

### Install dependencies

```bash
go mod tidy
```

### Configure environment

```bash
cp .env.example .env
# Edit .env and fill in your STRIPE_WEBHOOK_SECRET
```

### Run the server

```bash
# With environment variables from .env
export $(cat .env | xargs)
go run main.go
```

The server starts on `http://localhost:8080` (or the port specified in `PORT`).

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `PORT` | No | HTTP listen port (default: `8080`) |
| `STRIPE_WEBHOOK_SECRET` | Yes (for webhooks) | Stripe webhook signing secret (`whsec_...`) |

## API Reference

Full spec: [`docs/openapi.yaml`](docs/openapi.yaml)

### List users

```bash
curl http://localhost:8080/api/v1/users
```

**Response:**
```json
[
  {"id": 1, "name": "Alice Johnson", "email": "alice@example.com"},
  {"id": 2, "name": "Bob Smith",    "email": "bob@example.com"}
]
```

---

### Create a user

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Dave Brown", "email": "dave@example.com"}'
```

**Response (201 Created):**
```json
{"id": 4, "name": "Dave Brown", "email": "dave@example.com"}
```

---

### Create a user with idempotency

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: req_abc123" \
  -d '{"name": "Eve Davis", "email": "eve@example.com"}'
```

Repeating the same request with `Idempotency-Key: req_abc123` returns the cached response without re-executing the handler.

---

### Stripe webhook (local testing with Stripe CLI)

```bash
# Forward events to local server
stripe listen --forward-to localhost:8080/api/v1/webhook/stripe

# Trigger a test event
stripe trigger charge.succeeded
```

## Design Notes

- **Idempotency (handler-level):** `handler/webhook.go` uses a `sync.Map` keyed on `stripe_event_id` to skip duplicate Stripe events — safe for at-least-once delivery guarantees.
- **Idempotency (middleware-level):** `middleware/idempotency.go` provides HTTP-level deduplication via the `Idempotency-Key` header. For production, replace `sync.Map` with a Redis or PostgreSQL-backed store.
- **Signature verification:** All incoming Stripe events are verified via `webhook.ConstructEvent` before any processing occurs.

## License

MIT
