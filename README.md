# VulnSight

VulnSight is a finding-focused vulnerability management project for authorized web assessments. The current engineering foundation exposes API health and readiness, a versioned migration command, and static website/portal pages. Authentication, finding workflows, and a trained ML model are not part of this foundation.

## Local startup

Requirements: Docker Engine with Compose and free loopback ports 3000, 3001 and 8083. Copy `.env.example` to `.env`, replace its disposable password placeholders with local values, and keep `.env` out of Git. `DATABASE_URL` must use the same database, user and password as the PostgreSQL settings and the Compose hostname `postgres`.

```bash
cp .env.example .env
docker compose config --quiet
docker compose up -d --build postgres redis api worker website portal
docker compose --profile tools run --rm migrate
docker compose ps
```

Check `http://127.0.0.1:8083/health`, `http://127.0.0.1:8083/ready`, the website at `http://127.0.0.1:3000`, and the portal placeholder at `http://127.0.0.1:3001`. The API requires PostgreSQL; Redis and ML inference are not required for its readiness. The migration command is explicit and currently records only foundation version 1. The ML service can be tested separately; `/ready` there requires a verified model artifact.

`docker compose down` stops these services and preserves volumes. Do not run `make clean` against data you want to keep: it removes volumes. For an isolated test project, use a unique Compose project name, image tag and loopback ports with a separate environment file; see the Phase 01.1 test report for the tested configuration. No public deployment or active scanning is authorized by these instructions.

On the tested Linux host, Docker's default build network intermittently reset npm registry connections during the portal build. If that occurs, build the two frontend images with Docker's host **build** network, then start Compose without rebuilding them. This changes build networking only; runtime Compose networks and loopback port bindings remain as configured.

```bash
docker build --network=host -t vulnsight-website:local apps/website
docker build --network=host -t vulnsight-portal:local apps/portal
docker compose build api worker
docker compose up -d --no-build postgres redis api worker website portal
```

Architecture and API contracts are in `docs/architecture/` and `docs/api/openapi.yaml`. Phase results and current limitations are in `docs/testing/` and `docs/reviews/`.
