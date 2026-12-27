# Phase 01.1 verification report

**Result:** foundation runtime and regression checks passed with the limits below. Tested 2026-12-27 (Asia/Jakarta) on isolated Compose project `vulnsight-phase011`, separate `phase011` image tags and named volumes, loopback ports 18083 (API), 13000 (website), 13001 (portal). PostgreSQL and Redis had no host port mapping. The temporary environment file used disposable test credentials and was not committed.

| Command or check | Exit / observation |
|---|---|
| `git status`, `git show e9a1ca9`, `git diff-tree` before reconciliation | Clean Phase 01 feature checkout; Phase 00 commit contained only four `docs/audit/` files and `docs/ROADMAP.md`. Cherry-pick succeeded as `3dbd15d`, no conflict. Original ML worktree remained on its branch. |
| `go test ./...`, `go vet ./...`, `go build ./...` in API | Exit 0 for all. Config and HTTP tests passed; no domain tests. |
| Same three Go commands in worker | Exit 0; worker has no tests and remains a startup stub. |
| `npm ci`, `npm audit --audit-level=moderate`, `npm run lint`, `npm run build` in website and portal | Exit 0 in each app after lockfile updates; audit reported **0 vulnerabilities** and Next.js generated the static routes. |
| `docker compose -p vulnsight-phase011 --env-file /tmp/vulnsight-phase011.env -f docker-compose.yml config --quiet` | Exit 0. Image tag and host ports were overridden through environment values; PostgreSQL/Redis remained internal. |
| PostgreSQL image and running server | Exact Compose image `postgres:17-alpine` pulled; `postgres --version` and running `SHOW server_version` both reported **17.12**. |
| Docker image builds | API and worker built with `docker compose ... build api worker` (exit 0). Website and portal built with `docker build --network=host -t vulnsight-{website,portal}:phase011 ...` (each exit 0). Node 22 Alpine `npm ci` in both images reported 0 vulnerabilities. |
| `docker compose ... up -d --no-build postgres redis api worker website portal` | Exit 0. `ps` showed API/PostgreSQL/Redis healthy; worker, website and portal running. Worker log recorded startup. ML service was **not** started. |
| Host HTTP requests | `/health` 200, `/ready` 200, website `/` 200, portal `/` 200. Portal container fetched `http://api:8080/health` successfully; Redis `PING` returned `PONG`. |
| `docker compose ... --profile tools run --rm migrate` twice | Both exit 0. First applied `00001_foundation.sql`; second reported no migration to run. `goose_db_version` contained one applied version 1 row plus baseline version 0. No domain tables were created. |
| `docker compose ... stop postgres`, HTTP requests, `start postgres` | While stopped, `/health` 200 and `/ready` 503. After restart, `/ready` recovered to 200 on the second one-second poll. Version 1 remained in `goose_db_version`, confirming persistence in the isolated named volume. |
| Invalid container configuration | `DATABASE_URL=invalid` and `PORT=0` each exited 1 with field-specific messages and no connection string. |
| Network exposure | `backend_internal=true`; PostgreSQL and Redis HostConfig.PortBindings were `{}`. Only website, portal and API were bound to `127.0.0.1` test ports. `/ready` remained 200 with no ML service running. |
| `git diff --check` | Run after documentation and source changes before commit; result recorded in completion report. |

## Build failures and recovery

An initial `postgres:17-alpine` pull in Phase 01 failed with a network reset; Phase 01.1 retry succeeded. The first concurrent Compose build sent more than 400 MB of portal context because `node_modules` and `.next` were not excluded; it was stopped, and `.dockerignore` was added to both frontends. Normal Docker build networking then produced `ECONNRESET` and `ETIMEDOUT` during portal `npm ci`. Separate `docker build --network=host` commands for website and portal succeeded, followed by successful isolated Compose runtime. A later concurrent `docker compose build api worker website portal` still failed on portal `npm ci` under the default build network. This is an environment-specific **build reproducibility limit**; the README records the tested Linux fallback. Build networking was changed only for the explicit successful build commands, not for runtime services.

No ML inference or trained model was required or tested. No authentication, business tables, scanning, destructive database operation, public deployment, backup/restore, cross-organization workflow or Phase 02 work was performed. The tests use only foundation migration metadata and disposable infrastructure.

After the checks, `docker compose ... down` removed the isolated containers and networks without `-v`; the separate `vulnsight-phase011_postgres_data` and `vulnsight-phase011_redis_data` volumes were preserved. The temporary test environment file was removed. No existing project volume was touched.
