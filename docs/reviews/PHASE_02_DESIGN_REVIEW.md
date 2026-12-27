# Phase 02 database design review and approval gate

**Historical Phase 02 design gate; superseded by the owner's Phase 02A/02B directions.** This records the earlier 29-table review. The [database decision register](../database/DATABASE_DECISION_REGISTER.md), [31-table schema review](../database/SCHEMA_REVIEW.md) and [completion report](PHASE_02_COMPLETION_REPORT.md) record the approved design changes and executed PostgreSQL 17.12 evidence. Functional requirements remain unverified.

## Evidence and scope

On 2026-12-27 the engineering worktree `/home/partrick/Documents/vulsign_reksis-phase01` was clean on `feature/phase-01-foundation` at `cf936a28420c7467f0dc6712afe3b4fac5e637b1` before these docs. Phase 00 cherry-pick `3dbd15d` and foundation Goose migration 1 remain present. The separate original `machine-learning/traning` worktree contains the untracked `docs/04-data-design/PROPOSED_SCHEMA.sql` and associated ERDs, security matrix, workflow, inference contract and decision register. They were read but not edited. Phase 00 audit/traceability and Phase 01/01.1 completion reports were read from the engineering branch. Both connected Requirements Masters were fetched: the XLSX (modified 2026-11-26) and native Sheet (modified 2026-10-06) each returned 32,929 characters of extracted text, consistent with the Phase 01.1 byte-for-byte comparison. This does not inspect formulas, hidden cells, comments or approval history. The owner has not selected a controlling copy. The SRS remains Draft. FR-001–066 are `PLANNED`; TC-001–066 are `NOT TESTED`.

## Recommendation and table count

**Proposed review baseline: 29 candidate tables; approved final count: undecided.** No addition/removal from the existing 29-table proposal is recommended before the decisions below. The actual implementation may defer outbox, risk-factor or RBAC catalog tables if approved scope makes them unnecessary. There is no separate asset inventory, vulnerability-definition or reassessment-run table in the proposal; target, finding-local references and assessment runs currently carry those responsibilities. The need for those missing entity types must be confirmed against the controlling master. [Inventory](../database/DATABASE_DESIGN.md), [ERD](../database/ERD.md), [schema conflicts](../database/SCHEMA_REVIEW.md), [constraint matrix](../database/CONSTRAINT_MATRIX.md) and [migration plan](../database/MIGRATION_PLAN.md) are the design deliverables.

The candidate tenant strategy is `organization_id` on tenant rows plus composite FKs to same-tenant parents, active membership and object authorization in the Go API, with PostgreSQL RLS as proposed defense in depth after role/pooling tests. `users`, `sessions`, role catalog and model metadata need separate global access rules. No client-supplied tenant ID is trusted. PostgreSQL remains the source of truth.

## Classified decision register

`APPROVED` here means explicitly established scope or preserved technical baseline, **not** approval of a functional FR. All business rules below retain their proposed or blocked state.

| Decision | Status | Owner action needed / effect | FR |
|---|---|---|---|
| Preserve Goose version 1, PostgreSQL 17 target, design-only gate and AI/ML ownership boundary | APPROVED | Already stated in current instruction; no domain DDL now. | Foundation; all |
| Choose controlling Requirements Master and SRS revision | BLOCKED | Name source/revision/approver; reconcile full FR text before final schema. | All |
| Organization tenancy and global identity/model catalog | PROPOSED | Approve active-org selection, service principals, tenant lifecycle and RLS approach. | 001–013,064 |
| Exact roles, grants, deactivation and separation of duties | BLOCKED | Approve Security Analyst authority, admin limits, developer assignment and worker identity. | 009–013,043–058,064 |
| Target vs asset and authorized assessment scope | PROPOSED | Decide whether targets suffice; import/execution modes and sandbox policy. | 019–026,065–066 |
| Finding identity/deduplication and global vulnerability definitions | BLOCKED | Approve fingerprint inputs/version, endpoint normalization, collision/merge and reference model. | 027–035 |
| Risk factors, typed values, methodology and CVSS treatment | BLOCKED | Define schema and calculation provenance before factor table constraints. | 036–039 |
| ML P1–P4 **remediation priority**, separate from finding severity and analyst decision | APPROVED | Scope boundary stated by owner; inference schema/model/probability contract remains proposed with AI/ML team. | 040–048 |
| Prediction provenance, manual/override rationale and contract version | PROPOSED | Approve model metadata, snapshot, response validation and append-only decision rules. | 040–048 |
| Reassessment coverage across multiple tasks | REQUIRES_REVISION | Approve proof of per-task coverage, run type/chronology and who may assert link; matching target alone is insufficient. | 053–058 |
| Verification evidence, outcome and closure/reopening authority | BLOCKED | Define accepted evidence, successful run criteria, analyst permission and history/recurrence policy. | 053–058 |
| Audit immutability, system actor provenance and polymorphic object integrity | REQUIRES_REVISION | Specify DB privilege/trigger design, write path and retention; current SQL has no immutability enforcement. | 062–063 |
| Retention, legal hold, deletion and backup lifecycle | BLOCKED | Set periods, trigger events, evidence holds and recovery owner; no purge authorized. | 027–035,049–063 |
| Transactional outbox/Redis use | PROPOSED | Confirm a background workflow requiring it; PostgreSQL remains authoritative. | 023–026,040–046,049–058 |

## Implementation approval conditions

1. Owner selects the controlling master and explicitly approves the tenant, identity, authorization, finding identity, risk-factor, reassessment/verification, closure and retention decisions, or narrows the migration scope to decisions already approved.
2. Reviewed SQL/ERD source is brought into the engineering branch through a controlled diff without overwriting the original ML worktree; final table set, constraints and migration ordering are signed off.
3. AI/ML team and engineering agree on metadata and versioned inference persistence contract; no training code or artifacts are changed here.
4. Subsequent implementation uses isolated PostgreSQL 17 for constraint, migration repeatability and restore tests, plus Go persistence tests. Cross-tenant, wrong-finding prediction, wrong-task verification, unauthorized closure and history tampering are mandatory negative cases. No shared-data migration occurs without backup and recovery rehearsal.

**Risks/blockers:** unconfirmed requirement authority; untracked source SQL unavailable to reviewers of this branch; composite FK does not prove workflow relevance or actor permission; candidate RLS and append-only controls have no DDL/tests; retention and recovery remain owner decisions. Existing Phase 01 PostgreSQL 17.12 runtime evidence only covers the foundation migration. **Recommendation:** approve or revise the decisions and reviewed table scope in a subsequent instruction, then authorize domain migration work explicitly. Do not begin Phase 03, active scanning, ML training, push or merge as part of this gate.

## Review verification

Executed read-only Git inspection (`git status --short --branch`, `git rev-parse HEAD`, `git log -5 --oneline`), source/document reads and both connected master fetches. The six requested files exist; a local check counted 29 inventory rows and 29 ERD entities, found no trailing whitespace/tabs, and `git diff --check` exited 0. The new files are untracked, so `git diff --check` alone does not validate their contents; the explicit whitespace check covered them. No migration, PostgreSQL constraint test, Go test, Docker test, push or merge was run for this design review. All original ML worktree changes remain present and untouched.
