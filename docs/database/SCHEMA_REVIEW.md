# Phase 02 schema reconciliation

**Status: implemented for database integrity review.** Source was the 29-table `docs/04-data-design/PROPOSED_SCHEMA.sql` in the separate original ML worktree. It was read only and transformed into reviewed, numbered migrations on the engineering branch. Its original untracked file and AI/ML worktree were not changed. The controlling requirements baseline is the 2026-11-26 XLSX; no FR/TC status was changed.

| Difference from proposal | Reason / FR | Implementation |
|---|---|---|
| `assets` added; `targets.asset_id` required | Asset inventory separate from authorized assessment endpoint; FR-019–022 and owner domain coverage | Composite `(organization_id,asset_id)` FK; non-destructive archive state. |
| `vulnerability_definitions` added; finding references it | Reusable tenant-local vulnerability identity; FR-027–032 and DEC-08 | Namespace/identifier unique per tenant; composite finding FK and canonical endpoint uniqueness. |
| `assessment_runs.run_kind` and typed coverage FK | Initial run must not be used as reassessment; FR-054–056 | Junction requires `reassessment` run kind by composite FK. |
| Verification result and evidence fields added | Bind evidence to exact task, finding, run and result; FR-055–058 | Composite result/run/target FK, exact coverage FK, nonempty evidence ref/digest. |
| Decision reason required | Provenance for accept/override/manual; FR-046–048 | Nonempty reason and actor/time; optional prediction preserved. |
| Audit system actor field and XOR check | Distinguish human from system event; FR-062–063 | Exactly one of member actor or named system actor. Service identity authentication remains later work. |
| Session expiry check | Basic auth persistence integrity; FR-001–002 | Expiry after creation. |
| Append-only triggers and five query indexes | Preserve historical records and support tenant queries | Reject update/delete on 11 provenance tables; 13 explicit query indexes total. |

The final count is **31 domain tables**, **31 domain PKs**, **48 FKs**, **39 UNIQUE**, **31 CHECK** constraints, and **83 domain indexes** including PK/UNIQUE backing indexes (13 explicit query indexes). Counts come from `pg_catalog` on isolated PostgreSQL 17.12; Goose adds its own version table/PK separately.

Remaining semantic boundaries: active membership and role checks, evidence adequacy, report authenticity, risk formula, normalization collisions, state transition authorization, and legal retention cannot be established by these FKs alone. RLS remains off pending separate runtime role and pooling tests. The current schema has no permanent retention or delete cascade. See the [decision register](DATABASE_DECISION_REGISTER.md) and [Phase 02 completion report](../reviews/PHASE_02_COMPLETION_REPORT.md).
