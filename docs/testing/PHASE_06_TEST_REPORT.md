# Phase 06 offline workflow test report

**Date:** 2026-12-29. **Scope:** synthetic, isolated PostgreSQL 17 (`vulnsight-phase06-isolated-20261229`, tmpfs, loopback port 32774), with separate Phase 03–06 test databases. Phase 06 uses two synthetic organizations, Analysts, an Administrator, two Developers and a read-only custom role. No external target, scanner, mail service, trained ML model or public listener was used.
The disposable test container was stopped after verification; no project database was modified.

## Commands and observed results

| Check | Command / observation | Result |
|---|---|---|
| Migration | Provision → `go run ./cmd/migrate` → provision on isolated test databases; repeat migrate | PASS: Goose 1–11 applied; repeat reported `no migrations to run. current version: 11`. Original 1–9 were preserved. |
| Database privileges | PostgreSQL catalog query and runtime DDL attempt | PASS: 41 domain tables; `vulnsight_app` had SUPERUSER, CREATEDB, CREATEROLE, BYPASSRLS and schema CREATE all false. Runtime `CREATE TABLE` was denied. |
| Go full suite | `TEST_PHASE03_*_DSN=... TEST_PHASE04_*_DSN=... TEST_PHASE05_*_DSN=... TEST_PHASE06_*_DSN=... GOPROXY=off GOCACHE=/tmp/vulnsight-go-cache go test ./... -count=1` in `apps/api` | PASS after final scanner-identity change: auth 1.610s, config 0.004s, httpapi 8.510s, migrations 0.013s, mlclient 0.076s, persistence 0.010s, riskcalc 0.009s. Four DB-backed phase suites were enabled. |
| Go static/build | `GOPROXY=off GOCACHE=/tmp/vulnsight-go-cache go vet ./...`; `go build ./...` | PASS, exit 0 for both. |
| API container build | `docker buildx build --network=host --load -t vulnsight-api:phase06-final apps/api` | PASS: server, migration, provision, bootstrap and evidence-reconcile binaries compiled into the nonroot runtime image. |
| Portal lint | `npm run lint` in `apps/portal` | PASS, exit 0. |
| Portal production build | `docker buildx build --no-cache-filter builder --network=host --load -t vulnsight-portal:phase06-final apps/portal` | PASS: fresh Next.js builder compilation and TypeScript check; seven static pages generated. |
| Compose | `docker compose --env-file .env.example config --quiet` | PASS, exit 0. |
| API runtime smoke | API with synthetic `vulnsight_app` DSN on loopback port 18086; curl `/health`, `/ready`, and protected task route without a session | PASS: 200, 200, 401. Process stopped after test. |
| Portal runtime smoke | Local portal and API only on loopback; GET `/`, `/login`, and proxied unauthenticated task request | Observed 200, 200, 401. Next partial rendering returns 200 for the root shell; this is not a full browser redirect assertion. Processes stopped. |
| Evidence volume and reconciliation | Nonroot API image touched mounted evidence volume; `go run ./cmd/evidence-reconcile` against synthetic file/metadata, then optional quarantine with writers stopped | PASS: writable private volume; read-only report found one synthetic orphan and zero missing files, quarantine moved that orphan without deletion. |
| OpenAPI / diff | Python YAML parse and named-operation uniqueness check; `git diff --check` | PASS: OpenAPI 3.1.0, 70 paths, 38 unique named operation IDs; diff check exit 0. This is structural validation, not a full OpenAPI conformance check. |

The first sandboxed Go run could not open the loopback socket used by `httptest`, and the DB integration tests were skipped because their DSNs were not exported. The final run above used authorized local sockets and explicitly exported all four test database DSN pairs. An earlier integration failure exposed a missing runtime finding-status UPDATE grant; it was corrected and the final suite passed. These earlier runs are not counted as passing evidence.

## Security and workflow scenarios

| Scenario group | Test evidence | Result |
|---|---|---|
| Priority and assignment | Task creation fails without priority; synthetic manual P2 enables assignment; invalid Analyst and foreign-organization assignees rejected | PASS |
| Tenant/resource access | Other organization task read/creation rejected; assigned Developer can read, unassigned Developer loses access after reassignment; Administrator and custom role cannot progress or download private evidence | PASS |
| Task lifecycle | ASSIGNED → IN_PROGRESS → SUBMITTED → UNDER_VERIFICATION → VERIFIED; FAILED → REWORK_REQUIRED → IN_PROGRESS → SUBMITTED; invalid direct transitions and post-submission reassignment rejected; version checks exercised | PASS |
| Assignment, note and task history | Reassignment records old/new assignee and reason; Developer note/history and immutable submission records inspected | PASS |
| Evidence | Text file private upload/download, SHA-256 validation, metadata/audit, tampered file rejection, invalid type and oversize rejection, filename/path traversal prevention; revoked DB INSERT forces upload failure with file cleanup. Unit validation covers PDF/PNG/JPEG/TXT/JSON/LOG | PASS for these synthetic cases; not a malware scan |
| Reassessment | Authorized manual run explicitly covers two tasks; pre-submission and unrelated-finding coverage rejected. Nuclei positive record creates occurrence; cross-tool namespace mismatch rejected; no network request is made by parser | PASS for tested manual and Nuclei subset; ZAP parser remains covered by Phase 04 regression |
| Verification | Missing coverage, mismatched outcome, stale submission and Developer decision rejected; dual-role contributor self-verification rejected; PASSED, FAILED and INSUFFICIENT_EVIDENCE histories preserved; inconclusive result does not allow closure | PASS |
| Closure/reopening | No-task and one-unverified-task closure rejected; closure after latest submission of every required task is passed; newer occurrence blocks stale closure; authorized recurrence reopens; historical records retained | PASS |
| Concurrency and DB constraints | Repeated closure-vs-new-task race exercised with row locking/version; direct cross-task evidence FK rejected; runtime DDL denied | PASS for tested interleavings and constraint cases |
| Phase 03–05 regression | Full Go suite with separate synthetic DBs and existing auth, offline import, contextual risk and mock ML tests | PASS; mock ML is not real model verification |

## Limits

- Manual reassessment evidence is an Analyst attestation with a stored reference and digest; tests cannot establish external authenticity or asset-owner authority. A real operational review must inspect the underlying private artifact.
- Evidence retention duration is undecided and no malware scanning or content disarm is implemented. Supported-format validation and private storage do not prove uploaded files are harmless.
- The filesystem and PostgreSQL cannot share one atomic transaction. Request failure removes newly written files; a process crash can leave an orphan, which the operator reconciliation command reports for controlled quarantine.
- No active scanning, FR-065/066 sandbox verification, real ML priority inference, model evaluation, lecturer approval or controlling-workbook FR acceptance is claimed.
