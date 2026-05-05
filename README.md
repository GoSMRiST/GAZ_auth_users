# auth_users

Authentication and user management microservice for the GAZ platform.

## Overview

Handles the full authentication lifecycle — registration with email verification, login with brute-force protection, JWT issuance, password reset via email, and user profile management. Exposes both REST and gRPC interfaces so other services can validate tokens and fetch user info without a round-trip through HTTP.

## Architecture

The service runs four servers concurrently:

| Server | Protocol | Purpose |
|--------|----------|---------|
| Auth REST | HTTP | Register, login, email verify, password reset |
| User REST | HTTP | Profile reads and updates |
| Auth gRPC | gRPC | Token validation (used by downstream services) |
| User gRPC | gRPC | User info lookup (used by `rooms` service) |

All servers shut down gracefully on `SIGTERM` / `SIGINT`.

## Tech Stack

- **Go 1.25** — standard library `log/slog` for structured logging
- **Gin** — HTTP routing
- **gRPC** — internal service communication
- **PostgreSQL** + **pgx/v5** — connection pool, migrations via `golang-migrate`
- **Redis** — login rate limiting and brute-force attempt counters
- **JWT (golang-jwt/v5)** — stateless access tokens
- **bcrypt** — password hashing
- **SMTP** — email verification and password reset links
- **Background worker** — hourly cleanup of expired `email_verifications` and `password_resets` rows

## Project Structure

```
auth_users/
├── cmd/
│   ├── app/            # entrypoint
│   └── migrator/       # standalone DB migrator
├── internal/
│   ├── app/            # wires all four servers together
│   │   ├── grpcapp/    # gRPC server launchers
│   │   └── restapp/    # REST server launchers
│   ├── config/         # env-based config with validation
│   ├── core/           # domain errors and DTOs
│   ├── infrastructure/
│   │   ├── email/      # SMTP client
│   │   └── redis/      # Redis client
│   ├── jwt/            # token generation and parsing
│   ├── middleware/     # auth middleware
│   ├── repository/     # PostgreSQL queries
│   ├── service/
│   │   ├── auth/       # registration, login, email flow
│   │   ├── user/       # profile management
│   │   └── jwt/        # token validation service
│   ├── transport/
│   │   ├── auth/       # auth REST + gRPC handlers
│   │   └── user/       # user REST + gRPC handlers
│   └── worker/         # background cleanup worker
└── migrations/         # SQL up/down migrations
```

## API

### Auth REST

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `POST` | `/register` | — | Register; sends verification email |
| `POST` | `/login` | — | Login; returns JWT |
| `GET` | `/verify?token=` | — | Confirm email address |
| `POST` | `/forgot-password` | — | Request password reset email |
| `GET` | `/reset-password?token=` | — | HTML reset form |
| `POST` | `/reset-password` | — | Submit new password |

### User REST

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/user/me` | Bearer JWT | Get own profile |
| `GET` | `/user/:id` | Bearer JWT | Get public profile by ID |
| `PATCH` | `/nickname` | Bearer JWT | Update nickname |
| `PATCH` | `/avatar` | Bearer JWT | Update avatar URL |
| `POST` | `/avatar-upload` | Bearer JWT | Upload avatar file |
| `PATCH` | `/password` | Bearer JWT | Change password |
| `PATCH` | `/bio` | Bearer JWT | Update bio |

### gRPC

Both services are defined in [ProtosGaz](https://github.com/GoSMRiST/protosGaz):

- **Token service** — `ValidateToken(token) → user_id` — used by all downstream services to authenticate requests without touching the DB
- **User service** — `GetUserInfo(user_id) → verified, subscription` — used by `rooms` to check email verification and subscription tier before creating a room

## Authentication Flow

```
Client → POST /register → save unverified user → send email with token
Client → GET /verify?token= → mark user as verified → 200 OK
Client → POST /login → check password (bcrypt) → check Redis rate limit → issue JWT
JWT → downstream services call gRPC ValidateToken → get user_id
```

**Brute-force protection:** failed login attempts are tracked in Redis per email. After the threshold is exceeded the account is temporarily locked.

## Configuration

Copy `internal/config/config.env.example` to `internal/config/config.env` and fill in the values. In production, supply environment variables directly — the `.env` file is ignored if variables are already set.

| Variable | Description |
|----------|-------------|
| `REST_AUTH_HOST_ADDRESS` | Auth REST listen address (e.g. `:8081`) |
| `REST_USER_HOST_ADDRESS` | User REST listen address (e.g. `:8082`) |
| `GRPC_AUTH_PORT` | Auth gRPC port (e.g. `:9091`) |
| `GRPC_USER_PORT` | User gRPC port (e.g. `:9092`) |
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` | PostgreSQL connection |
| `REDIS_ADDRESS` / `REDIS_PASSWORD` / `REDIS_DB` | Redis connection |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USER` / `SMTP_PASS` | Email sending |
| `APP_URL` | Base URL used in verification/reset links |
| `JWT_SECRET` | HMAC secret for signing tokens |
| `TOKEN_TTL` | Token lifetime (e.g. `24h`) |
| `SERV_TIMEOUT` | Graceful shutdown timeout (default `5s`) |
| `LOG_LEVEL` | `local` / `dev` / `prod` |

## Database Migrations

```bash
go run ./cmd/migrator
```

Migrations live in `migrations/` and run in order. Each migration has an `up` and `down` file.

## Running Locally

```bash
# 1. Start dependencies
docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=secret postgres:16
docker run -d -p 6379:6379 redis:7

# 2. Configure
cp internal/config/config.env.example internal/config/config.env
# edit config.env

# 3. Migrate
go run ./cmd/migrator

# 4. Run
go run ./cmd/app
```

## Build

```bash
go build -o auth_users ./cmd/app
go build -o migrator ./cmd/migrator
```
