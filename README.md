# RouteVaire Backend

RouteVaire is a webhook delivery service written in Go. Your app sends an event once, and RouteVaire forwards it to every endpoint subscribed to that event type. If an endpoint is down, it retries with increasing delays. If it still fails, the delivery goes to a dead letter queue (DLQ), where you can see what went wrong and retry it.

## How it works

```
Your app
   |  POST /api/v1/events
   v
  API  ---> Postgres (event + one delivery per endpoint)
   |
   v
RabbitMQ (delivery ID only)
   |
   v
Worker ---> customer's endpoint
              |-- 2xx      -> delivered
              |-- failed   -> retry later
              '-- no attempts left -> DLQ
```

1. The API finds the active subscriptions for the event type and saves the event and its deliveries in one transaction.
2. Each delivery ID is published to RabbitMQ.
3. Five workers pick up the IDs, load the details from Postgres and send the webhook.
4. Every attempt is saved with its status code, error and duration.

By default a delivery gets 5 attempts. The wait starts at around 30 seconds and doubles each time, up to 1 hour, with up to 20% added or removed so that retries don't all go out together.

## Tech stack

- Go, Gin and GORM
- PostgreSQL for data
- RabbitMQ for webhook deliveries
- Redis for OTPs, rate limiting and the email queue (Asynq)
- Prometheus and Grafana for metrics, Jaeger for tracing
- Docker Compose, with GitHub Actions deploying to EC2

## Running it locally

You need Docker with Docker Compose.

```bash
git clone https://github.com/here-arjun-1/RouteVaire_Backend.git
cd RouteVaire_Backend
cp .env.example .env
```

Fill in the empty values in `.env`. Inside Docker, services reach each other by service name, so the URLs look like this:

```env
DATABASE_URL=postgres://USER:PASSWORD@postgres:5432/DB_NAME?sslmode=disable
RABBITMQ_URL=amqp://USER:PASSWORD@rabbitmq:5672/
```

Use the same username and password here as in the `POSTGRES_*` and `RABBITMQ_DEFAULT_*` variables. `JWT_SECRET` should be a long random string (`openssl rand -hex 32` works). The SMTP values are needed for OTP and invite emails. For Gmail, use an app password.

Then start everything:

```bash
docker compose up -d --build
curl http://localhost:8080/health
```

Tables are created automatically on startup.

| Service | URL |
|---|---|
| API | http://localhost:8080 |
| RabbitMQ | http://localhost:15672 |
| Jaeger | http://localhost:16686 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 |

## Sending your first event

Register, verify your email with the OTP and log in. Send the access token as `Authorization: Bearer <token>` in steps 1 to 5.

| Step | Request | Body |
|---|---|---|
| 1. Create an organization | `POST /api/v1/orgs` | `{"name": "Acme"}` |
| 2. Create an app | `POST /api/v1/orgs/:id/apps` | `{"name": "Shop", "environment": "development"}` |
| 3. Create an API key | `POST /api/v1/orgs/:id/apps/:appId/keys` | `{"name": "backend"}` |
| 4. Add an endpoint | `POST /api/v1/orgs/:id/apps/:appId/endpoints` | `{"url": "https://example.com/webhook"}` |
| 5. Subscribe it to an event | `POST /api/v1/orgs/:id/apps/:appId/subscriptions` | `{"endpoint_id": "ep_...", "event_type": "payment.success", "retry_enabled": true}` |

Save the API key from step 3 and the endpoint secret from step 4. Now send an event using the API key:

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "payment.success",
    "idempotency_key": "order-1001",
    "payload": {"order_id": 1001, "amount": 499}
  }'
```

`payload` must be a JSON object, and the whole request can be up to 256 KB. Sending the same `idempotency_key` again returns the original event instead of creating a new one.

The endpoint must have a public IP. Webhooks to `localhost` and private IPs are blocked, so use a tunnel such as ngrok to test with a local server.

## Receiving webhooks

The request body is the `payload` you sent. These headers come with it:

| Header | Value |
|---|---|
| `X-RouteVaire-Event-Id` | Event ID |
| `X-RouteVaire-Event-Type` | Event type, such as `payment.success` |
| `X-RouteVaire-Timestamp` | Unix time of this attempt |
| `X-RouteVaire-Signature` | `sha256=<signature>` |

To check that a request came from RouteVaire, compute the signature with your endpoint secret and compare. Use the raw body, before parsing the JSON:

```go
mac := hmac.New(sha256.New, []byte(secret))
mac.Write([]byte(timestamp + "."))
mac.Write(body)
expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))

valid := hmac.Equal([]byte(expected), []byte(signature))
```

Return any 2xx status within 10 seconds. Redirects count as failures. The same event can occasionally arrive twice, so store the event ID and skip the ones you have already handled.

## API overview

All routes start with `/api/v1`. App routes are under `/orgs/:id/apps/:appId`.

| Area | Routes | What you can do |
|---|---|---|
| Auth | `/auth/*`, `/me` | Register, verify email, log in, refresh, reset password |
| Organizations | `/orgs` | Create and list |
| Members | `/orgs/:id/members` | List, change role, remove |
| Invites | `/orgs/:id/invites`, `/invites/accept` | Invite by email, list, revoke, accept |
| Apps | `/orgs/:id/apps` | Create |
| API keys | `.../keys` | Create, list, rotate, revoke |
| Endpoints | `.../endpoints` | Create, list, view, update, delete |
| Subscriptions | `.../subscriptions` | Create, list, view, update, delete |
| DLQ | `.../dlq` | List, view attempts, retry |
| Events | `/events` | Send an event (uses an API key) |

Members have one of four roles: `owner`, `admin`, `developer` or `viewer`. The access rules for each route are in `internal/routes/routes.go`.

## Project structure

```
cmd/server/        starts the server and workers
internal/
  handlers/        HTTP requests and responses
  services/        business logic
  repository/      database queries
  models/          database tables
  dto/             request and response formats
  middleware/      auth, roles, rate limiting, metrics
  queue/           RabbitMQ and email queue
  worker/          webhook sending and retries
  routes/          all API routes
monitoring/        Prometheus and Grafana config
```

## Deployment

A push to `main` runs the lint checks, builds the Docker image and deploys it to EC2. If the new version fails its health check, the previous image is started again.

## Still to do

- Automated tests
- List, update and delete apps
- Delivery history for successful webhooks
- Rate limiting on the events API
- Graceful shutdown
- Pick up deliveries that couldn't be published to RabbitMQ without needing a restart
