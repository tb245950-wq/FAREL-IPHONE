# Phase 01.1 completion report

## 1. Executive summary and verdict

**Phase 01 foundation: COMPLETE for its approved scope. Phase 02: NOT_STARTED.** The exact PostgreSQL 17 Alpine image, all six core Compose services, migrations, readiness failure/recovery, persistence, frontend builds and zero-advisory lockfiles were verified in an isolated project. The normal concurrent Docker build network had intermittent npm registry resets; all four images were built successfully with a documented Linux build-network fallback. No domain schema, authentication, ML training or active assessment was added.

## 2. Git reconciliation and changed files

The original `feature/phase-01-foundation` commit `a5c00e8` was confirmed on a clean isolated checkout. Phase 00 commit `e9a1ca9` contained only `docs/ROADMAP.md` and four `docs/audit/` files; it was fetched from the original repository and cherry-picked as `3dbd15d` without conflict. The original `machine-learning/traning` worktree and its uncommitted files remain untouched. Local `develop` remains at `main`/`8f45efe`; nothing was pushed or merged remotely.

Phase 01.1 changed the website and portal `package-lock.json` and added `.dockerignore` to each; parameterized Compose host ports and image tags; updated README, roadmap, audit traceability, risk register, system architecture and Phase 01 completion report; and added the three requested Phase 01.1 reports under `docs/testing`, `docs/security`, and `docs/reviews`. The Phase 00 docs are historical snapshots, while Phase 01.1 addenda state later evidence. No duplicate architecture or requirement document was created.

## 3. Dependency advisory findings

[Dependency security report](../security/DEPENDENCY_SECURITY_REPORT.md): `cross-spawn@7.0.6` was a transitive ESLint development dependency in both frontends and subject to critical Windows command injection advisory GHSA-ghv9-86vm-4v8m. A targeted lockfile update selected patched 7.1.2. Compatible lint dependency updates also cleared seven moderate advisories. Final host `npm ci` and `npm audit --audit-level=moderate` passed with zero advisories in each app; lint and production build passed. npm 12's `EALLOWREMOTE` during the prior lockfile update was avoided with npm 11 for lockfile regeneration, without disabling audit. This does not establish future audit status or domain security.

## 4. Docker runtime and test evidence

[Test report](../testing/PHASE_01_1_TEST_REPORT.md): isolated Compose project `vulnsight-phase011` used distinct image tags, named volumes and loopback ports. `postgres:17-alpine` reported server 17.12; PostgreSQL, Redis and API were healthy, and worker/website/portal ran. Host HTTP checks returned 200 for API health/readiness and both frontends. Portal reached API internally; Redis returned `PONG`. ML service was not started, yet API readiness was 200. Backend network was internal and PostgreSQL/Redis had no host bindings.

The foundation migration applied once and a second run made no change. When PostgreSQL stopped, `/ready` returned 503 and `/health` remained 200; readiness recovered after restart, and migration version 1 persisted. Invalid configuration exited 1 with field-specific errors. API/worker Go test, vet and build, frontend install/audit/lint/build, API/worker Compose image builds, website/portal Docker builds, Compose config, OpenAPI parse from Phase 01, HTTP tests and Git diff checks passed as recorded. Worker still has no test cases because it has no job logic.

## 5. Remaining blockers and risks

No blocker remains for the Phase 01 foundation scope. The Docker default build network intermittently failed portal `npm ci` with `ECONNRESET`/`ETIMEDOUT`; explicit website and portal builds using Docker's host build network succeeded, and Compose runtime succeeded with those images. README contains the tested fallback. This is an operational portability risk, not an application runtime failure. ESLint 9 emitted a deprecation notice but no final audit advisory. The [risk register](../audit/TECHNICAL_RISK_REGISTER.md) retains domain authorization, data integrity, model contract, and requirements-source risks for later phases.

## 6. Requirements and Phase 02 entry conditions

The later XLSX master and older native Sheet yielded identical extracted text across nine sections and all Phase 02 relevant FR rows; their metadata dates differ, and extraction does not prove formula/hidden-content or approval equivalence. The owner must select the controlling version. All FRs remain `PLANNED` and TCs `NOT TESTED` in the source. Before Phase 02 domain work, obtain explicit phase approval and decisions on identity/membership, organization scope, finding identity, assessment authorization, analyst decisions, remediation/verification relationships and recovery policy. Review the proposed schema against those decisions, then test migrations and invalid relationships on an isolated PostgreSQL 17 database. Do not treat this foundation's no-op migration as domain-schema verification.

The AI/ML team retains dataset, labeling, training, evaluation and model artifact ownership. ML will recommend P1–P4 remediation priority, separate from severity and Security Analyst authority. No Phase 02, auth, scanning, training, push or remote merge was performed.
