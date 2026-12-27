# Workflow diagrams

**Tujuan:** ilustrasi tahapan dan alternatif; **Scope:** actor sampai closure; **Status:** PROPOSED. **Sumber:** CORE_WORKFLOW, STATE_MACHINE; **Requirement:** TRACEABILITY_PENDING. **Asumsi:** workflow selalu memerlukan otorisasi dan audit; **open decisions:** ADR-P03–P13. **Acceptance:** review diagram dengan analyst dan security engineer; syntax belum divalidasi tooling Mermaid.

## Actor interaction
```mermaid
flowchart LR
 AD[Administrator] --> IAM[Membership and RBAC]
 SA[Security Analyst] --> AS[Assessment and analysis]
 SA --> DEC[Priority decision and verification]
 DEV[Developer] --> REM[Remediation and evidence]
 SYS[System] --> NORM[Normalize and audit]
 TOOL[Assessment tool] --> NORM
 ML[ML service] --> DEC
```
## Assessment
```mermaid
flowchart TD
 A[Target and authorization] --> B{Scope valid}
 B -->|yes| C[Create assessment and run]
 B -->|no| X[Reject]
 C --> D[Import or controlled execution]
 D -->|success| E[Validate result]
 D -->|failure or timeout| F[Record failure and retry safely]
```
## Normalization
```mermaid
flowchart TD
 A[Validate raw report] --> B[Normalize using versioned mapping]
 B --> C{Identity reliable}
 C -->|yes| D[Find exact fingerprint]
 C -->|no| R[Separate candidate and review]
 D -->|matched| E[Append occurrence]
 D -->|new| F[Create finding and occurrence]
```
## Risk assessment
```mermaid
flowchart TD
 A[Finding] --> B[Collect versioned factors and source]
 B --> C{Context complete}
 C -->|yes| D[Store risk snapshot]
 C -->|no| E[Store unknown and request review]
 D --> F[Analyst and optional ML]
 E --> F
```
## ML prediction
```mermaid
flowchart TD
 A[Validate feature snapshot] --> B[API requests versioned model]
 B --> C{Valid response}
 C -->|yes| D[Persist immutable prediction]
 C -->|no or timeout| E[Record failure and allow manual decision]
```
## Human validation
```mermaid
flowchart TD
 A[Review context and optional prediction] --> B{Decision}
 B -->|accept| C[Record accepted priority]
 B -->|override or manual| D[Record priority and reason]
 C --> E[Audit and prioritize]
 D --> E
```
## Remediation
```mermaid
flowchart TD
 A[Assign to authorized developer] --> B[Work and progress updates]
 B --> C[Submit private evidence]
 C --> D[Ready for verification]
 B -->|deadline exceeded| E[Flag overdue]
```
## Reassessment
```mermaid
flowchart TD
 A[Check authorization and scope] --> B[Reassessment run]
 B --> C{Result and coverage valid}
 C -->|yes| D[Provide evidence to analyst]
 C -->|no| E[Inconclusive; do not close]
```
## Verification and closure
```mermaid
flowchart TD
 A[Analyst reviews reassessment] --> B{Verification outcome}
 B -->|passed with sufficient evidence| C[Verified]
 C --> D[Close]
 B -->|failed| E[Reopen]
 B -->|inconclusive| F[Remain pending]
 D -->|confirmed recurrence| E
```

**Business/security:** check role and tenant on every transition; no automatic closure. Data and artifacts follow classification and retention policy; failure paths preserve history.
