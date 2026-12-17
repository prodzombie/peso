# Peso - Weight Tracking App

A simple and effective web application built with Go and HTMX for monitoring and visualizing weight progress over time, with support for personalized goals.

## Features

- **Weight Recording**: Quick daily measurement input
- **Interactive Charts**: Temporal trend visualization with Chart.js
- **Personal Goals**: Weight goal setting with automatic progress calculation
- **Trend Analysis**: Automatic calculation of variations and statistics
- **Multi-User**: Separate tracking for multiple users
- **Homelab Ready**: Optimized for home deployment with Docker

**Tech Stack**: Go, HTMX, Chart.js, SQLite

## Prerequisites

- Go 1.24 or newer
- Make (optional)

## Quick Start

```bash
# Clone the repository
jj git clone <repo-url> peso
cd peso

# Install dependencies
go mod tidy

# Run in development mode
go run cmd/main.go

# Or using Make
make run
```

The Go binary listens on port 8080 by default. The Docker image sets `PORT=8082`.

## Configuration

Set `BIND_ADDRESS` to choose a network interface. With host networking on
the ThinkPad, `BIND_ADDRESS=127.0.0.1` and `PORT=8082` keep Peso behind
the HTTPS proxy. `DB_PATH` defaults to `./peso.db` and `LOG_LEVEL` to `info`.

### Homelab login

Without OIDC settings, Peso uses local accounts. Set all four variables
to use Authelia and disable password sign-in, registration and password setup.

| Variable | Value |
| --- | --- |
| `OIDC_ISSUER` | HTTPS issuer URL published by Authelia |
| `OIDC_CLIENT_ID` | Registered client ID |
| `OIDC_CLIENT_SECRET_FILE` | Read-only file containing the client secret |
| `OIDC_REDIRECT_URL` | Public HTTPS URL ending in `/auth/oidc/callback` |

The client uses the authorization code flow with PKCE and requests
`openid profile email groups peso`. The ID token must include the `family`
or `admin` group. On first sign-in, the provider's `peso_uid` claim selects
the local profile. Later sign-ins use the stored issuer and subject. A
display name change in **Profilo** only affects Peso.

## Development

### Available Make Commands

- `make run`: Run application in development mode
- `make build`: Compile binary
- `make test`: Run all tests
- `make clean`: Clean compiled files
- `make docker-build`: Build Docker image

## Docker Deployment

### Building and Running

```bash
# Build the image
docker build -t peso .

# Run the container
docker run -p 8082:8082 -v $(pwd)/data:/app/data peso
```

### Docker Compose

```yaml
version: '3.8'
services:
  peso:
    build: .
    ports:
      - "8082:8082"
    volumes:
      - ./data:/app/data
    environment:
      - DB_PATH=/app/data/peso.db
      - PORT=8082
    restart: unless-stopped
```

### Health Checks

- Health check: `GET /health`
- Readiness check: `GET /ready`

## Deployment Guide

The ThinkPad uses `debian/compose.peso.yaml` from the home server project.
It mounts the existing state directory at `/var/lib/peso` and reads
`/var/lib/peso/peso.db`. Build the image from the release revision,
transfer it with `docker save` and `docker load`, and set the service image
to the loaded tag. The container runs as the owner of the state directory.

Before switching images, take a SQLite online backup and run
`PRAGMA quick_check` on it. Peso embeds the migrations and runs them at
startup regardless of the working directory. Revisions 007 and 008 preserve
Homelab identities and skip the first weigh-in for profiles with a history.
Revision 009 adds the markers table and its index. Check `/health`, `/ready`
and the Homelab login page after the switch. An anonymous request to
`/api/markers` should return 401.

## Contributing

### Commit Message Convention

This project follows [Conventional Commits](https://conventionalcommits.org/) for clear and automated commit messages.

**Format**:
```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types**: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `build`, `ci`

**Examples**:
```bash
feat(ui): add weight goal progress indicator
fix(api): resolve database connection timeout
docs(readme): update deployment instructions
```

**Guidelines**:
- Use imperative present tense in subject
- Keep subject under 72 characters
- One commit should do one thing well
- Include scope when relevant (ui, api, db, etc.)

### Development Workflow

1. Create feature branch from `main`
2. Make changes following conventional commits
3. Run tests: `make test`
4. Submit pull request

