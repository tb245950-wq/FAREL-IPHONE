# Phase 01 test report

**Status: READY_FOR_REVIEW, not COMPLETE.** Run on 2026-12-27 (Asia/Jakarta), isolated `feature/phase-01-foundation` checkout from `main`/`8f45efe`. No existing application database or ML files were touched.

| Check actually executed | Result | Evidence / limit |
|---|---|---|
| API `go test ./...` | PASS | Config tests cover missing/invalid DSN and port; router tests cover liveness, ready success/failure and 404. No domain tests. |
| API `go vet ./...`, `go build ./...` | PASS | Both commands exited 0. |
| Worker `go test ./...`, `go vet ./...`, `go build ./...` | PASS | Existing worker has no tests and remains idle. |
| Website and portal `npm ci`, `npm run lint`, `npm run build` | PASS | Both static routes compiled and TypeScript checks passed. |
| `docker build -t vulnsight-api:phase01 apps/api` and worker equivalent | PASS | API image includes server and explicit migration binary; worker image built. Website and portal Docker images were not built. |
| `docker compose -f docker-compose.yml -f docker-compose.dev.yml config --quiet` | PASS | Used disposable example values for required PostgreSQL variables. This validates parsing, not service startup. |
| PostgreSQL 17 connectivity and migration | PASS on `postgres:17.12-bookworm` | Disposable container with tmpfs database, loopback host port `55443`; `pg_isready` accepted connection. Host `go run ./cmd/migrate` and image `./vulnsight-migrate` each applied version 1 in separate disposable instances; queried `goose_db_version`, latest applied version 1. No domain tables were created. |
| API runtime with PostgreSQL 17.12 | PASS | `GET /health` 200, `/ready` 200, unknown route 404. After stopping disposable PostgreSQL, `/health` remained 200 and `/ready` returned 503. Private Docker test network served both health endpoints without ML or Redis. |
| Invalid configuration | PASS | Missing `DATABASE_URL` and nonnumeric `PORT` each exited 1 with a field-specific error and no connection string. Unit tests cover invalid URL and port range. |
| Graceful shutdown | PASS | Compiled API received SIGTERM and exited 0. |
| `git diff --check` | PASS | Tracked diff at execution time; final staged diff checked separately. |
| OpenAPI YAML parse | PASS | PyYAML parsed OpenAPI 3.1.0; asserted paths are exactly `/health` and `/ready`. This is a syntax/shape check, not a full OpenAPI validator. |

## Security and verification limits

- Initial `npm ci` in each frontend reported 8 advisories (7 moderate, 1 critical) in the installed dependency tree. A full audit on website identified the critical advisory in transitive `cross-spawn` and the others in development lint tooling. `npm audit --omit=dev` on portal reported 0 production advisories. `npm audit fix --package-lock-only` failed with `EALLOWREMOTE` because the environment refused a remote Tailwind package fetch; lockfiles were unchanged. No vulnerability is claimed fixed.
- Pulling Compose's exact `postgres:17-alpine` image failed after a network reset. PostgreSQL major version 17 was verified with locally available `17.12-bookworm`; Alpine image and full Compose startup are not verified.
- No load test, backup/restore, domain authorization, model inference, external scanning, or public deployment was performed. Redis is provisioned only and has no connected consumer. Frontend pages are static and do not constitute a protected portal.
- Disposable containers and network were stopped/removed after testing; no persistent test volume was used. Local phase-specific Docker images remain available for review.
