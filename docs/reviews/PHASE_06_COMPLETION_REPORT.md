# Phase 06 completion review — offline scope

**Review date:** 2026-12-29. **Verdict:** `PHASE_06_OFFLINE = COMPLETE` for the tested remediation, reassessment and verification workflow. `PHASE_05_REAL_ML = WAITING_FOR_ML_TEAM`. FR-065/066 controlled sandbox and active scanning remain unverified. This report records engineering evidence, not lecturer acceptance or a change to the controlling Requirements Master.

## Approval and reconciliation

The project owner approved DEC-P06-01–04 in the “PHASE 06A FINAL OWNER DECISIONS” prompt in this conversation on 2026-12-29. The decisions were reconciled with the Requirements Master XLSX dated 2026-11-26, Phase 03–05 authorization matrix, Goose 1–9 and existing finding/task/reassessment schema. [Phase 06A decision register](PHASE_06_DECISION_REGISTER.md) records the resulting lifecycle, evidence, coverage, verification and closure policy. Phase 06A is COMPLETE. The XLSX and AI/ML team files were not changed.

## Delivered implementation

- **Remediation:** Analyst task creation requires an existing approved Analyst P1–P4 decision, including a manual decision. Assignment and reasoned pre-submission reassignment require an active same-organization Developer. Developer progress is limited to the assigned task and approved transitions. Task events, notes, submissions and assignment history are preserved; version and row locks reject stale updates.
- **Evidence:** 10 MiB PDF/PNG/JPEG/TXT/JSON/LOG allowlist with content checks, UUID private storage names, SHA-256, authenticated attachment download, integrity validation and upload/download audit. A persistent Docker volume is owned by the nonroot API user. An operator reconciliation command reports missing/orphan objects and can quarantine orphans after writers stop.
- **Reassessment:** offline only, bound to approved current scope, target, finding and each latest task submission. Manual documented retest and supported Phase 04 scanner subset use explicit coverage and provenance. Scanner source namespace and exact finding context are enforced. Scanner-positive records preserve a new occurrence; imported URLs are not fetched.
- **Verification and finding lifecycle:** Analyst start and PASSED/FAILED/INSUFFICIENT_EVIDENCE decisions bind the exact task, latest submission, assessment run, observation and result. Contributors, including dual-role users, cannot verify their own work. Closure locks finding/tasks and requires every task's latest submission to have a passed verification, plus no newer contradictory occurrence. Reopening requires a newer same-identity occurrence and Analyst reason. Histories are retained.
- **Portal:** minimum protected remediation workbench for task list/detail, assignment, progress, notes, evidence, reassessment, verification and close/reopen actions. Backend permission and resource checks remain authoritative.

## Database and API impact

Goose 1–9 are unchanged. [v10](/home/partrick/Documents/vulsign_reksis/apps/api/internal/migrations/00010_remediation.sql) adds immutable task events/submissions/observations, evidence metadata, exact-submission references, a status CHECK extension and nondelegable `remediation.evidence.read`. [v11](/home/partrick/Documents/vulsign_reksis/apps/api/internal/migrations/00011_remediation_binding.sql) adds composite tenant/task/submission foreign keys. Isolated PostgreSQL 17 reports Goose version 11 and 41 domain tables. Runtime `vulnsight_app` has narrowly scoped DML grants and no superuser, role creation, database creation, RLS bypass or schema CREATE privilege. RLS remains disabled; tenant and assigned-resource predicates are enforced by the API.

New organization routes under `/organizations/{organizationID}` cover `/remediation-tasks`, task detail/history/reassign/progress/notes/evidence/download/verification, `/reassessments`, and finding `/close` and `/reopen`. The updated [OpenAPI contract](../api/openapi.yaml) lists 70 paths overall; protected operations use the existing session, membership and permission middleware. No active scanner execution route was added.

## Verification evidence

The [Phase 06 test report](../testing/PHASE_06_TEST_REPORT.md) records actual commands and observed outcomes: full Phase 03–06 Go tests against separate isolated PostgreSQL 17 databases with at least two Phase 06 organizations; Go vet/build; portal lint and fresh production build; Goose v11 and runtime privilege checks; Compose validation; loopback runtime smoke; OpenAPI structural parse; evidence-volume/reconciliation checks; Git diff check. The suite exercises positive and negative lifecycle, assignment, tenant, evidence, multi-task coverage, verification, closure, reopening, concurrency and regression paths. No result relies on a real ML model or active scan.

## Changed areas and Git state

Starting checkpoint: `bcda958` on `main`. Phase 06 changes are local and uncommitted. Changed areas: `apps/api/internal/httpapi/` handlers/tests, migrations 10–11, `apps/api/cmd/provision/`, `apps/api/cmd/evidence-reconcile/`, API Dockerfile, `docker-compose.yml`, portal protected workbench/proxy, README, OpenAPI, security/database/architecture/testing/review docs, traceability, risk register, roadmap and handover. The user-provided `VulnSight_Requirements_Traceability_Master(1).xlsx` remains untracked and untouched. No push or merge occurred.

## Remaining risks and Phase 07 entry conditions

- Manual evidence reference, claimed observation and asset-owner authorization require operational human review; string/digest checks alone do not prove authenticity. Retention duration remains a governance decision. Malware scanning and content disarm are absent.
- PostgreSQL and filesystem cannot commit atomically across a process crash; the reconciliation command reports crash orphans. Operators must run quarantine with API writers stopped.
- Phase 06 uses offline scope only. FR-065/066 need a separately authorized, isolated sandbox implementation and test before active scanning. Do not treat offline import as that verification.
- Real FastAPI remediation-priority inference, final feature contract and model evaluation await the ML team. Manual Analyst decisions keep the workflow usable without fabricated predictions.
- Before Phase 07, retain the protected backend contract and scope checks, arrange evidence retention/operational custody decisions, and plan browser-level acceptance testing for the minimum workbench. Phase 07 has not started.
