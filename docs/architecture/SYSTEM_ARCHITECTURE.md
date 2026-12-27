# VulnSight system architecture — Phase 01

**Status:** foundation implemented for review. No finding workflow or security control is claimed as complete. The controlling Requirements Master and business decisions remain pending owner confirmation. Phase 00 audit commit `e9a1ca9` was cherry-picked into this feature branch as `3dbd15d`; the original documentation branch remains separate.

## Runtime boundary

```mermaid
flowchart LR
  Browser --> Website[Next.js website]
  Browser --> Portal[Next.js portal]
  Portal --> API[Go Gin API]
  API --> PG[(PostgreSQL 17)]
  API -. future versioned inference contract .-> ML[FastAPI ML service]
  Worker[Go worker stub] -. future queue consumer .-> Redis[(Redis)]
```

PostgreSQL is the only planned authority for application records. Redis is provisioned but not connected: neither API nor worker has a queue/cache consumer in Phase 01. The ML service is not a startup or readiness dependency for the API. ML will recommend remediation **priority P1–P4**, distinct from vulnerability severity and from the Security Analyst's decision. No model contract has been adopted in this phase.

The API and portal share `frontend` and `backend` Compose networks; PostgreSQL, Redis, ML and worker are on the internal backend network. Host bindings in Compose are loopback only. The portal waits for API readiness, and the API waits for PostgreSQL health. The website remains independent. A `tools` profile provides an explicit migration command. Compose configuration is local development infrastructure, not public deployment approval.

## Data and authority

No business schema is installed. The foundation migration only establishes Goose version bookkeeping. Domain design in earlier local review documents remains proposed. Future routes must derive organization scope server-side, enforce roles and object checks, validate input, write audit history and keep prediction/decision records separate. Active assessment remains disabled pending authorized sandbox policy. Phase 01 contains no scanner, authentication or business API.

## Operational flow

`/health` checks API process liveness and does not query dependencies. `/ready` checks PostgreSQL with a two-second timeout and returns 503 on failure. API startup requires a valid `DATABASE_URL` and a reachable PostgreSQL connection; absent/invalid configuration exits with a field-specific error that omits credentials. SIGINT/SIGTERM initiates a ten-second graceful HTTP shutdown. Structured request logs include method, matched route, status and duration, without request bodies or connection strings.

For local development, run the migration explicitly with `docker compose --profile tools run --rm migrate` after the PostgreSQL service is healthy. It is not run automatically when the API starts. Do not use `make clean` on a database with data because it removes volumes.
