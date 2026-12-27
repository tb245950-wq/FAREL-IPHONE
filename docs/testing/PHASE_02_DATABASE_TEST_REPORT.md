# Phase 02 database test report

**Result: PASS for the implemented PostgreSQL foundation and structural integrity tests on isolated PostgreSQL 17.12.** This is not a Phase 03 authorization or end-to-end workflow test. Test container `vulnsight-phase02-review-pg` used synthetic credentials, disposable databases and a loopback-only randomly assigned host port. No original/user database or AI/ML dataset was touched.

| Check / actual command | Result and evidence |
|---|---|
| `DATABASE_URL=... go run ./cmd/migrate` on fresh `vulnsight_phase02_finalseed` | Exit 0; Goose versions 1–5 applied; seed script committed 2 synthetic organizations, one finding and one verification. |
| `TEST_UPGRADE_DATABASE_URL=... go test ./internal/migrations -run TestUpgradeFromFoundation -count=1 -v` on fresh `vulnsight_phase02_upgrade_down` | Exit 0; v1 had no domain tables; 2–5 applied; repeated `Up` reported no migrations; destructive `Down` was rejected and version remained 5. |
| `TEST_DATABASE_URL=... go test ./internal/persistence -run TestPostgres17Integrity -count=1 -v` on fresh `vulnsight_phase02_finaltests` | Exit 0. The later full API test run with the same isolated DB also passed. Synthetic fixtures run in a rollback transaction. All 31 GORM models were checked against live table columns. |
| PostgreSQL constraint cases in `integration_test.go` | Positive: membership; asset/target/scope/assessment/run/result; finding/occurrence; risk/prediction; manual and prediction-linked decision; two tasks on one reassessment; verification with matching result/evidence. Negative: wrong membership, cross-tenant asset/assessment/occurrence/assignee; duplicate occurrence; wrong finding prediction/decision/coverage/verification; initial run as reassessment; verification without exact coverage or same-run result; invalid status/priority; historical mutation; direct closure and invalid verified transition. All assertions passed. |
| Transaction rollback probe | Exit 0; callback error left zero probe rows. |
| `pg_dump -Fc` of final synthetic seed, `pg_restore -e` into `vulnsight_phase02_finalrestore` | Exit 0; restored counts `organizations=2`, `findings=1`, `verifications=1`, closure trigger present, Goose version 5. |
| `docker restart vulnsight-phase02-review-pg`; query final seed | Exit 0; counts persisted as `2/1/1`, Goose version 5. Random loopback port changed after restart; clients must rediscover it. |
| `pg_catalog` constraint/index inventory | 31 domain tables, 31 PK, 48 FK, 39 UNIQUE, 31 CHECK, 83 indexes including 13 explicit query indexes. Goose version table/PK excluded. |
| `PORT=18083 DATABASE_URL=... go run ./cmd/server`; `curl` health/ready | API started on final seeded DB; `/health` 200 and `/ready` 200. Process then stopped. |
| API `go test ./...`, `go vet ./...`, `go build ./...` | Exit 0; integration run used `TEST_DATABASE_URL` after final schema changes. |
| Worker `go test ./...`, `go vet ./...`, `go build ./...` | Exit 0; worker has no tests or domain job logic. Generated local binary was removed. |
| Website/portal `npm run lint && npm run build` | Exit 0 in both applications. |
| Synthetic `POSTGRES_PASSWORD`/`DATABASE_URL` with `docker compose config --quiet` | Exit 0; syntax/config validated; a full Phase 02 Compose build/runtime was not rerun. |
| `git diff --check` and explicit whitespace/document inventory checks | Exit 0; new files are untracked so Git's diff check alone does not inspect them. |

The first exploratory migration attempt failed at the Goose parser's PL/pgSQL statement boundary; `StatementBegin`/`StatementEnd` fixed it, and a fresh database applied all migrations. One negative test initially hit a duplicate junction PK before its intended FK; the fixture was changed to use an unused reassessment run, and the final test passed. A smoke start using the old random host port failed after container restart; rediscovering the assigned port resolved it. These are recorded failures, not final PASS claims for those attempts.

**Not database-enforced or not tested here:** active membership/role/object authorization, actual analyst identity, semantic per-task coverage, report/evidence authenticity and sufficiency, risk formula, full lifecycle state machine, RLS, production migration, public deployment, actual ML inference, and full Compose image rebuild. The database closure guard checks a passed verification row and transition shape; it cannot establish that the evidence was sufficient or the actor was authorized. Those are Phase 03/04/06 and release gates.

After verification, only the disposable `vulnsight-phase02-review-pg` container and its temporary synthetic dump files were removed. No existing Compose volume or user database was modified or deleted.
