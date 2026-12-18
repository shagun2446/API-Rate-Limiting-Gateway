# GateFlow – API Rate Limiting Gateway

A Dockerized API Gateway built with Go, Redis, PostgreSQL, and React. GateFlow provides API key authentication, configurable rate-limiting policies, reverse proxying, API client management, and real-time monitoring.

## Features

### API Gateway
- Reverse proxy to backend services.
- API key-based authentication.
- Redis-powered rate limiting.
- Request ID generation and structured logging.
- Graceful server shutdown.
- Configurable server and backend settings.

### Rate Limiting
- Token Bucket rate-limiting algorithm.
- Fixed Window rate-limiting algorithm.
- Sliding Window rate-limiting algorithm.
- Leaky Bucket rate-limiting algorithm.
- Route-specific rate-limiting policies.
- Client-based and IP-based rate limiting.
- HTTP 429 responses when limits are exceeded.

### Client & API Key Management
- Create, update, and deactivate API clients.
- Subscription plans: Free, Pro, and Enterprise.
- Secure API key hashing.
- API key rotation.
- API key revocation.

### Admin Dashboard
- React-based management dashboard.
- Client management.
- API key management.
- Rate-limiting policy management.
- API activity monitoring.
- Analytics with request statistics and latency metrics.
- Settings and service status overview.

### Monitoring
- Prometheus metrics collection.
- Grafana monitoring dashboards.
- HTTP request metrics.
- Rate-limit rejection metrics.
- Request latency monitoring.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend and API Gateway |
| PostgreSQL | Persistent database |
| Redis | Rate-limiting state |
| React | Admin dashboard |
| Vite | Frontend development and build |
| Prometheus | Metrics collection |
| Grafana | Monitoring and visualization |
| Docker | Containerization |
| Docker Compose | Multi-container orchestration |

## Architecture

```text
                 Client Application
                        |
                        v
                  React Dashboard
                        |
                        v
                  API Gateway (Go)
                        |
              +---------+---------+
              |                   |
              v                   v
       Authentication       Rate Limiting
        Middleware           Middleware
              |                   |
              |                   v
              |                  Redis
              |                   |
              +---------+---------+
                        |
                        v
                  Reverse Proxy
                        |
                        v
                   Backend API
                    (httpbin)

        +---------------+----------------+
        |               |                |
        v               v                v
    PostgreSQL      Prometheus         Grafana
```

## Project Structure

```text
API-Rate-Limiting-Gateway/
│
├── cmd/
│   └── gateway/
│
├── configs/
│   └── config.yaml
│
├── internal/
│   ├── activity/
│   ├── admin/
│   ├── auth/
│   ├── config/
│   ├── limiter/
│   ├── metrics/
│   ├── middleware/
│   ├── policy/
│   ├── proxy/
│   └── store/
│
├── migrations/
│   ├── 001_init.sql
│   └── 002_rate_limit_policies.sql
│
├── monitoring/
│   └── prometheus.yml
│
├── web/
│   ├── public/
│   ├── src/
│   ├── package.json
│   └── vite.config.js
│
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── .env.example
├── go.mod
└── README.md
```

## Prerequisites

Install the following:

- Docker Desktop
- Docker Compose
- Git
- Node.js and npm (for frontend development)
- Go (for local backend development and testing)

## Environment Configuration

Clone the repository:

```bash
git clone https://github.com/shagun2446/API-Rate-Limiting-Gateway.git

cd API-Rate-Limiting-Gateway
```

Create your environment file:

**Windows PowerShell:**

```powershell
Copy-Item .env.example .env
```

Update `.env` with your own secure credentials:

```env
POSTGRES_USER=postgres
POSTGRES_PASSWORD=your_secure_password
POSTGRES_DB=rate_limiter

ADMIN_TOKEN=your_secure_admin_token
```

Never commit your actual `.env` file or expose credentials publicly.

## Run with Docker Compose

Build and start the complete backend infrastructure:

```powershell
docker compose up -d --build
```

This starts:

- Go API Gateway
- PostgreSQL
- Redis
- Prometheus
- Grafana

Check container status:

```powershell
docker compose ps
```

View Gateway logs:

```powershell
docker compose logs -f gateway
```

Stop the services:

```powershell
docker compose down
```

**Note:** PostgreSQL initialization scripts run automatically when its data directory is first initialized. If using an existing database volume, newly added migration scripts must be applied separately when they have not already been applied. Do not delete existing database volumes just to rerun migrations.

## Run the Frontend

Open another terminal:

```powershell
cd web
```

Install dependencies:

```powershell
npm install
```

Start the development server:

```powershell
npm run dev
```

Open:

```text
http://localhost:5173
```

The Vite development server uses the root `.env` file for its local admin proxy configuration. Keep the admin token out of frontend source code and public builds.

## Application URLs

| Service | URL |
|---|---|
| React Dashboard | http://localhost:5173 |
| API Gateway | http://localhost:8080 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 |
| Gateway Metrics | http://localhost:8080/metrics |

## API Authentication

Normal API requests require a valid API key.

Example:

```http
GET /get HTTP/1.1
Host: localhost:8080
X-API-Key: YOUR_API_KEY
```

The gateway validates the API key before forwarding the request to the configured backend.

Requests exceeding their configured rate limit receive:

```http
HTTP/1.1 429 Too Many Requests
```

## Admin API

Admin endpoints require the following header:

```http
X-Admin-Token: YOUR_ADMIN_TOKEN
```

### Client Management

| Method | Endpoint | Description |
|---|---|---|
| POST | `/admin/clients` | Create a client |
| GET | `/admin/clients` | List clients |
| GET | `/admin/clients/{id}` | Get client details |
| PUT | `/admin/clients/{id}` | Update client |
| DELETE | `/admin/clients/{id}` | Deactivate client |
| POST | `/admin/clients/{id}/rotate-key` | Rotate API key |

### API Key Management

| Method | Endpoint | Description |
|---|---|---|
| GET | `/admin/api-keys` | List API keys |
| POST | `/admin/api-keys/{id}/revoke` | Revoke an API key |

### Rate Limiting Policies

| Method | Endpoint | Description |
|---|---|---|
| GET | `/admin/policies` | List policies |
| POST | `/admin/policies` | Create a policy |
| PUT | `/admin/policies/{id}` | Update a policy |
| DELETE | `/admin/policies/{id}` | Delete a policy |

### Activity and Health

| Method | Endpoint | Description |
|---|---|---|
| GET | `/admin/activity` | View recent API activity |
| GET | `/admin/health` | Check PostgreSQL and Redis status |

## Default Subscription Plans

| Plan | Requests per Minute |
|---|---:|
| Free | 60 |
| Pro | 600 |
| Enterprise | 6000 |

Custom rate limits can also be configured through the policy management dashboard.

## Monitoring

GateFlow exposes Prometheus metrics through:

```text
http://localhost:8080/metrics
```

Prometheus collects application metrics and Grafana visualizes them.

The monitoring dashboard includes:

- API request traffic.
- Rate-limit rejections.
- P95 request latency.
- HTTP status code distribution.

## Testing

Run Go unit tests:

```powershell
go test ./...
```

Run race-condition tests:

```powershell
go test -race ./...
```

Build the backend:

```powershell
go build ./...
```

Check frontend code:

```powershell
cd web
npm run lint
npm run build
```

## Future Enhancements

- Kubernetes deployment.
- Automated CI/CD pipeline.
- Advanced authentication options.
- Additional analytics and monitoring capabilities.
- Production deployment with managed infrastructure.

## Author

Developed as a backend engineering and full-stack project using Go, Redis, PostgreSQL, React, Docker, Prometheus, and Grafana.