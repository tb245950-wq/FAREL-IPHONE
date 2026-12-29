# Phase 02 database design

**Phase 05 backend delta:** Goose v9 adds approved asset context, append-only risk evidence and severity history, reproducible contextual risk outputs, explicit analyst decision provenance and prediction provenance. Existing migrations 1–8 remain unchanged. The current isolated PostgreSQL 17 catalogue has 38 domain tables after v9. See [Phase 05 risk design](../architecture/CONTEXTUAL_RISK_DESIGN.md); the original Phase 02 text below is historical.

**Phase 04 implementation delta:** Goose v8 extends scope authorization, immutable occurrence provenance and separate analyst annotations. It preserves migrations 1–7 and brings the isolated PostgreSQL 17 catalog to 35 domain tables. See the [dictionary](DATA_DICTIONARY.md) and [Phase 04 completion report](../reviews/PHASE_04_COMPLETION_REPORT.md). The original Phase 02 analysis below is historical.

**Phase 03 implementation update:** retain three immutable canonical system roles and support organization-owned custom roles through Goose v6–7. [Schema impact](PHASE_03_RBAC_SCHEMA_IMPACT.md) and the Phase 03 delta in [data dictionary](DATA_DICTIONARY.md) describe the new schema. The Phase 02 text below remains historical for versions 1–5.

**Implemented schema for Phase 02 review:** 31 domain tables in PostgreSQL 17.12, plus Goose's `goose_db_version`. SQL migrations `00002`–`00005` are authoritative; [DATA_DICTIONARY](DATA_DICTIONARY.md) lists every column, type, nullability, default, PK, FK, UNIQUE, CHECK, index, FR reference and lifecycle rule from the migrated database. The [ERD](ERD.md) shows relationships and the [constraint matrix](CONSTRAINT_MATRIX.md) distinguishes database enforcement from application checks. Functional FRs remain `PLANNED` until their APIs and acceptance tests are implemented.

The controlling baseline is the XLSX Requirements & Traceability Master modified 2026-11-26, Drive ID `1pYF9rwT7G2uxjzez5TAR1n542U-ursnB`. Its title and 66 FR rows were verified; the older native Sheet yielded equivalent extracted text in Phase 01.1. [Decision register](DATABASE_DECISION_REGISTER.md) records owner directions and deferred policy choices.

## Why 31 tables

The original, untracked 29-table proposal could not represent an asset independent of one assessment target, or a reusable vulnerability identity independent of one finding. `assets` (tenant-local inventory) and `vulnerability_definitions` (tenant-local namespace/identifier) were added. `targets.asset_id` and `findings.vulnerability_definition_id` use composite tenant FKs. The 29 original entities were retained, including finding-local `vulnerability_references` for secondary identifiers. No AI/ML dataset or model artifact table was added beyond metadata already proposed.

## Identity and tenant boundary

- Shared database/shared schema. Every operational relationship uses `organization_id`; composite keys protect tenant and target/finding binding. Global `users`, `sessions`, role/permission catalogue and `ml_models` need separate access controls.
- PostgreSQL FKs and checks do not establish an active membership or permission. API queries must derive the selected organization from an authenticated member, bind it to every query and object, and reject wrong roles. `Store.InTenantTransaction` exposes a tenant-scoped read convention and maps PostgreSQL constraint errors; no generic CRUD or domain API was added.
- RLS is not enabled. Before enabling it, create separate migration and non-owner runtime roles without `BYPASSRLS`, define least privileges and transaction-local tenant context, verify pool reuse and no-context behavior, and test all policies. Phase 03 now provides a non-owner runtime credential and separate migration/bootstrap roles; see the Phase 03 database privilege document.

## Workflow integrity

- A finding is keyed by tenant, target, vulnerability definition and canonical endpoint, with a versioned fingerprint. Occurrences are separate per imported result and source record. The importer must define normalization and handle ambiguous matches without automatic merge.
- Severity is on `findings`; contextual factors on risk snapshots; model P1–P4 recommendations on `ml_predictions`; final human P1–P4 decisions on `priority_decisions`. Prediction is optional for a manual decision. Historical records have UPDATE/DELETE rejection triggers.
- `assessment_runs.run_kind` distinguishes initial from reassessment. One reassessment run can link multiple tasks through `remediation_task_assessment_runs`. A verification must reference the exact task/run/finding/target link and a result of that same run, plus an evidence reference and digest. This does not prove the method covered the task or that evidence is adequate; Security Analyst checks remain required.
- A database status enum cannot authorize closure. Phase 03 and later workflow code must check analyst role, successful relevant reassessment, evidence, valid transition, optimistic version and atomically insert verification/status history/audit. Remediation completion and ML priority cannot close a finding. No active scanning was added.

## Retention and transactions

No automatic purge, cascade deletion or permanent duration was implemented. FK restrictions preserve dependent records; append-only triggers protect listed provenance tables from routine mutation. A migration owner can still alter schema, so database access separation and backup controls are necessary. The approved policy for legal holds, erasure, backup expiry and archival remains outstanding. Use short transactions for ingestion and state changes, with rollback on any failed relationship or audit write. Synthetic fixtures are isolated under `apps/api/testdata/` and are not AI/ML training data.

## Phase 06 offline workflow delta

Goose v10–11 preserve migrations 1–9. v11 adds composite tenant/task/submission binding FKs without rewriting historical rows. Task states reuse the existing single `status` column, with immutable event and submission records. Each reassessment run can cover multiple tasks through separate existing junction rows bound to latest submission; immutable observations bind exact task/finding/target/run/result and source evidence. Verification references submission and observation. Private evidence bytes live in the dedicated Docker volume; PostgreSQL stores digest and tenant/task/actor metadata. The API performs semantic coverage, authority, sufficiency and all-task closure checks under row locks; composite FKs alone do not prove them. See [remediation](../architecture/REMEDIATION_DESIGN.md), [reassessment](../architecture/REASSESSMENT_DESIGN.md), and [verification](../architecture/VERIFICATION_DESIGN.md) designs.
