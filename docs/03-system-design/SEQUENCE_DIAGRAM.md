# Sequence diagrams

**Tujuan:** menampilkan interaksi fisik; **Scope:** 13 skenario core; **Status:** PROPOSED. **Sumber:** overview, CORE_WORKFLOW, DATA_FLOW_DIAGRAM. **Requirement:** TRACEABILITY_PENDING. **Asumsi:** UI hanya memanggil API, transaksi SQL atomik; asynchronous assessment melalui outbox/worker. **Open decisions:** ADR-P05, P08–P12. **Acceptance:** contract, timeout, access control dan concurrency tests sebelum implementasi.

## 1 Authentication
```mermaid
sequenceDiagram
 actor U as User
 participant A as API
 participant D as PostgreSQL
 U->>A: Credentials
 A->>D: Retrieve credential hash
 A->>A: Verify and rate limit
 A->>D: Persist session hash
 A-->>U: Secure session cookie or generic failure
```
## 2 Assessment creation
```mermaid
sequenceDiagram
 actor S as Analyst
 participant A as API
 participant D as PostgreSQL
 S->>A: Target, scope, request
 A->>D: Verify membership, scope, validity
 A->>D: Assessment, run and outbox transaction
 A-->>S: Accepted or scope denied
```
## 3 Ingestion and 4 normalization
```mermaid
sequenceDiagram
 participant T as Tool or importer
 participant A as API
 participant O as Private artifacts
 participant D as PostgreSQL
 T->>A: Report and run context
 A->>A: Validate size, provenance and schema
 A->>O: Store immutable raw report
 A->>D: Persist digest and idempotency key
 A->>A: Parse, normalize and compare fingerprint
 A->>D: Finding and occurrence transaction
 A-->>T: Accepted, duplicate or quarantined
```
## 5 Risk assessment, 6 ML inference
```mermaid
sequenceDiagram
 actor S as Analyst
 participant A as API
 participant D as PostgreSQL
 participant M as ML service
 S->>A: Risk factors and inference request
 A->>D: Store validated risk snapshot
 A->>M: Request ID and versioned features
 alt Valid prediction
 M-->>A: Model metadata and recommendation
 A->>D: Persist immutable prediction
 A-->>S: Recommendation for review
 else Unavailable or invalid
 M-->>A: Error or timeout
 A-->>S: Manual priority available
 end
```
## 7 Analyst acceptance, 8 override
```mermaid
sequenceDiagram
 actor S as Analyst
 participant A as API
 participant D as PostgreSQL
 S->>A: Accept, override with reason, or manual decision
 A->>D: Check role, finding version and prediction association
 A->>D: Append decision, status history, audit atomically
 A-->>S: Decision recorded or conflict
```
## 9 Assignment, 10 evidence submission
```mermaid
sequenceDiagram
 actor S as Analyst
 actor U as Developer
 participant A as API
 participant O as Private artifacts
 participant D as PostgreSQL
 S->>A: Assign task and deadline
 A->>D: Validate membership; task and audit
 U->>A: Submit update and evidence
 A->>O: Store authorized evidence
 A->>D: Append update, evidence metadata and audit
 A-->>U: Recorded or error
```
## 11 Reassessment, 12 verification/closure, 13 reopening
```mermaid
sequenceDiagram
 actor S as Analyst
 participant A as API
 participant D as PostgreSQL
 participant W as Isolated worker
 S->>A: Reassessment request
 A->>D: Scope validation and transactional outbox
 W->>D: Consume approved work reference
 W-->>A: Results and coverage
 A->>D: Store run and observations
 S->>A: Verification with rationale
 A->>D: Append verification and state transition
 alt Passed and criteria satisfied
 S->>A: Close finding
 A->>D: Status history and audit
 else Failure or confirmed recurrence
 S->>A: Reopen with evidence
 A->>D: Status history and audit
 end
```

**Business/security:** worker never independently authorizes a target; actual queue dispatch via Redis is summarized here. Endpoint matching and result coverage must be validated; request ID, tenant and role checked at API. No sequence claims implementation.
