# Phase 05 backend and mock integration test report

**Date:** 2026-12-29. **Environment:** isolated PostgreSQL 17 container `vulnsight-phase05-isolated-20261229` using tmpfs and loopback port 32773. Three disposable databases (`vulnsight_phase03_test`, `vulnsight_phase04_test`, `vulnsight_phase05_test`) used synthetic organizations/accounts. No real ML service, model artifact, external intelligence collection, scanner or public service was used. The controlling XLSX remains unchanged.

## Actual commands and outcomes

| Check | Command / observed result | Verdict |
|---|---|
| Goose migration | Provision → `DATABASE_URL=<synthetic migration DSN> go run ./cmd/migrate` → provision on each test database | PASS: versions 1–9 applied on isolated PostgreSQL 17; repeated migrate on Phase 05 DB printed `no migrations to run. current version: 9` |
| Catalog / least privilege | `psql` catalog query after v9 and runtime integration attempts | PASS: 38 domain tables; `vulnsight_app` has `rolsuper=false`, `rolcreatedb=false`, `rolcreaterole=false`, `rolbypassrls=false`, schema/database CREATE=false, owned tables=0; unauthorized CREATE TABLE and historical risk UPDATE denied |
| Go full regression | `TEST_PHASE03_*_DSN=... TEST_PHASE04_*_DSN=... TEST_PHASE05_*_DSN=... GOPROXY=off GOCACHE=/tmp/vulnsight-go-cache go test ./... -count=1` in `apps/api` | PASS on final rerun: auth 1.412s, config .004s, httpapi 6.107s, migrations .034s, mlclient .113s, persistence .025s, riskcalc .014s |
| Go static/build | `GOPROXY=off GOCACHE=/tmp/vulnsight-go-cache go vet ./...` and `go build ./...` in `apps/api` | PASS, both exit 0 on final rerun |
| Portal lint | `npm run lint` in `apps/portal` | PASS, exit 0 without warnings after hook dependency fix |
| Portal production build | `docker buildx build --no-cache-filter builder --network=host --load -t vulnsight-portal:phase05-verification apps/portal` | PASS: fresh Next.js/TypeScript builder compilation, 7 static pages generated, image built. Cached dependency stage used; no deployment. |
| Compose | Synthetic password environment with `docker compose --env-file .env.example config --quiet` | PASS, exit 0 |
| Runtime smoke | API with synthetic non-superuser DSN on loopback port 18085, then curl `/health`, `/ready`, protected risk route without session | PASS: HTTP 200, 200, 401; process stopped afterward |
| OpenAPI / diff | YAML parse of `docs/api/openapi.yaml`; `git diff --check` | PASS: OpenAPI 3.1.0 with 54 paths; diff check exit 0 |

An initial sandboxed mock test failed because the sandbox denied an `httptest` loopback listener; the same test passed with authorized loopback execution. During development the first risk insert test exposed a float-to-text PostgreSQL parameter encoding error, which was fixed by writing a formatted factor value; the final isolated suite passed. These failures are not counted as passing checks.

## Required scenario coverage

| Scenario | Evidence | Result |
|---|---|---|
| Criticality/exposure valid and invalid; unknown context | API loop across 1–5 and all four exposure values; invalid 6/PUBLIC rejected; first risk attempt with default NULL/UNKNOWN abstains | PASS |
| Unauthorized context mutation and tenant access | Administrator, Developer/custom denied mutation; other organization asset/finding access 404 | PASS |
| CVSS 3.0, 3.1, 4.0; invalid vectors and score mismatch | `riskcalc` version-specific vector fixtures using pinned Go CVSS library; incomplete/extra metric and inconsistent supplied score rejected; missing version rejected at API | PASS for tested base vectors and source-reported path |
| Evidence freshness and unknown-factor abstention | Separate stale finding with 31-day exploitability and 8-day threat evidence returns both expiry reasons and NULL output; default unknown factor returns INSUFFICIENT_DATA | PASS |
| Deterministic score, boundaries and round-half-up | Owner fixture A = 9.40 CRITICAL, B = 4.25 MEDIUM, C abstains; integer arithmetic tests classification boundaries 3.99/4.00, 6.99/7.00, 8.99/9.00 and half-up helper | PASS |
| Provenance/history and severity separation | Five factor rows sum to 9.40; snapshot retains evidence reference; asset history retains previous UNKNOWN; later asset update marks current assessment outdated; historical 9.40 row remains; Analyst LOW severity leaves scanner `high` untouched | PASS |
| ML request/response mock | Deterministic test-only P1–P4, readiness, missing model version, invalid label/JSON, unsupported confidence, timeout and unavailable response | PASS, **mock only** |
| Prediction persistence and isolation | Internal persistence boundary stores a `MOCK` record with risk/finding/model/version binding; operational read and accept reject it. A clearly synthetic `REAL`-provenance fixture in the disposable test DB exercises accept/override validation and preserves original priority. It is not evidence of an actual model. | PASS for database/decision code paths only |
| Analyst manual/accept/override | Manual P2 with reason persists when inference returns 503; missing reason rejected; synthetic same-finding accept/override succeed, same-priority override rejected | PASS for synthetic code paths |
| Cross-tenant, Developer/custom, audit | Other tenant denied, unassigned Developer denied, assigned Developer read allowed but mutation denied, custom mutation denied; risk/asset/manual audit entries present | PASS |
| Phase 03/04 regressions | Existing auth/RBAC and offline import integration tests included in full suite against separate test databases | PASS |

## Evidence limits

- The application records Analyst-provided source/reference and review time; tests do not establish external evidence credibility or legal ownership.
- Tested CVSS base vectors do not exhaust all possible vectors. The pinned library computes version-specific scores; unsupported vectors fail closed. The owner contextual formula is separate from official CVSS scoring.
- Mock responses do not prove final feature mapping, real FastAPI priority inference, model quality, calibration or confidence semantics. Phase 05H remains `WAITING_FOR_ML_TEAM`.
- The positive accept/override fixture is intentionally synthetic in a disposable database. Normal runtime cannot request real predictions yet and cannot present MOCK records as recommendations.
- Formal FR/TC statuses in the Requirements Master remain unchanged. No Phase 06 workflow or active scanning was tested.
