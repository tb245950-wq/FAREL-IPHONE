# Phase 02 migration and recovery plan

**Implemented on isolated PostgreSQL 17.12; no shared database migrated.** Goose version 1 (`00001_foundation.sql`) remains byte-for-byte unchanged. SQL migrations are authoritative; GORM AutoMigrate is not used.

| Version | File | Dependency group / table count |
|---|---|---|
| 1 | `00001_foundation.sql` | Existing foundation no-op; preserved. |
| 2 | `00002_identity.sql` | Organization, users, memberships, roles, permissions, grants, sessions (8). |
| 3 | `00003_assessment.sql` | Asset, target, scope, assessment, run, result (6). |
| 4 | `00004_findings.sql` | Definition, finding/occurrence, references, risk, model/prediction, decision (9). |
| 5 | `00005_remediation.sql` | Task, coverage, updates/evidence, verification, history, audit/outbox, append-only triggers (8). |

Each `Up` uses Goose's default transaction, so failure does not advance its version. The `Down` section deliberately raises an exception: deleting business tables would destroy history. Recovery uses a verified backup restored into a separate database, followed by row-count, constraint and Goose-version checks. Never run `down`, `DROP ... CASCADE`, volume removal or retention purge on a real environment. The isolated test restored a synthetic dump with two organizations, one finding and one verification at version 5, and a container restart preserved the source rows.

Before any environment with user data: review source and data compatibility; take a backup; rehearse restore into a separate PostgreSQL 17 instance; verify row counts, FKs and application queries; schedule owner-approved migration; keep migration and runtime credentials separate; and record rollback decision/owner. Current Compose uses one development DB credential, so least-privilege runtime role and RLS are future security work, not claimed here.

The reusable upgrade test runs version 1 on a fresh isolated database, confirms no domain tables, applies 2–5, repeats `Up` without changes, verifies Goose version 5, and confirms an attempted destructive `Down` is rejected without changing the version. The integration test uses a disposable database, wraps all synthetic relationship fixtures in a rollback transaction, and asserts constraint failures and tenant-scoped reads. The synthetic seed is `apps/api/testdata/phase02_seed.sql`; it is not embedded in Goose and has unusable password placeholders.
