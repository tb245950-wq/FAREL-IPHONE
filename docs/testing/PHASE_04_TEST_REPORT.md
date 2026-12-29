# Phase 04 test report

**Date:** 2026-12-28. **Scope:** offline operational API, PostgreSQL 17 and Phase 03 regression. Tests used only synthetic accounts/data in two disposable databases (`vulnsight_phase03_test`, `vulnsight_phase04_test`) in a local PostgreSQL 17 container. At least two organizations were created by the Phase 04 integration test. No scanner was run and no public service was exposed. The controlling Requirements Master XLSX was not edited.

## Commands and observed results

| Check | Command / evidence | Result |
|---|---|---|
| Migration | Goose 1–8 applied to isolated PostgreSQL 17; `DATABASE_URL=<synthetic migration DSN> go run ./cmd/migrate` repeated | PASS: `no migrations to run. current version: 8`; catalog shows 35 domain tables excluding Goose table |
| Go suite | `TEST_PHASE03_ADMIN_DSN=... TEST_PHASE03_RUNTIME_DSN=... TEST_PHASE04_ADMIN_DSN=... TEST_PHASE04_RUNTIME_DSN=... GOCACHE=/tmp/vulnsight-go-cache go test ./...` in `apps/api` | PASS: auth, config, httpapi (6.890s), migrations and persistence packages |
| Static Go | `GOCACHE=/tmp/vulnsight-go-cache go vet ./...`; `go build ./...` | PASS, both exit 0 |
| Runtime role | `psql` catalog inspection of `vulnsight_app`; integration test attempts forbidden `CREATE TABLE` and `UPDATE findings SET severity` | PASS: `rolsuper=false`, `rolcreatedb=false`, `rolcreaterole=false`, `rolbypassrls=false`; schema CREATE=false, database CREATE=false, owned tables=0; both forbidden writes rejected |
| Portal lint | `npm run lint` in `apps/portal` | PASS, exit 0 |
| Portal production build | `docker buildx build --no-cache-filter builder --network=host --load -t vulnsight-portal:phase04-builder-fresh apps/portal` | PASS: fresh builder compiled Next.js and TypeScript, generated 7 static pages; exit 0 |
| Compose | Synthetic password env with `docker compose --env-file .env.example config --quiet` | PASS, exit 0 |
| API runtime smoke | `go run ./cmd/server` with runtime DSN and loopback port 18083; `curl` health, ready, protected assets | PASS: HTTP 200, 200, 401 respectively; service stopped afterward |
| Contract / diff | PyYAML load of `docs/api/openapi.yaml`; `git diff --check` | PASS: OpenAPI 3.1.0, 41 paths; no whitespace errors |

An initial full Go test invocation inside the restricted sandbox failed before database access (`socket: operation not permitted`). Repeating the same suite with authorized loopback access passed. A fully uncached Docker portal build failed at `npm ci` due registry `ECONNRESET`, before compilation; this is an environment/network failure, not a compiler result. The builder-only fresh build above reuses the cached dependency stage and reruns `npm run build`.

## Security and behavior scenarios

`TestPhase04Operations` exercises positive and negative requests through the Gin router against real PostgreSQL 17 using Administrator, Security Analyst, Developer and read-only custom-role sessions in two organizations. It covers authorized asset/target create/read/archive; cross-tenant asset/target, scope, assessment and finding rejection; missing/draft/revoked scope denial; self-approval denial; approval by a different organization Administrator; unsupported activity denial; authorized assessment creation, run/history and cancellation; valid Nuclei JSONL and ZAP Traditional JSON imports; malformed, oversized, duplicate and out-of-scope report rejection; repeated import idempotence; repeat finding in a new run producing a new occurrence; scanner-source/query-value identity separation; finding search/filter/pagination; original severity retention; analyst note/history; rejection of unapproved PATCH fields and custom/Administrator mutation; assigned versus unassigned Developer/custom reads; audit events; no outbound HTTP request from imported URLs; absent active scan route; and runtime DDL denial.

`TestCanonicalIdentityV1` and `TestSupportedOfflineReportShapes` check canonical URL preservation and parser validation. The complete suite also runs Phase 03 authentication/authorization integration tests on a separate synthetic database. No test uses a real user account, external scanner or real mail service.

## Limits

- Synthetic Nuclei/ZAP fixtures establish supported parser subsets, not compatibility with every real scanner export/version.
- Scope evidence is a reference plus reviewer record. The test cannot prove the real asset owner's legal authorization.
- No active scanner sandbox was built or tested; FR-065/066 remain unverified and block active scanning.
- No production mail delivery, shared database upgrade, production retention or full Phase 07 UI workflow was tested.
- FR/TC statuses in the authoritative workbook remain unchanged; this engineering evidence is not lecturer acceptance.
