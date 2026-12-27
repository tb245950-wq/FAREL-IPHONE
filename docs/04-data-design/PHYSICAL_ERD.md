# Physical ERD

**Tujuan:** struktur fisik; **Status:** PROPOSED; **Sumber:** PROPOSED_SCHEMA.sql; **Requirement:** TRACEABILITY_PENDING. **Asumsi:** relationship berdasarkan FK, bukan semua aturan bisnis; **Open decisions:** ADR-P01–P14. **Acceptance:** diagram, optionalitas dan constraint diuji pada PostgreSQL dan disetujui.

```mermaid
erDiagram
    ORGANIZATIONS {
        uuid id PK
        text name
        timestamptz created_at
    }
    USERS {
        uuid id PK
        text email
        text password_hash
        boolean active
        timestamptz created_at
    }
    ORGANIZATION_MEMBERS {
        uuid organization_id PK,FK
        uuid user_id PK,FK
        boolean active
    }
    ROLES {
        uuid id PK
        text name
    }
    PERMISSIONS {
        uuid id PK
        text name
    }
    ROLE_PERMISSIONS {
        uuid role_id PK,FK
        uuid permission_id PK,FK
    }
    MEMBER_ROLES {
        uuid organization_id PK,FK
        uuid user_id PK,FK
        uuid role_id PK,FK
    }
    SESSIONS {
        uuid id PK
        uuid user_id FK
        text token_hash
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }
    TARGETS {
        uuid id PK
        uuid organization_id FK
        text name
        text base_url
        text status
        integer version
        timestamptz created_at
    }
    TARGET_SCOPES {
        uuid id PK
        uuid organization_id FK
        uuid target_id FK
        text scope_spec
        text authorization_ref
        timestamptz valid_from
        timestamptz valid_until
    }
    ASSESSMENTS {
        uuid id PK
        uuid organization_id FK
        uuid target_id FK
        uuid scope_id FK
        text status
        timestamptz created_at
    }
    ASSESSMENT_RUNS {
        uuid id PK
        uuid organization_id FK
        uuid assessment_id FK
        uuid target_id FK
        text status
        text source_tool
        text source_version
        timestamptz started_at
        timestamptz finished_at
    }
    ASSESSMENT_RESULTS {
        uuid id PK
        uuid organization_id FK
        uuid run_id FK
        uuid target_id FK
        text artifact_ref
        text content_digest
        text parser_version
        timestamptz received_at
    }
    FINDINGS {
        uuid id PK
        uuid organization_id FK
        uuid target_id FK
        text title
        text affected_endpoint
        text fingerprint_version
        text fingerprint
        text status
        text severity
        timestamptz first_seen_at
        timestamptz last_seen_at
        integer version
    }
    FINDING_OCCURRENCES {
        uuid id PK
        uuid organization_id FK
        uuid finding_id FK
        uuid target_id FK
        uuid result_id FK
        text source_record_key
        timestamptz observed_at
        text evidence_ref
    }
    VULNERABILITY_REFERENCES {
        uuid id PK
        uuid organization_id FK
        uuid finding_id FK
        text reference_type
        text reference_value
    }
    RISK_ASSESSMENTS {
        uuid id PK
        uuid organization_id FK
        uuid finding_id FK
        uuid assessed_by FK
        text cvss_version
        text cvss_vector
        numeric cvss_score
        text methodology_version
        timestamptz assessed_at
    }
    RISK_FACTOR_VALUES {
        uuid id PK
        uuid organization_id FK
        uuid risk_assessment_id FK
        text factor_key
        text value_text
        text source
        timestamptz observed_at
    }
    ML_MODELS {
        uuid id PK
        text model_name
        text model_version
        text feature_schema_version
        text artifact_digest
    }
    ML_PREDICTIONS {
        uuid id PK
        uuid organization_id FK
        uuid risk_assessment_id FK
        uuid finding_id FK
        uuid model_id FK
        uuid request_id
        jsonb feature_snapshot
        text predicted_priority
        numeric confidence
        jsonb class_probabilities
        timestamptz predicted_at
    }
    PRIORITY_DECISIONS {
        uuid id PK
        uuid organization_id FK
        uuid finding_id FK
        uuid prediction_id FK
        uuid decided_by FK
        text priority
        text reason
        timestamptz decided_at
    }
    REMEDIATION_TASKS {
        uuid id PK
        uuid organization_id FK
        uuid finding_id FK
        uuid assignee_id FK
        text status
        timestamptz due_at
        integer version
        timestamptz created_at
    }
    REMEDIATION_TASK_ASSESSMENT_RUNS {
        uuid organization_id PK,FK
        uuid task_id PK,FK
        uuid run_id PK,FK
        uuid finding_id FK
        uuid target_id FK
        text coverage_note
        timestamptz linked_at
    }
    REMEDIATION_UPDATES {
        uuid id PK
        uuid organization_id FK
        uuid task_id FK
        uuid author_id FK
        text note
        timestamptz created_at
    }
    REMEDIATION_EVIDENCE {
        uuid id PK
        uuid organization_id FK
        uuid update_id FK
        text artifact_ref
        text content_digest
        timestamptz created_at
    }
    VERIFICATIONS {
        uuid id PK
        uuid organization_id FK
        uuid finding_id FK
        uuid target_id FK
        uuid task_id FK
        uuid run_id FK
        uuid verified_by FK
        text outcome
        text rationale
        timestamptz verified_at
    }
    FINDING_STATUS_HISTORY {
        uuid id PK
        uuid organization_id FK
        uuid finding_id FK
        uuid actor_id FK
        text from_status
        text to_status
        text reason
        timestamptz created_at
    }
    AUDIT_LOGS {
        uuid id PK
        uuid organization_id FK
        uuid actor_id FK
        text action
        text object_type
        uuid object_id
        uuid request_id
        text outcome
        timestamptz occurred_at
    }
    OUTBOX_EVENTS {
        uuid id PK
        uuid organization_id FK
        text event_type
        uuid aggregate_id
        jsonb payload
        timestamptz created_at
        timestamptz delivered_at
    }
    ORGANIZATIONS ||--o{ ORGANIZATION_MEMBERS : organization_id
    USERS ||--o{ ORGANIZATION_MEMBERS : user_id
    ROLES ||--o{ ROLE_PERMISSIONS : role_id
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : permission_id
    ORGANIZATION_MEMBERS ||--o{ MEMBER_ROLES : organization_id_user_id
    ROLES ||--o{ MEMBER_ROLES : role_id
    USERS ||--o{ SESSIONS : user_id
    ORGANIZATIONS ||--o{ TARGETS : organization_id
    TARGETS ||--o{ TARGET_SCOPES : organization_id_target_id
    TARGETS ||--o{ ASSESSMENTS : organization_id_target_id
    TARGET_SCOPES ||--o{ ASSESSMENTS : organization_id_scope_id_target_id
    ASSESSMENTS ||--o{ ASSESSMENT_RUNS : organization_id_assessment_id_target_id
    ASSESSMENT_RUNS ||--o{ ASSESSMENT_RESULTS : organization_id_run_id_target_id
    TARGETS ||--o{ FINDINGS : organization_id_target_id
    FINDINGS ||--o{ FINDING_OCCURRENCES : organization_id_finding_id_target_id
    ASSESSMENT_RESULTS ||--o{ FINDING_OCCURRENCES : organization_id_result_id_target_id
    FINDINGS ||--o{ VULNERABILITY_REFERENCES : organization_id_finding_id
    FINDINGS ||--o{ RISK_ASSESSMENTS : organization_id_finding_id
    ORGANIZATION_MEMBERS ||--o{ RISK_ASSESSMENTS : organization_id_assessed_by
    RISK_ASSESSMENTS ||--o{ RISK_FACTOR_VALUES : organization_id_risk_assessment_id
    RISK_ASSESSMENTS ||--o{ ML_PREDICTIONS : organization_id_risk_assessment_id_finding_id
    ML_MODELS ||--o{ ML_PREDICTIONS : model_id
    FINDINGS ||--o{ PRIORITY_DECISIONS : organization_id_finding_id
    ML_PREDICTIONS o|--o{ PRIORITY_DECISIONS : organization_id_prediction_id_finding_id
    ORGANIZATION_MEMBERS ||--o{ PRIORITY_DECISIONS : organization_id_decided_by
    FINDINGS ||--o{ REMEDIATION_TASKS : organization_id_finding_id
    ORGANIZATION_MEMBERS ||--o{ REMEDIATION_TASKS : organization_id_assignee_id
    REMEDIATION_TASKS ||--o{ REMEDIATION_TASK_ASSESSMENT_RUNS : organization_id_task_id_finding_id
    FINDINGS ||--o{ REMEDIATION_TASK_ASSESSMENT_RUNS : organization_id_finding_id_target_id
    ASSESSMENT_RUNS ||--o{ REMEDIATION_TASK_ASSESSMENT_RUNS : organization_id_run_id_target_id
    REMEDIATION_TASKS ||--o{ REMEDIATION_UPDATES : organization_id_task_id
    ORGANIZATION_MEMBERS ||--o{ REMEDIATION_UPDATES : organization_id_author_id
    REMEDIATION_UPDATES ||--o{ REMEDIATION_EVIDENCE : organization_id_update_id
    FINDINGS ||--o{ VERIFICATIONS : organization_id_finding_id_target_id
    ASSESSMENT_RUNS ||--o{ VERIFICATIONS : organization_id_run_id_target_id
    REMEDIATION_TASKS ||--o{ VERIFICATIONS : organization_id_task_id_finding_id
    REMEDIATION_TASK_ASSESSMENT_RUNS ||--o{ VERIFICATIONS : organization_id_task_id_run_id_finding_id_target_id
    ORGANIZATION_MEMBERS ||--o{ VERIFICATIONS : organization_id_verified_by
    FINDINGS ||--o{ FINDING_STATUS_HISTORY : organization_id_finding_id
    ORGANIZATION_MEMBERS ||--o{ FINDING_STATUS_HISTORY : organization_id_actor_id
    ORGANIZATION_MEMBERS o|--o{ AUDIT_LOGS : organization_id_actor_id
    ORGANIZATIONS ||--o{ AUDIT_LOGS : organization_id
    ORGANIZATIONS ||--o{ OUTBOX_EVENTS : organization_id
```

**Business/security:** composite FK lengkap dan delete behavior mengacu SQL, semantic checks lain pada SEMANTIC_INTEGRITY_MATRIX. Diagram dibuat dari SQL tetapi tidak otomatis membuktikan integritas.
