# VulnSight

VulnSight is a finding-focused vulnerability management project. Phase 03 provides authentication, organization-scoped RBAC and a protected portal; Phase 04 adds tenant-scoped assets, targets, offline imports and findings. Phase 05 adds approved asset context, reproducible contextual risk and manual Analyst P1–P4 decisions. Phase 06 adds offline remediation, private evidence, reassessment coverage, verification, closure and reopening. Real ML inference and active scanning remain disabled. See the [Phase 06 decision register](docs/reviews/PHASE_06_DECISION_REGISTER.md).

## Local startup

Use Docker Engine, Compose, PostgreSQL 17 and loopback ports 3000, 3001 and 8083. Copy `.env.example` to `.env`, generate distinct local passwords for the PostgreSQL bootstrap, migration and runtime roles, and keep `.env` out of Git. Use a dedicated VulnSight database: provisioning transfers ownership of public schema objects. Do not apply these steps to a shared database without reviewing its objects and backup.

```bash
cp .env.example .env
docker compose config --quiet
docker compose up -d --build postgres redis
docker compose --profile tools run --rm provision
docker compose --profile tools run --rm migrate
docker compose --profile tools run --rm provision
docker compose up -d --build api worker website portal
```

The first provision creates the non-superuser migration/runtime roles. Goose versions 1–11 run as the migration role. The second provision grants narrow runtime table privileges. The API refuses a superuser or schema-owning runtime login. `APP_ORIGIN` must match the portal browser origin; production requires HTTPS. Local mail messages for invitations and reset tokens are written in the API container under `/tmp/vulnsight-mail`; configure and verify real mail delivery before production use. Private remediation evidence uses the persistent `evidence_data` volume, never a public static route. The API image includes read-only `./vulnsight-evidence-reconcile` to report missing/orphan files; `--quarantine` moves orphans only with all API writers stopped. No evidence is automatically deleted.

Create the first organization Administrator explicitly after migration using a password file readable only by its owner (mode `0600`); the password is never a CLI argument. For example, with an absolute local password-file path:

```bash
docker compose --profile tools run --rm --user "$(id -u):$(id -g)" -e BOOTSTRAP_EMAIL=admin@example.test -e BOOTSTRAP_ORG_NAME='Local Organization' -e BOOTSTRAP_PASSWORD_FILE=/run/bootstrap-password -v /absolute/path/to/password-file:/run/bootstrap-password:ro --entrypoint ./vulnsight-bootstrap migrate
```

On Linux, the explicit user ID lets the container read the owner-only mounted password file while keeping mode `0600`. The command creates one organization, one user and an Administrator membership in a transaction. Choose a real private address and a unique strong password for non-synthetic use. There is no public registration. The portal is at `http://127.0.0.1:3001`; the API health/readiness routes are at `http://127.0.0.1:8083/health` and `/ready`.

`docker compose down` preserves volumes. `make clean` removes volumes, so use it only for disposable data. Do not expose the local API/portal publicly. Docker host build networking can work around npm registry resets during image builds without changing runtime loopback bindings.
