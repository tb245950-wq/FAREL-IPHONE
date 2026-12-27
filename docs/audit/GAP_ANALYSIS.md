# Phase 00 gap analysis

**Status: READY_FOR_REVIEW; implementation remains NOT_STARTED.** Evidence and source boundaries are in [REPOSITORY_AUDIT](REPOSITORY_AUDIT.md). Priority below is audit sequencing, not an amendment to the requirement master.

| Capability | Master reference | Current state | Next dependency |
|---|---|---|---|
| Identity, account and tenant access | FR-001–013, FR-064 | No application auth, membership or server-side authorization; only proposed tables/matrix. | Confirm roles, session/reset rules and tenant model; implement/test denial and cross-tenant isolation. |
| Target, scope and assessment | FR-019–026, FR-065–066 | No API or worker workflow. Compose flag defaults assessment off. | Approve authorized sandbox boundary and whether V1 imports results only or runs active assessment. |
| Finding ingestion and lifecycle | FR-027–035 | No importer, normalized finding store, occurrence history or transitions. | Agree supported input format and finding identity/dedupe rules; implement versioned schema first. |
| Contextual risk | FR-036–039 | No risk API or persisted calculation; proposed SQL only. | Approve factor definitions, versions, missing data and calculation/analyst review. |
| Recommendation and human decision | FR-040–048 | ML runtime prototype responds with severity-shaped priority, lacks model version; no API client/persistence/manual analyst path. | Agree versioned contract with AI/ML team; build mock and manual path before actual model. |
| Remediation and verification | FR-049–058 | No tasks, evidence, reassessment or closure in app code. | Approve transitions, evidence/coverage and analyst authority. |
| Dashboard, report and audit | FR-014–018, FR-059–063 | Both UIs are starter templates; no queries, exports or app audit records. | Build on tenant-scoped PostgreSQL data, distinguish predictions from decisions. |
| Operations and release | Master has no detailed NFR/testable operational targets | Compose syntax passes; no app build, PG17 migration, backup, restore, smoke or E2E evidence in this phase. | Define measurable security, recovery and availability criteria before release claims. |

## Architecture inconsistencies

- Local design documents repeatedly say `TRACEABILITY_PENDING` because they predate discovery of the connected master. Their mappings and proposed rules need reconciliation, without silently rewriting or approving those existing documents.
- Draft SRS labels P1–P4 as remediation **priority**. Current ML endpoint calls the same label `predicted_severity`, conflating vulnerability severity and priority. Proposed `INFERENCE_DATA_CONTRACT.md` uses priority but is explicitly incompatible with current code.
- `PROPOSED_SCHEMA.sql` is a design artifact, while Compose offers PostgreSQL 17. No versioned migration or PG17 result connects the two. Prior PG18 fixture checks do not prove PG17 compatibility or application authorization.
- Docker startup ordering waits for PostgreSQL and Redis health, but API/worker do not open either connection. Portal waits only for API process start, not readiness. ML readiness lacks a configured artifact digest in Compose.
- `.env.example` contains frontend/API URLs and JWT placeholders that current app code does not consume. These are configuration intent, not implemented controls.

## Decisions to resolve before dependent implementation

1. Confirm controlling version and approval status of the draft SRS and two master copies, then reconcile `docs/reviews/REQUIREMENT_RECONCILIATION.md` and ADR-P01 without inventing new FR IDs.
2. Confirm branch ownership/base and a safe destination for Phase 01 work, given uncommitted AI/ML changes on `machine-learning/traning`.
3. Approve tenant membership, actual role permissions, password/session lifecycle, and service identity; preserve Security Analyst authority.
4. Choose supported assessment import formats and finding identity; active scanning requires authorized target, sandbox and network controls before use.
5. Decide contextual risk formula, priority vs severity vocabulary, ML feature/version contract and manual fallback. AI/ML team owns model/data evidence.
6. Decide reassessment coverage, verification evidence, closure/reopening transitions, audit retention and storage. `docs/reviews/DESIGN_DECISION_REGISTER.md` records provisional ADR-P01–P14.

Phase 01 may be reviewed only after the user approves moving beyond this gate. Requirement-specific design choices remain **BLOCKED** until controlling sources and owner decisions are confirmed.
