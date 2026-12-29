# Design traceability matrix

## Phase 06 offline workflow addendum (2026-12-29)

The owner approved DEC-P06-01–04 in this conversation; see the [decision register](PHASE_06_DECISION_REGISTER.md). The controlling workbook remains unchanged; implementation and test evidence do not automatically change its FR/TC approval states.

| Requirement | Design/API/database path | Verification focus |
|---|---|---|
| FR-049–053 | Priority-gated Analyst assignment/reassignment, Developer progress/notes, private evidence, immutable task/submission/event history | Active assignee, tenant, state/version, file integrity and private download tests |
| FR-054–055 | Approved offline scope and exact per-task latest-submission coverage/observation on reassessment run | Multi-task coverage, timing, wrong task/target/scope and scanner omission denial |
| FR-056–058 | Analyst non-self verification, PASSED/FAILED/INSUFFICIENT_EVIDENCE, all-task closure and evidence-backed reopening | Inconclusive/stale/missing coverage, new occurrence, optimistic closure and history tests |
| FR-064 | Session/membership/permission middleware plus tenant and assigned-resource predicates on every new route | Two synthetic organizations and negative cross-tenant cases |
| FR-065–066 | Active scanner execution remains disabled | Not verified by offline import; separate sandbox implementation and test evidence needed |

## Phase 05 backend addendum (2026-12-29)

Owner decisions DEC-P05-01–12 are recorded in the [Phase 05 register](PHASE_05_DECISION_REGISTER.md). This is engineering traceability against the unchanged Requirements Master; FR/TC statuses remain PLANNED/NOT TESTED pending formal acceptance. Actual evidence is in the [Phase 05 test report](../testing/PHASE_05_TEST_REPORT.md).

| Requirement | Implementation | Verification boundary |
|---|---|---|
| FR-036–037 | Append-only versioned CVSS evidence; asset criticality/exposure; exploitability/threat source/ref/time/freshness; separate analyst severity | API, vector and stale-evidence tests; external source credibility relies on Analyst review |
| FR-038–039 | `CONTEXTUAL_RISK_WEIGHTED_V1` integer arithmetic, abstention, factor snapshot/history/outdated flag | Owner fixtures A/B/C and two-tenant integration; policy weights are not empirical model weights |
| FR-040–045 | Versioned Go ML transport adapter, test-only mock and prediction persistence boundary | Mock contract only; real FastAPI priority inference and model performance remain Phase 05H pending |
| FR-046–048 | Same-finding accept/override routes, justified manual P1–P4, immutable decisions | Synthetic-only positive/negative decision tests; no real model claim |
| FR-064 | Active membership, permission and tenant/assigned-finding filters | Cross-tenant, Developer and custom-role tests |

## Phase 04 implementation addendum (2026-12-28)

The controlling Requirements Master XLSX remains unchanged; these are engineering links and test evidence, not FR/TC acceptance. Owner decisions: [DEC-P04-01–10](PHASE_04_DECISION_REGISTER.md). Actual tests: [Phase 04 test report](../testing/PHASE_04_TEST_REPORT.md).

| Requirements | Implementation | Evidence and limit |
|---|---|---|
| FR-019–022 | Asset/target tenant CRUD and archival; target permissions mapped to asset operations | Two-tenant API integration; criticality/exposure deferred to FR-037 |
| FR-023–026 | Draft/approved/revoked scope, authorized offline assessment, runs and history | Scope, self-approval, cross-tenant, lifecycle and revocation tests; no active execution |
| FR-027–028 | Bounded Nuclei JSONL and ZAP Traditional JSON import in one transaction | Format, size, boundary, rollback, replay and no-network tests; authorized export compatibility not established |
| FR-029–035 | Source-separated definitions, versioned fingerprint, findings, occurrences, analyst annotations and history | Query/source separation, deduplication, search, assignment and immutable-field tests; closure reserved for Phase 06 |
| FR-064 | Membership middleware plus tenant and assigned-resource SQL predicates | Two synthetic organizations; wrong-tenant and unassigned access denied |
| FR-065–066 | Active scanning disabled; scope reference required for offline import | No scan route; sandbox controls remain unimplemented and requirements unverified |

**Tujuan:** menghubungkan kebutuhan ke artefak; **Scope:** design core; **Status:** PROPOSED; **Sumber:** Project Overview dalam percakapan, discovery; **Requirement:** TRACEABILITY_PENDING. **Asumsi:** NEED-01–08 hanya seperti tercantum dalam overview, belum diverifikasi terhadap master. **Open decisions:** ADR-P01. **Acceptance:** owner melengkapi referensi resmi evidence → problem → stakeholder → need → FR → approved DES → implementation → TC → verification → acceptance.

| Design ID (provisional) | Artefak | Requirement ID | Stakeholder need | Entity | Business rule | Proposed test | Status |
|---|---|---|---|---|---|---|---|
| PD-01 | CORE_WORKFLOW WF-01/02 | TRACEABILITY_PENDING | NEED-05/06 | users, members, roles | auth, tenant/role check | expired session, IDOR | PROPOSED |
| PD-02 | CORE_WORKFLOW WF-03/04 | TRACEABILITY_PENDING | NEED-01 | targets, assessments, runs | target authorized | scope expired ditolak | PROPOSED |
| PD-03 | FINDING_NORMALIZATION | TRACEABILITY_PENDING | NEED-01 | findings, occurrences | no uncertain merge | duplicate dan ambiguity | PROPOSED |
| PD-04 | ML_DATA_DESIGN, risk | TRACEABILITY_PENDING | NEED-02/03 | risk_assessments | unknown bukan zero | missing factor | PROPOSED |
| PD-05 | INFERENCE_DATA_CONTRACT | TRACEABILITY_PENDING | NEED-03 | predictions, decisions | analyst owns priority | ML unavailable/manual | PROPOSED |
| PD-06 | STATE_MACHINE | TRACEABILITY_PENDING | NEED-04 | tasks, verifications, history | close after verification | fail/inconclusive tidak close | PROPOSED |
| PD-07 | SECURITY_DATA_DESIGN | TRACEABILITY_PENDING | NEED-05/06 | tenant-owned tables | no cross-tenant access | composite FK + IDOR | PROPOSED |
| PD-08 | DATA_ARCHITECTURE | TRACEABILITY_PENDING | NEED-07/08 | findings, audit | report scoped | aggregation lintas tenant | PROPOSED |

Evidence REF-xx, PROB-xx, stakeholder, FR, DES dan TC hanya contoh overview atau belum diverifikasi; jangan gunakan sebagai bukti resmi. Implementasi terkait belum ada, belum ada test/verification/acceptance. **Business/security:** menjaga provenance dan evidence aktual, bukan mengarang status VERIFIED.

## Phase 2

Rekonsiliasi scope/fungsional/nonfungsional di [REQUIREMENT_RECONCILIATION](REQUIREMENT_RECONCILIATION.md); semantic FK di [SEMANTIC_INTEGRITY_MATRIX](../04-data-design/SEMANTIC_INTEGRITY_MATRIX.md), dataset dan label di `docs/07-machine-learning/`. Semua pengaitan formal dan acceptance tetap TRACEABILITY_PENDING; bukti test DB terbatas bukan verifikasi FR.

## Phase 03 security implementation addendum (2026-12-28)

The controlling local Requirements Master XLSX dated 2026-11-26 was read for FR-001–013 and FR-064. The owner's final authorization decision resolved FR-011 role lifecycle separately from FR-012 assignment; the follow-up limited custom grants to assigned-work operational reads. The [operation matrix](../security/AUTHORIZATION_MATRIX.md) is the detailed authorization trace. The rows below link implementation to tests without changing the master's FR/TC statuses.

| Requirements | Implementation evidence | Test evidence | Status boundary |
|---|---|---|---|
| FR-001–002, FR-005–006 | Auth API login/logout/current user/password change; opaque session migration | `TestPhase03Security`, `TestHTTPSCookieFlags` | Implemented and integration-tested in synthetic environment; no master VERIFIED/ACCEPTED claim |
| FR-003–004, FR-010 | Reset/invitation token tables and handlers, local mail | Reset/invite replay/expiry and session revocation tests | Synthetic transport only; real recipient ownership unverified |
| FR-008–009, FR-013 | Membership middleware and organization member status API | Two-tenant, role-denial, membership suspension tests | Organization membership foundation tested; future business routes separate |
| FR-011 | Tenant-owned custom role lifecycle/grants; protected system roles; audit | Create/update/archive, nondelegable/system/foreign-role negatives | Role-management endpoint tested, no lecturer acceptance claim |
| FR-012 | Tenant assignment create/revoke/list and last-admin guard | Cross-tenant, archived, self-change, concurrent last-admin tests | Role assignment foundation tested |
| FR-064 | Tenant-scoped repository assigned-finding convention | Assigned/unassigned/cross-tenant query tests | Convention tested; future business APIs unimplemented |
