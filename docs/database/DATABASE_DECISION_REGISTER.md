# Phase 02 database decisions

**Design gate: APPROVED for Phase 02B by the owner's Phase 02A/02B instruction, with the bounds below.** The controlling baseline is `VulnSight_Requirements_Traceability_Master(1).xlsx`, modified 2026-11-26, Drive ID `1pYF9rwT7G2uxjzez5TAR1n542U-ursnB`. Its title, 66 FR rows and content were checked against the prior Phase 01.1 extraction comparison; the older native Sheet yielded equivalent extracted text but is not controlling. FRs remain `PLANNED` and TCs `NOT TESTED`.

| Decision | Status | Phase 02 treatment / remaining boundary |
|---|---|---|
| DEC-01/02 source and stack | APPROVED | XLSX baseline, PostgreSQL 17, Goose and GORM. SQL migrations alone define schema. |
| DEC-03 table set | APPROVED | 31 tables: 29 candidate tables plus `assets` and `vulnerability_definitions`. They supply requested logical inventory/definition capabilities without overloading target or finding-local reference. |
| DEC-04/05 tenancy | APPROVED | Shared schema, tenant key on operational rows, composite FKs, tenant-scoped persistence methods. Server-side authorization remains Phase 03. |
| DEC-06 RLS | PROPOSED | No policies enabled in Phase 02. Runtime role must be non-owner without `BYPASSRLS`, migration role separate, tenant context transaction-local, pooled connections tested before policy activation. Current Compose uses one DB role; RLS cannot be claimed. |
| DEC-07 roles | APPROVED | Seed only Administrator, Security Analyst, Developer; grants are data and application authorization is deferred. No worker/ML application role invented. |
| DEC-08 finding identity | APPROVED | Tenant + target + vulnerability definition + canonical endpoint form the stored identity; versioned fingerprint and per-report occurrences. Canonicalization algorithm and ambiguous cross-tool equivalence require importer review; no auto merge. |
| DEC-09/10 priority and decision | APPROVED | Severity on finding, context in risk snapshot, P1–P4 in prediction, independent analyst decision with actor/reason/time; prediction optional. Model contract and actual inference remain separate. |
| DEC-11/12 coverage and evidence | APPROVED | One run links many tasks through exact task/run/finding/target junction. Run kind is `reassessment`; verification binds a result from that same run and an evidence reference/digest. Relevance and adequacy need analyst/API checks in later phases. |
| DEC-13 closure | APPROVED | DB status enum, immutable history/audit/prediction/decision/verification records; API must atomically check analyst permission, successful relevant verification and state transition before close. No generic CRUD endpoint. |
| DEC-14 lifecycle/retention | APPROVED for non-destructive storage; BLOCKED for purge policy | Restrictive FKs, no automatic deletes or permanent retention duration. Legal hold, export and erasure procedure remain owner decisions. |
| DEC-15 assessment | APPROVED | Active scanning stays disabled. Scope authorization records and sandbox checks must precede any future execution. |

**No material schema decision is left unresolved for a non-destructive Phase 02B migration.** Exact role grants, risk calculation, endpoint canonicalization, verification sufficiency, RLS rollout and retention duration remain application/policy decisions and are deliberately not encoded as invented business rules. Database constraints enforce structural invariants; Phase 03 and later must enforce actor authority and semantic coverage.
