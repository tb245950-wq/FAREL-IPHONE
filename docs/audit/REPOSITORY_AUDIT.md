# Phase 00 repository audit

**Status: READY_FOR_REVIEW.** Snapshot: 2026-12-27 (Asia/Jakarta). This is a static, read-only audit of application and ML code. The only writes for this phase are the five requested audit and roadmap documents. No runtime, database, model, or deployment acceptance is claimed.

## Sources and repository state

- Working directory: `/home/partrick/Documents/vulsign_reksis`; `origin` is `https://github.com/tb245950-wq/FAREL-IPHONE.git`; a separate `local` bare remote exists. Current branch and HEAD: `machine-learning/traning`, `30e3100` (`origin/machine-learning/traning`). Baseline tag `baseline-v1`, `main`, `origin/main`, and the stale local tracking ref `origin/developer` point to `8f45efe2be1a9df858d45f78af918fbe671a7edc`. A subsequent `git ls-remote --heads origin` showed only `main` and `machine-learning/traning` on GitHub; `developer` is no longer advertised there.
- `git diff 8f45efe HEAD` reports only two added CSVs: `ML-Service/asset_inventory.csv` and `ML-Service/vuln_summary.csv` (3,920 added lines). This comparison excludes working-tree changes and untracked files.
- Before this report, the worktree had modified `apps/ml-service/Dockerfile` and `apps/ml-service/app/main.py`; untracked `AGENTS.md`, `README-08.md`, `ai-ml/`, `apps/ml-service/AGENTS.md`, `apps/ml-service/tests/`, `apps/ml-service/train-model/`, and `docs/`. These are existing user/team work and were preserved. `.env` is ignored; its contents were not read. `.env.example` is tracked and contains sample values only.
- Repository `README.md` is only a title. `README-08.md` is an untracked baseline review guide, not product acceptance evidence. Local `docs/reviews/` and `docs/03-system-design/`, `04-data-design/`, `06-security/`, `07-machine-learning/` contain substantial **untracked, proposed** design and review work. They must not be mistaken for implemented features or merged requirements.

## Requirements located

The workspace contains no copy of the official Project Overview or Requirements & Traceability Master. Connected Drive contains [CYB-09 Project Overview file](https://drive.google.com/file/d/11tt6OYojUOj5iCaBv9zludSrrK_uS96R/view), titled `DragonAltar_M09_ProjectOverview.pdf` but internally headed **VulnSight SRS, version 1.0, Draft**, and [VulnSight Requirements & Traceability Master](https://docs.google.com/spreadsheets/d/1pYF9rwT7G2uxjzez5TAR1n542U-ursnB/edit), an XLSX last modified 2026-11-26. A [native Sheet with a similar title](https://docs.google.com/spreadsheets/d/1374ukYM04XQo5HxvMWy4kya9H6wSF2NjTTV5c2oilKY/edit) was also found, last modified 2026-10-06. The later XLSX was used for this audit; the owner must confirm which copy is controlling. The XLSX has 10 NEEDs, 66 FRs (`FR-001`–`FR-066`), 11 design IDs and 66 test cases. FR/design entries are `PLANNED`; test results are `NOT TESTED`. Its presence resolves *source discovery*, not approval or verification. Existing review files claiming the master was unavailable are historical and now stale.

## Current implementation and gaps

| Area | Observed implementation | Missing or unverified |
|---|---|---|
| Go API | `apps/api/cmd/server/main.go` uses `net/http`; `GET /health` returns JSON. `go.mod` has no third-party dependencies. | Readiness, DB access, migrations, auth, tenant authorization, business routes, input validation, OpenAPI, ML client, tests. `DATABASE_URL`, `REDIS_URL`, and `ML_SERVICE_URL` from Compose are unused by the API. |
| Go worker | `apps/worker/cmd/worker/main.go` logs startup and waits for SIGINT/SIGTERM. | Queue consumption, idempotency, persistence, retry, assessment jobs, tests. Compose connection variables are unused. |
| Database | Compose selects `postgres:17-alpine` with volume and `pg_isready`. `docs/04-data-design/PROPOSED_SCHEMA.sql` models 29 tables and composite tenant relationships. | No versioned migrations or live application schema, repository, seed, or app DB tests. SQL is review-only. Prior `docs/reviews/POSTGRESQL_17_VALIDATION_REPORT.md` reports a limited disposable PG18.7 test and explicitly no PG17 validation. |
| Redis | Compose selects Redis 7 with AOF and volume. | No API or worker Redis use; no business record should depend on it as source of truth. |
| Website and portal | Separate Next.js 16.4.6/React 19.3.0 projects; both `page.tsx` files remain starter pages. | Product pages, portal auth and protected routes, API integration, UI states, frontend tests. |
| ML runtime | Modified `apps/ml-service/app/main.py` offers `/health`, `/ready`, `/predict`, schema checks and a SHA-256 pin before `joblib.load`; untracked unit tests exist. | No model artifact readiness evidence or Go integration. Response uses `predicted_severity: "P2 - High"`, while the master and proposed contract require a distinct P1–P4 **priority**, model version, prediction ID/history and analyst decision. Compose does not supply `MODEL_SHA256`, so normal model readiness is expected to be unavailable unless externally configured. Existing tests were inspected, not run. |
| Infrastructure | Compose defines website, portal, API, worker, ML, PostgreSQL and Redis; internal backend network, local host port binding, persistent volumes; `docker compose ... config --quiet` passed. | No running service, build, backup/restore, dependency health for API, readiness for API/worker, or deployment validation was checked. `make clean` uses `down -v` and would delete local volumes; do not use against existing data. |
| Documentation and tests | Proposed ERD, SQL, workflow, authorization, ML contract and review reports; untracked ML tests and SQL constraint scripts. | No OpenAPI 3.1 file, versioned migration, Go tests, frontend product tests, or end-to-end proof found. Historical reports are bounded evidence, not current runtime results. |

The intended finding-centric chain in the draft SRS and master is target/assessment → imported and normalized finding → contextual risk → ML priority recommendation → Security Analyst validation or override → remediation → reassessment and verification → closure or reopening. Current application code implements none of those business transitions. The proposal docs describe the chain but remain unapproved.

## Ownership and branch boundary

Engineering owns Go API/worker, PostgreSQL migrations, portal/website, Compose, auth, ML client/contract and application-side prediction history. AI/ML owns data generation, preprocessing, labels, training, evaluation and artifacts. `apps/ml-service/` contains existing team changes and is not an engineering-owned training workspace. `ML-Service/` CSVs are read-only pending provenance review. `ai-ml/governance/` policies are PROPOSED; no gate is proof of approval. Analyst decisions and closure remain human-authorized.

Before Phase 01, agree on an engineering branch based on the intended development base (currently remote `main`/`8f45efe`), while preserving this ML branch and all uncommitted work. Do not cherry-pick or overwrite team files without review. Branch choice and requirement source selection require owner confirmation.

## Audit commands and limits

Executed: `git status --short --branch`, `git remote -v`, `git ls-remote --heads origin`, `git log`, `git branch -a`, `git cat-file`, `git diff --stat/name-status`, `git ls-files`, `git check-ignore`, `rg`, `ls`, `find`, `cat`/`sed` on nonsecret sources, connected Drive search/fetch, and `docker compose -f docker-compose.yml -f docker-compose.dev.yml config --quiet` (exit 0). No `go test`, `npm run lint/build`, container start, schema application, or ML test was run in this read-only phase. Compose parsing is not service health.
