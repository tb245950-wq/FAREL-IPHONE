# Logical ERD

**Tujuan:** menunjukkan relasi domain; **Scope:** finding, identity, assessment, risk, remediation. **Status:** PROPOSED. **Sumber:** PROPOSED_SCHEMA.sql dan DATABASE_SCHEMA. **Requirement:** TRACEABILITY_PENDING. **Asumsi:** semua child tenant mengikuti tenant parent melalui composite FK; **open decisions:** ADR-P03–P08. **Acceptance:** seluruh relasi diperiksa terhadap skema yang telah diperbaiki dan diuji.

```mermaid
erDiagram
 ORGANIZATIONS ||--o{ ORGANIZATION_MEMBERS : contains
 USERS ||--o{ ORGANIZATION_MEMBERS : joins
 ORGANIZATION_MEMBERS ||--o{ MEMBER_ROLES : holds
 ROLES ||--o{ MEMBER_ROLES : grants
 ROLES ||--o{ ROLE_PERMISSIONS : defines
 PERMISSIONS ||--o{ ROLE_PERMISSIONS : includes
 ORGANIZATIONS ||--o{ TARGETS : owns
 TARGETS ||--o{ TARGET_SCOPES : authorizes
 TARGETS ||--o{ ASSESSMENTS : assessed
 TARGET_SCOPES ||--o{ ASSESSMENTS : scopes
 ASSESSMENTS ||--o{ ASSESSMENT_RUNS : has
 ASSESSMENT_RUNS ||--o{ ASSESSMENT_RESULTS : generates
 TARGETS ||--o{ FINDINGS : contains
 FINDINGS ||--o{ FINDING_OCCURRENCES : observed
 ASSESSMENT_RESULTS ||--o{ FINDING_OCCURRENCES : supplies
 FINDINGS ||--o{ VULNERABILITY_REFERENCES : cites
 FINDINGS ||--o{ RISK_ASSESSMENTS : evaluated
 RISK_ASSESSMENTS ||--o{ RISK_FACTOR_VALUES : contains
 RISK_ASSESSMENTS ||--o{ ML_PREDICTIONS : features
 ML_MODELS ||--o{ ML_PREDICTIONS : uses
 FINDINGS ||--o{ PRIORITY_DECISIONS : decided
 ML_PREDICTIONS o|--o{ PRIORITY_DECISIONS : informs
 FINDINGS ||--o{ REMEDIATION_TASKS : requires
 REMEDIATION_TASKS ||--o{ REMEDIATION_TASK_ASSESSMENT_RUNS : links
 ASSESSMENT_RUNS ||--o{ REMEDIATION_TASK_ASSESSMENT_RUNS : covers
 REMEDIATION_TASK_ASSESSMENT_RUNS ||--o{ VERIFICATIONS : supports
 REMEDIATION_TASKS ||--o{ REMEDIATION_UPDATES : has
 REMEDIATION_UPDATES ||--o{ REMEDIATION_EVIDENCE : contains
 FINDINGS ||--o{ VERIFICATIONS : verified
 FINDINGS ||--o{ FINDING_STATUS_HISTORY : changes
```

**Business/security:** keputusan dan prediksi terpisah; relasi yang tidak dibatasi oleh FK tercantum pada DATABASE_SCHEMA. Semua parent di atas wajib kecuali prediction pada decision. Assessment run bisa tidak memiliki report ketika failed. Lihat PHYSICAL_ERD untuk semua FK termasuk governance dan sesi.

Phase 3: junction `REMEDIATION_TASK_ASSESSMENT_RUNS` menghubungkan banyak remediation task dengan banyak assessment run; setiap verification wajib merujuk kombinasi junction tersebut, dan satu task/run punya satu finding dan target konsisten. ERD fisik terbarui adalah sumber relasi lengkap; diagram logical mencakup junction, dan masih perlu validasi renderer.
