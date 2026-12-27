# Phase 02A/02B completion report

## Verdict

**Phase 02 database scope: COMPLETE.** The owner-selected controlling baseline is the November 26, 2026 XLSX Requirements & Traceability Master (Drive ID `1pYF9rwT7G2uxjzez5TAR1n542U-ursnB`). The title and 66 FR rows were checked; all FRs remain `PLANNED` and all TCs `NOT TESTED`. Design choices are in the [decision register](../database/DATABASE_DECISION_REGISTER.md). Phase 03 authentication and later workflow authorization have not started.

## Implemented schema and traceability

Final count: **31 domain tables**, 2 more than the 29-table proposal. The added `assets` and `vulnerability_definitions` support independent asset inventory and reusable vulnerability identity. Goose v1 is unchanged; new versions are `00002_identity`, `00003_assessment`, `00004_findings`, `00005_remediation`. `pg_catalog` on PostgreSQL 17.12 reported **31 primary keys, 48 foreign keys, 39 unique constraints, 31 check constraints and 83 domain indexes** (31 PK-backed, 39 unique-backed, 13 explicit). The [data dictionary](../database/DATA_DICTIONARY.md) lists all columns and constraints, and the [ERD](../database/ERD.md) matches the 31-table relationship model. SQL, not GORM AutoMigrate, is authoritative.

FR mapping: FR-001–013/064 identity, membership and tenant relationships; FR-019–026/065–066 assets, targets and assessment provenance; FR-027–035 definitions, findings and occurrences; FR-036–039 risk snapshots; FR-040–048 prediction priority and separate analyst decisions; FR-049–058 task, reassessment coverage, evidence, verification and closure structure; FR-062–063 audit history. These are schema mappings, **not** functional requirement verification. Reporting FR-014–018/059–061 can query these records in later phases; no report feature was implemented.

## Integrity and security result

Composite FKs prevent cross-tenant asset/target/assessment/finding/prediction/task/result relationships. The exact coverage junction and result FK bind verification to the correct tenant, finding, task and reassessment result; one run can cover several tasks. A closure trigger rejects direct close, requires `pending_verification → verified → closed`, and checks the latest recorded verification is passed at or after the finding's `last_seen_at`. Append-only triggers reject UPDATE/DELETE on 11 provenance tables. A synthetic rollback probe passed. These DB controls do **not** prove active membership, analyst authority, adequate coverage or genuine evidence. RLS remains disabled, by design, until separate runtime/migration roles and connection pooling tests exist. The current development DB credential is owner-level.

## Testing and recovery

The [test report](../testing/PHASE_02_DATABASE_TEST_REPORT.md) records actual commands and results. Fresh migration, v1 upgrade, repeated migration, positive/negative structural cases, 31 GORM mappings, backup/restore, restart persistence, API health/readiness, Go test/vet/build, worker test/vet/build, frontend lint/build, Compose config and diff/whitespace checks passed. Backup/restore used synthetic data only; the final restore had 2 organizations, 1 finding, 1 verification and Goose version 5. Down migrations deliberately refuse destructive rollback; an approved backup/restore procedure is required before any shared-data migration. Full Phase 02 Compose image builds were not rerun; Phase 01.1 previously verified core Compose runtime.

## Files and Git

Engineering worktree remains `feature/phase-01-foundation` at committed HEAD `cf936a2`; Phase 02 changes are **uncommitted**. Added SQL migrations 2–5, GORM persistence models/store/tests, synthetic seed, and database/test/review documents. Updated database design, ERD, schema review, constraint matrix, migration plan, roadmap, risk register and requirement traceability. The original ML worktree and its uncommitted AI/ML files remain untouched. No push or merge was made.

## Remaining risks and Phase 03 entry

Before exposing business APIs: implement authentication, active membership, role/object authorization and tenant selection server-side; define least-privilege runtime DB role and test any future RLS with pooling; finalize exact permission grants, finding normalization, risk formula, evidence adequacy, audit actor policy and retention/legal hold. The DB cannot block a database-owner client from altering its controls. Never allow generic CRUD to set finding closure. Keep active assessment disabled until sandbox authorization/network controls are tested. Actual ML contract/model work remains separately owned; only mock metadata/fixtures exist here. A shared-data rollout needs an owner-approved backup and restore rehearsal.

**Stop gate:** no Phase 03 implementation, AI/ML training, scanning, public deployment, remote push or merge was performed.
