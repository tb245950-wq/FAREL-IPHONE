# Data flow diagrams

**Tujuan:** menentukan boundary dan aliran data logis/fisik. **Scope:** workflow core. **Status:** PROPOSED. **Sumber:** overview, CORE_WORKFLOW, decision register. **Requirement:** TRACEABILITY_PENDING. **Asumsi:** API mengorkestrasi seluruh komunikasi bisnis; SQL source of truth. **Open decisions:** ADR-P08–P10. **Acceptance:** setiap input/output level-2 memiliki aliran parent yang sesuai, tenant dan authorization diuji sebelum implementasi.

## Context

```mermaid
flowchart LR
 A[External: Administrator] -->|membership, roles| S((VulnSight))
 B[External: Security Analyst] -->|target, assessment, decision, verification| S
 C[External: Developer] -->|updates, evidence| S
 T[External: authorized assessment tools] -->|assessment report| S
 S -->|approved scope and run request| T
 S -->|account and audit views| A
 S -->|findings, risk, recommendations, reports| B
 S -->|assignments and status| C
```

## Level 1

```mermaid
flowchart LR
 U[External users] -->|credentials, requests| P1((1 Identity and access))
 U -->|target and assessment| P2((2 Target and assessment))
 T[External tools] -->|report| P3((3 Ingestion and findings))
 P2 -->|scope and run| T
 P2 -->|run context| P3
 P3 -->|finding| P4((4 Risk and ML))
 P4 -->|risk and recommendation| P5((5 Human validation))
 U -->|decision| P5
 P5 -->|approved priority| P6((6 Remediation and verification))
 U -->|updates, evidence, verification| P6
 P6 -->|reassessment request| P2
 P3 --> D[(PostgreSQL)]
 P1 --> D
 P2 --> D
 P4 --> D
 P5 --> D
 P6 --> D
 D -->|authorized data| P7((7 Reporting and audit))
 P7 -->|reports| U
```

## Level 2: assessment, ingestion, normalize, dedupe

```mermaid
flowchart LR
 U[Analyst] -->|target and scope| A((2.1 Authorize scope))
 A -->|approved run| B((2.2 Import or controlled execution))
 T[Tool] -->|raw report| B
 B -->|artifact and metadata| D[(Private artifacts)]
 B -->|report reference| C((3.1 Validate and parse))
 C -->|normalized candidates| E((3.2 Fingerprint and compare))
 E -->|finding and occurrences| P[(PostgreSQL)]
 E -->|ambiguous matches| U
```

## Level 2: risk, ML, analyst decision

```mermaid
flowchart LR
 P[(PostgreSQL)] -->|finding and context| R((4.1 Validate risk factors))
 R -->|risk snapshot| P
 R -->|versioned features| M((4.2 Request ML))
 M -->|features| S[ML service]
 S -->|recommendation or failure| M
 M -->|immutable prediction| P
 P -->|risk and recommendation| H((5.1 Analyst validation))
 U[Analyst] -->|accept, override or manual| H
 H -->|decision and audit| P
```

## Level 2: remediation and verification

```mermaid
flowchart LR
 U[Analyst and developer] -->|assignment and updates| A((6.1 Remediate))
 A -->|private evidence| E[(Private artifacts)]
 A -->|task and evidence metadata| P[(PostgreSQL)]
 A -->|reassessment request| R((6.2 Reassess))
 R -->|approved assessment request| X[Assessment management]
 X -->|results and coverage| V((6.3 Verify and close))
 U -->|verification decision| V
 V -->|verification and status history| P
 V -->|failed or recurring| A
```

Level-2 boundary `Assessment management` corresponds to P2; physical paths are browser → API → PostgreSQL and API → ML; API → outbox → Redis → worker for approved execution only. API/worker access private evidence through an authorized storage interface. No frontend→database/Redis/ML path. Redis is temporary, never authoritative. **Business/security:** no direct cross-tenant flow; manual path survives ML failure. **Acceptance:** review balancing and physical controls against actual implementation before approval.
