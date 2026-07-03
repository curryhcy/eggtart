# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`eggtart-backend` is a Go/Gin backend for an insurance after-sales ticket and customer-complaint management system (eggTart/蛋挞). It manages the full ticket lifecycle, integrates with the ClinkCC call center, and provides RBAC, a workbench, call-record management, and operation logging.

## Common Commands

### Build

```bash
go build ./...
go build -o eggtart-go ./cmd
```

### Run locally

```bash
go run ./cmd
```

The server loads `configs/config.yaml` by default and starts on the configured port (default `3000`). Health/readiness endpoints are `/`, `/healthz`, `/ready`, and `/health`.

### Run dependencies locally

```bash
docker-compose up -d
```

This starts MySQL 8.0 on port `3306` and Redis 6 on port `6379`. Apply `docs/ticket_sql.sql` to create tables.

### Test

```bash
go test ./...
go test ./internal/service -run TestCreateTicket -v
go test ./pkg/utils -run TestValidateIDCard -v
```

There is no `Makefile`. Use `go test` directly.

### Lint / format

```bash
go vet ./...
gofmt -w .
```

### Docker build

```bash
docker build -f build/package/Dockerfile -t eggtart-backend .
```

The Dockerfile builds `./cmd`, exposes port `8080`, and runs as a non-root `appuser`.

## High-Level Architecture

### Code layering

```
cmd/main.go              → entry point, initializes DBs, Redis, JWT, COS, jobs, router
internal/router/         → all route registration (router.go)
internal/controller/     → HTTP handlers: bind requests, call services, return responses
internal/service/        → business logic and orchestration
internal/dao/            → repository pattern with GORM
internal/dto/            → request/response structs and shared DTOs
internal/dto/req/        → HTTP request structs
internal/model/          → GORM models
internal/job/            → cron/job orchestration
pkg/                     → infrastructure: config, database, logger, errno, clients, utils
```

Dependency direction: `Controller → Service → DAO → Model`. Do not call DAO from controllers or Service from DAO.

### Service singletons

Services are typically exposed as interfaces with a `GetXxxService()` singleton using `sync.Once`. Controllers obtain services inside `NewXxxController()`. Example pattern: `service.GetDepartmentService()`.

### HTTP response conventions

Controllers return responses using `internal/dto/base.go`:

- `dto.SuccessResponse(data)`
- `dto.ErrorResponse(errno.ErrCodeBadRequest, "...")`

### Database access

Multiple database clients are initialized in `cmd/main.go`:

- Primary MySQL: `database.GetDB()`
- Read replica (falls back to primary if unavailable): `database.GetReadDB()`
- `gigi_db`: `database.GetGigiDB()`
- `conf_db`: `database.GetConfDB()`
- Doris (MySQL protocol): `database.GetDorisDB()`
- Redis: `database.GetRedis()` / `database.GetCronRedis()`

DAO implementations take `*gorm.DB` and should call `db.WithContext(ctx)` for context propagation. Repositories follow the `NewXxxRepository(db)` constructor pattern.

### Authentication & authorization

- `middleware.AuthMiddleware()` validates the `Authorization: Bearer <token>` JWT and stores `user_id`/`username` in the Gin context.
- `middleware.PermissionMiddleware(code)` checks whether the user has the required permission code.
- `middleware.RoleMiddleware(role...)` checks role codes.
- Use `middleware.GetUserID(c)` and `middleware.GetUsername(c)` to read the current user from handlers.

### Operation logging

`internal/pkg/gormplugin/operation_log_plugin.go` registers GORM Create/Update/Delete callbacks. Models that implement `model.Loggable` are auto-logged to `sys_operation_log`. The plugin receives operator metadata via `middleware.OperationLogContext()`, which injects a `*gormplugin.LogContext` into the request context.

To capture pre-update data for diff logging, wrap the before-value in context using `gormplugin.WithBeforeData(ctx, before)` before the update call.

### Cron jobs

- `internal/job/cron_job.go`: distributed cron based on `dcron`, using Redis. Only starts when `cfg.Server.Mode == gin.ReleaseMode`.
- `internal/job/job.go`: `JobManager` for ticket auto-assignment tasks.
- Cron jobs should only schedule work; actual business logic belongs in `internal/service/`.

### Logging

Use `pkg/logger` (zerolog). Avoid `fmt.Println` or standard `log.Printf` in production code. The `logger.FullLogger` Gin middleware records request/response bodies and attaches `trace_id` to the request context.

### Configuration

`pkg/config.LoadConfig(path)` loads `configs/config.yaml` via Viper and stores the result in `config.GlobalConfig`. The config file currently contains real credentials and is tracked by git.

### CI/CD

`.github/workflows/build_and_deploy.yml` triggers on release publication or manually. It builds the Docker image and pushes it to `halo2024.tencentcloudcr.com/eggtart/eggtart-prod` tagged with the latest release name.

## Security Note

`configs/config.yaml` contains real database passwords, API secrets, and JWT credentials and is currently committed to the repository. Do not expose these values, and consider moving them to environment variables or a secrets manager.
