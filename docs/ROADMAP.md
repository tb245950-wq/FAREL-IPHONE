# VulnSight engineering roadmap

**Phase 07 frontend implementation, 2026-12-29:** The public website and one permission-aware portal now cover the existing Phase 03–06 API workflows. Local Phase 06 checkpoint `f364ff4` preceded these changes. Lint, TypeScript, production builds and Phase 03–06 backend regressions passed on isolated PostgreSQL 17.12. Public first-viewport screenshots were inspected at 390/768/1024/1440px; authenticated browser journeys and accessibility acceptance remain pending. See the [Phase 07 review](reviews/PHASE_07_COMPLETION_REPORT.md) and [test report](testing/PHASE_07_TEST_REPORT.md). Phase 08 has not started; real ML and active-scan sandbox gates remain open.

**Phase 06 offline completion, 2026-12-29:** DEC-P06-01–04 approved one authoritative task lifecycle, private 10 MiB evidence on a dedicated volume, latest-submission reassessment coverage, non-self verification and `ALL_REQUIRED_TASKS_VERIFIED` closure. Phase 06A and the tested Phase 06 offline workflow are COMPLETE; see the [completion review](reviews/PHASE_06_COMPLETION_REPORT.md) and [test report](testing/PHASE_06_TEST_REPORT.md). Real model integration remains WAITING_FOR_ML_TEAM; FR-065/066 active-scan sandbox controls are unverified and Phase 07 has not started.

**Phase 05 owner resolution, 2026-12-29:** DEC-P05-01–12 resolved the contextual-risk design gate. Phase 05A is COMPLETE; Goose v9 and backend risk/manual-priority paths are under Phase 05 verification. Real model integration remains Phase 05H `WAITING_FOR_ML_TEAM`. The earlier OWNER_REVIEW_REQUIRED paragraph below is a historical Phase 05A snapshot; see the [current decision register](reviews/PHASE_05_DECISION_REGISTER.md).

**Phase 05A review, 2026-12-29:** Local Phase 03–04 checkpoint `998c065` created before Phase 05 work. The [Phase 05 decision register](reviews/PHASE_05_DECISION_REGISTER.md) identifies unresolved asset-context definitions, CVSS/threat source policy and contextual-risk methodology. Phase 05B–G implementation is paused at the owner design gate. Phase 05H real-model integration is `WAITING_FOR_ML_TEAM`; the existing severity prototype is not a priority service. No Phase 05 migration or runtime code was added.

**Phase 04 gate, 2026-12-28:** Owner decisions DEC-P04-01–10 resolved the design blockers. Phase 04A is complete and the offline core API implementation and isolated checks are recorded in the [Phase 04 completion review](reviews/PHASE_04_COMPLETION_REPORT.md). FR-065/066 sandbox execution remains a release blocker for active scanning.

**Current status, 2026-12-28:** Phase 01 and Phase 02 database scope and Phase 03 foundation are complete. Phase 04 implements asset/target records, approved offline scopes and assessments, bounded Nuclei JSONL/ZAP JSON import, findings and history. Functional FR/TC statuses in the controlling XLSX remain unchanged pending formal acceptance.

| Phase | Proposed deliverable and verification gate | Dependency |
|---|---|---|
| 00 Audit | Five audit/roadmap documents; source and worktree inventory; Compose syntax check. | Owner reviews source selection, risks and branch strategy. |
| 01 Foundation | Agree engineering branch; Go API structure/config/logging, PostgreSQL connection, migrations tooling, liveness/readiness; isolated build and Compose checks. | Approval to proceed; preserve ML branch work; remote `developer` is no longer advertised, so confirm the base. |
| 02 Database | Review proposed schema/ADRs, versioned migrations and synthetic development fixtures; PG17 constraint and recovery tests; align ERD. | Identity, tenant, finding and verification semantics approved. |
| 03 Auth | Password/session lifecycle, membership, roles, backend tenant/object authorization, protected portal, security tests. | Role/session decisions and schema. |
| 04 Core management | Authorized target/assessment records; scoped import, normalization, finding history and lifecycle. | Supported format, identity rules and sandbox decision; no active external scanning without authorization. |
| 05 Risk and ML | Contextual risk, versioned mock ML contract/client, prediction history, independent analyst decision and manual fallback; actual model only after AI/ML release evidence. | Risk/feature vocabulary and joint contract. |
| 06 Remediation | Task/evidence history, reassessment, analyst verification, controlled closure/reopen; state and negative authorization tests. | Verification rules and evidence coverage approved. |
| 07 Frontend | Public pages and portal flows backed by implemented APIs, accessible states, responsive and protected navigation; lint/build and workflow checks. | API availability and approved content. |
| 08 Reporting | Tenant-scoped dashboard, priority versus severity views, audit history and required report features; reconcile totals to PostgreSQL. | Stable schema and permissions. |
| 09 Deployment | Compose health, network/secret review, backup/restore on disposable data, ML outage behavior; documented local demo. | Functional core and deployment scope. |
| 10 QA/security | Full asset→finding→decision→remediation→verification workflow, tenant/role/constraint/contract tests, Docker smoke and dependency review. | Integrated application. |
| 11 Release docs | Architecture, ERD, OpenAPI, installation, user and ML integration guides, test/security evidence and limitations; no production claim without evidence/approval. | Completed test evidence and owner review. |

## Next gate

Phase 05 may begin only after its own risk/ML design gate. Reconcile asset criticality/exposure with FR-037 and the ML feature contract. FR-065/066 sandbox controls remain a release blocker for active assessment; no scanning or ML change is authorized by this roadmap.
