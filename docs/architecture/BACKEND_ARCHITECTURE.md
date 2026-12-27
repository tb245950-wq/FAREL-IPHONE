# Go backend foundation — Phase 01

**Status:** implemented foundation, pending PG17 and runtime verification recorded in the Phase 01 test report.

- `apps/api/cmd/server`: process wiring, Gin router, GORM PostgreSQL connection, JSON `slog`, HTTP timeouts and graceful shutdown.
- `apps/api/internal/config`: validates `DATABASE_URL` and `PORT` at process startup. It never prints the URL or credentials.
- `apps/api/internal/httpapi`: liveness/readiness, common success/error envelopes, panic recovery and bounded request metadata logging. Future business routes belong here or in domain-specific packages after approval.
- `apps/api/internal/migrations` and `cmd/migrate`: embedded versioned Goose SQL, applied only by the explicit command. `00001_foundation.sql` contains no business tables. No `AutoMigrate` call exists.
- `apps/worker`: existing idle process; no queue integration is justified until a job/outbox contract is approved. Redis remains non-authoritative.

The only API response shapes currently in use are `{"status":"ok","data":{...}}` and `{"status":"error","error":{"code":"...","message":"..."}}`. Database failures are mapped to a generic readiness error; connection strings and raw database errors stay out of HTTP responses and logs. OpenAPI is in `docs/api/openapi.yaml`.

`go test ./...` covers configuration and health/readiness outcomes with a substituted ping function. `go vet ./...`, `go build ./...`, and isolated PG17 migration and HTTP smoke tests are the verification gates. This is a small foundation, not yet a layered business architecture; add domain packages only with actual workflows in later phases.
