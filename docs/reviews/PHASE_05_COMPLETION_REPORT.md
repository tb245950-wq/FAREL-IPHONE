# Phase 05 backend completion review

**Date:** 2026-12-29. **Workspace:** main project directory, branch `main`. Phase 03–04 reviewed local checkpoint: `998c065`; Phase 05 work remains uncommitted. No remote push/merge, AI/ML team file edit, model training, active scan, public service exposure or Phase 06 implementation occurred.

## Separate verdicts

| Area | Verdict | Evidence and limit |
|---|---|---|
| Phase 05A owner design | COMPLETE | DEC-P05-01–12 supplied in conversation on 2026-12-29 and reconciled with unchanged November 26 Requirements Master; [decision register](PHASE_05_DECISION_REGISTER.md) |
| Contextual risk backend | COMPLETE for approved v1 methodology | Tenant-scoped asset/evidence/severity records, deterministic integer scoring/abstention, immutable history and regression evidence in [test report](../testing/PHASE_05_TEST_REPORT.md) |
| Backend integration boundary | READY for future feature mapping | Versioned Go ML client, service identity parameter, bounded timeout/retry, strict response validation and internal prediction persistence; no live runtime call enabled |
| Mock contract integration | VERIFIED as mock-only | Test-only `MOCK-P05-TEST` responses and negative cases; MOCK records hidden/rejected by operational decision routes |
| Analyst decision workflow | COMPLETE for manual and synthetic code paths | Manual P1–P4 justified decisions work without ML. Accept/override tested using a synthetic database fixture; no real recommendation exists. |
| Phase 05H real model integration | **WAITING_FOR_ML_TEAM** | Final features, model artifact/registry, actual FastAPI priority endpoint, service identity review and end-to-end tests unavailable |
| Model performance/evaluation | **NOT TESTED** | No trained priority model, confidence support or evaluation evidence |

`PHASE_05_BACKEND = COMPLETE` for approved contextual risk, backend boundary and manual workflow. `PHASE_05_REAL_ML = WAITING_FOR_ML_TEAM`. Overall ML requirement scope is not VERIFIED from mock results. FR/TC statuses in the controlling workbook remain unchanged.

## Implemented scope

- Goose v9 (preserving 1–8) adds nullable criticality, validated exposure with UNKNOWN legacy default, immutable asset history, append-only CVSS/exploitability/threat evidence and Analyst severity, reproducible risk outputs/factors, explicit decision and prediction provenance, and non-delegable Analyst permissions. Isolated PostgreSQL 17 catalogue: 38 domain tables.
- The Go API provides `/assets/{assetID}/context` and `/context/history`, finding `/context-evidence`, `/analyst-severity`, `/risk-assessments` and `/current`/factor history, `/predictions` and disabled `/predictions/request`, plus `/priority-decisions` manual/accept/override/history under the selected organization. [OpenAPI](../api/openapi.yaml) records methods and request contracts.
- Risk `CONTEXTUAL_RISK_WEIGHTED_V1` uses owner weights and half-up integer arithmetic; all five supported factors are required. Expired/unknown values create an immutable INSUFFICIENT_DATA attempt with NULL score/class and reasons. Historical rows are untouched by later changes. Analyst severity is separate from original scanner severity and from the weighted formula.
- The portal adds a minimal protected risk workbench for asset context, current factors, model/version/confidence display when present, manual decisions, and recommendation/decision history. Accept/override controls remain unavailable without a real recommendation. Full UI remains Phase 07.
- The Go ML transport client and test-only mock are separate from runtime business logic. No final model-specific feature set was invented. The current Python severity prototype remains untouched and is not a priority inference service.

## Security and residual risk

The Phase 03 membership and permission middleware applies to all new routes. New mutations are non-delegable and Security Analyst only; read operations retain tenant and assigned-resource filters. The runtime database login has no superuser/CREATE privileges or table ownership; immutable historical tables cannot be updated by runtime. Real ML requests return 503 without blocking risk assessment or justified manual decisions.

Analyst-supplied evidence references are not independently authenticated by this application; production process must review source credibility and relevance. CVSS base vectors use a pinned third-party implementation and tested reference cases, not an exhaustive independent conformance corpus. Owner-selected exploitability/threat factors may correlate, so the score must not be called an exploitation probability or translated automatically into P1–P4. Existing active-scan sandbox FR-065/066 blockers remain.

## Phase 06 entry conditions

Phase 06 requires its own remediation/verification lifecycle design and approval; Phase 05 decisions do not authorize task execution, verification, finding closure or reopening. Phase 05H can proceed independently when the ML team supplies approved feature schema, trusted/evaluated model, real service contract and confidence semantics. No model-quality claim or functional FR acceptance is made here.
