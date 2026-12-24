# Sentinel

**Self-hosted infrastructure monitoring and observability platform.**

![Version](https://img.shields.io/badge/version-0.5.0-blue)
![Status](https://img.shields.io/badge/status-public%20beta-orange)
![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)
![JavaScript](https://img.shields.io/badge/JavaScript-ES6-F7DF1E?logo=javascript)

Sentinel is a self-hosted infrastructure monitoring platform designed to track endpoint availability, response times, SSL/TLS certificate expiration, and service reliability through a centralized dashboard.

Built with Go, PostgreSQL, JavaScript, and Docker Compose, Sentinel provides a lightweight alternative to complex infrastructure monitoring solutions.

## Dashboard

![Sentinel Dashboard](docs/screenshots/dashboard.webp)

## Features

### Infrastructure Monitoring

- Concurrent HTTP and HTTPS endpoint monitoring
- Configurable monitoring intervals
- Real-time endpoint status
- HTTP response code tracking
- Response time measurement
- Uptime percentage calculations
- Pause and resume individual monitors
- Edit and manage monitored endpoints

### Performance Analytics

- Historical response time charts
- Endpoint availability statistics
- Average latency measurements
- Historical monitoring records
- CSV data exports
- Prometheus-compatible metrics

### Certificate Monitoring

- SSL/TLS certificate inventory
- Certificate expiration tracking
- Remaining certificate validity
- HTTPS endpoint visibility

### Incident Management

- Service outage detection
- Recovery event tracking
- Incident history
- Monitor status transitions

### Security and Persistence

- Administrator HTTP Basic authentication
- URL validation
- PostgreSQL persistent storage
- Environment-based configuration
- Localhost-bound deployment
- Docker container isolation

## Screenshots

### Endpoint Monitoring

Manage monitored endpoints, configure intervals, and view availability and response times.

![Endpoint Monitoring](docs/screenshots/monitors.webp)

### Incident Management

Review service interruptions and recovery events.

![Incident Management](docs/screenshots/incidents.webp)

### Certificate Monitoring

Track SSL/TLS certificate expiration and remaining validity.

![Certificate Monitoring](docs/screenshots/certificates.webp)

### Performance Analytics

Analyze historical latency, uptime, and endpoint reliability.

![Performance Analytics](docs/screenshots/analytics.webp)

## System Architecture

```mermaid
flowchart LR
    Browser[Web Dashboard] --> API[Go HTTP API]
    API --> Workers[Concurrent Monitoring Workers]
    Workers --> Endpoints[HTTP/HTTPS Endpoints]
    Workers --> DB[(PostgreSQL 16)]
    API --> DB
```

Sentinel uses a Go backend to coordinate concurrent endpoint checks, process monitoring results, and expose application data to a lightweight JavaScript frontend.

PostgreSQL provides persistent JSONB state storage, allowing monitoring configurations and historical results to survive application restarts.

Docker Compose manages the application and database services.

## Technology Stack

| Technology | Purpose |
|------------|---------|
| Go 1.23 | Backend and monitoring engine |
| PostgreSQL 16 | Persistent data storage |
| JavaScript | Frontend application logic |
| HTML5 | Dashboard structure |
| CSS3 | User interface styling |
| Docker | Application containerization |
| Docker Compose | Service orchestration |
| Prometheus | Metrics compatibility |
| GitHub Actions | Continuous integration |

## Project Structure

```text
Sentinel/
â”œâ”€â”€ .github/
â”‚   â””â”€â”€ workflows/
â”œâ”€â”€ docs/
â”‚   â””â”€â”€ screenshots/
â”œâ”€â”€ web/
â”œâ”€â”€ .dockerignore
â”œâ”€â”€ .env.example
â”œâ”€â”€ .gitignore
â”œâ”€â”€ compose.yaml
â”œâ”€â”€ Dockerfile
â”œâ”€â”€ go.mod
â”œâ”€â”€ main.go
â”œâ”€â”€ main_test.go
â”œâ”€â”€ security.go
â”œâ”€â”€ security_test.go
â”œâ”€â”€ storage.go
â””â”€â”€ README.md
```

## Getting Started

### Prerequisites

- Git
- Docker
- Docker Compose
- An available local port 8080

Go is not required on the host machine when using Docker.

### 1. Clone the Repository

```bash
git clone https://github.com/secondwind92/Sentinel.git
cd Sentinel
```

### 2. Configure Environment Variables

Windows PowerShell:

```powershell
Copy-Item .env.example .env
notepad .env
```

Linux or macOS:

```bash
cp .env.example .env
```

Configure a unique administrator password of at least 12 characters and a randomly generated hexadecimal PostgreSQL password.

Never commit your `.env` file or credentials to GitHub.

### 3. Start Sentinel

```bash
docker compose up --build -d
```

### 4. Verify Container Status

```bash
docker compose ps -a
```

### 5. Access the Dashboard

Open your browser and navigate to:

http://localhost:8080

Sign in using:

- Username: `admin`
- Password: Your configured administrator password

## Testing

Run the Go test suite from Windows PowerShell:

```powershell
docker run --rm -v "${PWD}:/src" -w /src golang:1.23-alpine go test -mod=mod -v ./...
```

Run static analysis:

```powershell
docker run --rm -v "${PWD}:/src" -w /src golang:1.23-alpine go vet -mod=mod ./...
```

Verify database connectivity and stored monitors:

```bash
docker compose exec db psql -U sentinel -d sentinel -c "SELECT jsonb_object_keys(payload) FROM sentinel_state;"
```

Verify administrator authentication:

```bash
curl -I http://localhost:8080/
```

An unauthenticated request should return HTTP 401.

On Windows PowerShell, use `curl.exe` instead of `curl`.

## Container Management

View application logs:

```bash
docker compose logs -f sentinel
```

Restart Sentinel:

```bash
docker compose restart sentinel
```

Stop the application:

```bash
docker compose down
```

Rebuild after updating the source code:

```bash
docker compose up --build -d
```

Do not use `docker compose down -v` unless you intentionally want to delete persistent monitoring data.

## Database Backup

Create a PostgreSQL backup:

```bash
docker compose exec db pg_dump -U sentinel -d sentinel -f /tmp/sentinel-backup.sql
docker compose cp db:/tmp/sentinel-backup.sql ./sentinel-backup.sql
```

Store database backups securely outside the repository.

## Engineering Objectives

Sentinel was developed to demonstrate practical software engineering concepts, including:

- Concurrent programming in Go
- Backend API development
- Infrastructure monitoring
- Database persistence
- Containerized application deployment
- Authentication and input validation
- Operational analytics
- Automated software testing
- Full-stack application development

## Roadmap

Potential future improvements include:

- Email and webhook notifications
- Multi-user authentication
- Role-based access control
- Dedicated relational monitoring tables
- Distributed monitoring agents
- Custom monitoring dashboards
- Advanced incident reporting
- Public status pages
- Production deployment hardening

## Current Limitations

Sentinel is currently a public beta intended for local development, technical demonstrations, and self-hosted evaluation.

The current architecture uses a single application replica, HTTP Basic authentication, PostgreSQL JSONB state storage, and a maximum of 500 historical checks per monitor.

Production deployments require additional security hardening.

Changing POSTGRES_PASSWORD alone does not rotate the password of an existing PostgreSQL database role.

## Release

**Current version:** v0.5.0

**Development status:** Public Beta

[View Releases](https://github.com/secondwind92/Sentinel/releases)

## Developer

**Len Springs**

Software Engineering | Infrastructure | Full-Stack Development

- Portfolio: [lensprings.com](https://lensprings.com)
- GitHub: [secondwind92](https://github.com/secondwind92)

---

Designed and developed by Len Springs.
