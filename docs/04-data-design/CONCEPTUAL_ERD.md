# Conceptual ERD

**Tujuan:** pandangan finding-centric; **Scope:** konsep inti; **Status:** PROPOSED; **Sumber:** overview dan logical ERD; **Requirement:** TRACEABILITY_PENDING. **Asumsi:** finding terkait satu target; **open decisions:** ADR-P03–P05. **Acceptance:** owner menyetujui cardinality serta lifecycle.

```mermaid
erDiagram
 ORGANIZATION ||--o{ TARGET : owns
 ORGANIZATION ||--o{ MEMBER : contains
 TARGET ||--o{ ASSESSMENT : undergoes
 TARGET ||--o{ FINDING : has
 ASSESSMENT ||--o{ OBSERVATION : produces
 FINDING ||--o{ OBSERVATION : observed_as
 FINDING ||--o{ RISK_ASSESSMENT : assessed_by
 RISK_ASSESSMENT ||--o{ ML_PREDICTION : supports
 FINDING ||--o{ PRIORITY_DECISION : receives
 ML_PREDICTION o|--o{ PRIORITY_DECISION : informs
 FINDING ||--o{ REMEDIATION_TASK : requires
 FINDING ||--o{ VERIFICATION : verified_by
```

**Business/security:** analyst menentukan keputusan; semua data domain dibatasi tenant; model sebagai pendukung. Konsep observation dipetakan ke finding_occurrences di skema.
