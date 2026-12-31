# Phase 07 frontend test report

**Date:** 2026-12-29. **Status:** implementation checks passed; authenticated browser acceptance remains pending. Tests used local loopback listeners and an isolated `postgres:17-alpine` 17.12 container with synthetic accounts in two organizations. No public service, external scanner, real ML inference, or production data was used.

## Executed checks

| Check | Actual command or observation | Outcome |
|---|---|---|
| Portal static checks | `npm run lint && npx tsc --noEmit` in `apps/portal` | PASS, exit 0 |
| Website static checks | `npm run lint && npx tsc --noEmit` in `apps/website` | PASS, exit 0 |
| Portal production build | `docker buildx build --network=host --load -t vulnsight-portal:phase07-local apps/portal` | PASS: Next.js 16.4.6 compiled and generated 17 static pages. Protected pages are streamed at request time. |
| Website production build | `docker buildx build --network=host --load -t vulnsight-website:phase07-local apps/website` | PASS after the final public CTA color change: four static pages generated. |
| API regression | `TEST_PHASE03_*_DSN=... TEST_PHASE04_*_DSN=... TEST_PHASE05_*_DSN=... TEST_PHASE06_*_DSN=... GOPROXY=off GOCACHE=/tmp/vulnsight-go-cache go test ./... -count=1` in `apps/api` | PASS with all four PostgreSQL-backed suites enabled: `internal/httpapi` 8.040s and all other packages PASS. |
| API static/build | `GOPROXY=off GOCACHE=/tmp/vulnsight-go-cache go vet ./...` and `go build ./...` | PASS, exit 0 |
| Migrations | Provision → `go run ./cmd/migrate` → provision for four new disposable phase-specific databases | PASS: Goose v1–11 applied to each on PostgreSQL 17.12. No Phase 07 migration was added. |
| Compose | `docker compose --env-file .env.example config --quiet` | PASS, exit 0 |
| OpenAPI structural check | Python YAML parse, unique named `operationId` assertion | PASS: OpenAPI 3.1.0, 70 paths, 38 unique named operations. This is not a full contract-conformance test. |
| Local runtime smoke | Isolated website, portal, API and PostgreSQL containers bound to `127.0.0.1`; GET website, API `/health` and `/ready` | Observed HTTP 200 for all three. |
| Synthetic access smoke | Login through portal proxy as Administrator, Security Analyst, Developer, read-only custom role and other-organization Analyst; query `/auth/me` and effective permissions | Observed HTTP 200 for valid accounts, HTTP 401 for unknown account; role permissions differed as approved. Cross-organization Admin asset read returned 404; Developer role-administration read returned 403. These are API smoke checks, not browser workflow tests. |
| Diff | `git diff --check` | PASS at report time. Untracked source/docs are reviewed separately because `git diff` excludes them. |

## Browser and viewport evidence

Firefox headless captured and the engineer visually inspected the public hero at [390](PHASE_07_WEBSITE_390.png), [768](PHASE_07_WEBSITE_768.png), [1024](PHASE_07_WEBSITE_1024.png) and [1440](PHASE_07_WEBSITE_1440.png) pixels. The visible navigation, headline and calls to action fit these widths. The [390px login form](PHASE_07_LOGIN_390.png) was also captured and inspected. These screenshots cover the first viewport only, not every page section, keyboard behavior or contrast ratio.

The headless `--screenshot` command sometimes captured only a Next.js streaming fallback on portal routes. A synthetic authenticated `/administration` screenshot was blank and is **not** accepted as visual evidence. Browser automation was unavailable; a later local Firefox retry was not executed because automatic approval review reported that the workspace was out of credits. Authenticated page rendering, forms, keyboard navigation, dark theme, dialogs, private evidence interaction and full role journeys require an interactive browser acceptance pass. No WCAG 2.2 AA compliance claim is made.

## Phase 07 scenario disposition

| Scenario group | Evidence / disposition |
|---|---|
| Public website navigation and responsive hero | Public screenshot and route smoke PASS for first viewport; link clicks and lower sections not browser-tested. |
| Login, logout, invalid credentials, session lifecycle | Backend regression and synthetic proxy login PASS; portal click journey pending. |
| Admin, Analyst, Developer, custom role, organization isolation, direct unauthorized requests | Backend regression and selected proxy negative checks PASS; permission-aware frontend navigation implemented but browser role journeys pending. |
| Asset/target, import, finding search, risk/abstention, manual priority, remediation, evidence, reassessment, verification, closure/reopening | Existing Phase 03–06 backend integration suite PASS and frontend screens compile; interactive frontend operations pending. |
| Real ML unavailable state | UI explicitly presents unavailable state and does not request mock predictions; actual browser presentation pending. |
| Loading, empty, error, mobile/table overflow, theme, keyboard and focus | Components implemented; public first viewport and mobile login inspected. Full interaction and accessibility verification pending. |

The backend suite proves API security and workflows within its synthetic fixtures. It does not prove every Phase 07 browser interaction. No master XLSX FR or TC status was changed.
