# VulnSight engineering roadmap

**Phase 00: READY_FOR_REVIEW. Phase 01 and 01.1: COMPLETE for foundation scope. Phase 02A/02B: COMPLETE for database scope. Phase 03 onward: NOT_STARTED.** This plan follows the requested phase order and [audit](audit/REPOSITORY_AUDIT.md). The controlling master is the November 26, 2026 XLSX; FR priorities and `PLANNED` status remain unchanged.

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

## Immediate approval gate

Phase 00 documentation was integrated on the isolated feature branch by cherry-picking `e9a1ca9`. The owner selected the later XLSX and authorized Phase 02A/02B. The 31-table schema, Goose versions 2–5 and isolated PostgreSQL 17.12 verification are documented in the [Phase 02 completion report](reviews/PHASE_02_COMPLETION_REPORT.md). Phase 03 requires a separate instruction, active membership/role/object authorization, and least-privilege DB role design. AI/ML data generation, training, evaluation and artifact creation remain with that team.

No push, merge, GitHub Issue, public deployment or destructive action against existing data was performed in Phase 02.
