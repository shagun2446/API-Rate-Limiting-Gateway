# API Rate Limiting Gateway

A scalable API Gateway built using Go, Redis, and PostgreSQL that provides API key authentication, rate limiting, reverse proxying, and real-time monitoring.

## Features

- API key-based client authentication.
- Redis-powered token bucket rate limiting.
- Plan-based request limits.
- PostgreSQL database for clients, plans, and API key hashes.
- Reverse proxy to backend services.
- Admin APIs for client management.
- API key rotation.
- Prometheus metrics collection.
- Grafana monitoring dashboard.
- Docker Compose-based infrastructure.
- Go unit tests and race-condition testing.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend development |
| PostgreSQL | Database |
| Redis | Rate limiting |
| Prometheus | Metrics collection |
| Grafana | Monitoring and visualization |
| Docker | Containerization |
| YAML | Configuration |

## Architecture

Client Request → API Gateway → Authentication Middleware → Rate Limiting Middleware → Reverse Proxy → Backend API

PostgreSQL stores client information, plans, and API key hashes.

Redis manages token bucket rate-limiting state.

Prometheus collects application metrics, which are visualized through Grafana.

## Project Structure

```text
API-Rate-Limiting-Gateway/
│
├── cmd/
│   ├── gateway/
│   ├── create-client/
│   ├── limiter-test/
│   └── rotate-key/
│
├── configs/
│   └── config.yaml
│
├── docs/
├── internal/
│   ├── admin/
│   ├── auth/
│   ├── config/
│   ├── limiter/
│   ├── metrics/
│   ├── middleware/
│   ├── proxy/
│   └── store/
│
├── migrations/
│   └── 001_init.sql
│
├── monitoring/
│   └── prometheus.yml
│
├── tests/
│
├── docker-compose.yml
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

## Prerequisites

- Go
- Docker Desktop
- Docker Compose
- PowerShell (for Windows setup)

## Configuration

Create a `.env` file in the project root using `.env.example` as a reference.

Configure:

- POSTGRES_USER
- POSTGRES_PASSWORD
- POSTGRES_DB
- ADMIN_TOKEN

Never commit your actual `.env` file or expose credentials publicly.

Configure the application settings in:

```text
configs/config.yaml
```

The PostgreSQL password is read from the `POSTGRES_PASSWORD` environment variable.

## Run the Project

### 1. Start infrastructure

```powershell
docker compose up -d
```

This starts PostgreSQL, Redis, Prometheus, and Grafana.

### 2. Load environment variables in PowerShell

```powershell
Get-Content .\.env | ForEach-Object {
    if ($_ -match '^\s*([^#][^=]*)=(.*)$') {
        [Environment]::SetEnvironmentVariable(
            $matches[1].Trim(),
            $matches[2].Trim(),
            "Process"
        )
    }
}
```

### 3. Start the API Gateway

```powershell
go run ./cmd/gateway
```

The gateway runs at:

```text
http://localhost:8080
```

### 4. Access Monitoring

| Service | URL |
|---|---|
| API Gateway | http://localhost:8080 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 |

## API Authentication

Client requests require an API key.

Header:

```http
X-API-Key: YOUR_API_KEY
```

The gateway validates the API key before forwarding requests to the backend.

## Admin API Endpoints

Admin endpoints require:

```http
X-Admin-Token: YOUR_ADMIN_TOKEN
```

| Method | Endpoint | Description |
|---|---|---|
| POST | `/admin/clients` | Create a client |
| GET | `/admin/clients` | List clients |
| GET | `/admin/clients/{id}` | Get client details |
| PUT | `/admin/clients/{id}` | Update a client |
| DELETE | `/admin/clients/{id}` | Deactivate a client |
| POST | `/admin/clients/{id}/rotate-key` | Rotate API key |

## Rate Limiting

The gateway uses the Redis Token Bucket algorithm.

Default subscription plans:

| Plan | Requests per minute |
|---|---:|
| Free | 60 |
| Pro | 600 |
| Enterprise | 6000 |

Requests exceeding the configured limit receive:

```http
HTTP/1.1 429 Too Many Requests
```

## Monitoring

Prometheus collects application metrics through:

```text
http://localhost:8080/metrics
```

Grafana provides visualization of:

- Total API requests per second.
- Rate limit rejections per second.
- API request latency (P95).
- HTTP requests by status code.

## Testing

Run all unit tests:

```powershell
go test ./...
```

Run race-condition tests:

```powershell
go test -race ./...
```

Build the project:

```powershell
go build ./...
```

## Future Enhancements

- JWT-based authentication.
- Additional rate-limiting algorithms.
- Kubernetes deployment.
- Advanced API analytics.
- Automated CI/CD pipeline.

## Author

Developed as a backend engineering project using Go, Redis, PostgreSQL, Prometheus, and Grafana.
