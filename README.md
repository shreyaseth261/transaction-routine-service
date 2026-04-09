# Transaction Routine

Small Go service, it exposes 3 endpoints to create accounts, fetch an account, and create transactions while applying the required transaction sign rules.

## Tech Stack
- Go
- MySQL
- Docker Compose


## Project Structure
```text
cmd/api                 application entrypoint
internal/config         environment configuration
internal/model          core entities and request models
internal/handler        HTTP handlers and response helpers
internal/repository     MySQL repositories
internal/service        business logic
internal/service/strategy amount sign strategy implementation
internal/server         dependency wiring and schema bootstrap
db/migrations           SQL schema reference
docs                    interview preparation notes
```

## Architecture Flow
```text
HTTP Request
   |
   v
Gin Handler
   |
   v
Service Layer --------------------> Strategy
   |                                 |
   |                                 v
   |                           normalize sign
   v
Repository Layer
   |
   v
MySQL
```



## Setup
1. Initialize your GitHub repository and connect this local repo:
```bash
git remote add origin <your-github-repo-url>
git add .
git commit -m "Initial implementation"
git push -u origin main
```
2. Copy the environment file:
```bash
cp .env.example .env
```

## Run With Docker
```bash
./run
```

## Run Locally
1. Start MySQL with Docker Compose:
```bash
docker compose up -d mysql
```
2. Export env vars or keep them in `.env`.
3. Start the API:
```bash
go run ./cmd/api
```

## API Endpoints
### Create Account
```bash
curl --request POST http://localhost:8080/accounts \
  --header "Content-Type: application/json" \
  --data '{"document_number":"12345678900"}'
```

Example response:
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

### Get Account
```bash
curl http://localhost:8080/accounts/1
```

Example response:
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

### Create Transaction
```bash
curl --request POST http://localhost:8080/transactions \
  --header "Content-Type: application/json" \
  --data '{"account_id":1,"operation_type_id":4,"amount":123.45}'
```

Example response:
```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45,
  "event_date": "2026-04-07T18:30:00Z"
}
```

## Business Rules
- Operation types `1`, `2`, and `3` are stored as negative amounts.
- Operation type `4` is stored as a positive amount.
- Transaction amounts are normalized by the service.
- The server generates `event_date`.
- Transaction creation supports an optional `Idempotency-Key` header for retry-safe writes.
- Transaction creation locks the target account row inside a database transaction to serialize concurrent writes per account.

## Tests
Run the full test suite with the helper script:

```bash
./scripts/test.sh
```

If you prefer to run tests directly with Go:

```bash
GOCACHE=$(pwd)/.gocache go test ./...
```
