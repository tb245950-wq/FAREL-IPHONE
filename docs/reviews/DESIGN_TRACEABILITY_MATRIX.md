# Design traceability matrix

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
