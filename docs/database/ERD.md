# Phase 02 database ERD

**Implemented Phase 02 relationship model: 31 domain tables.** Derived from Goose versions 2–5 and checked against the migrated PostgreSQL 17.12 schema. The full key and column inventory is in [DATA_DICTIONARY](DATA_DICTIONARY.md). Lines show FK direction and optionality; they do not prove workflow coverage or authorization.

```mermaid
erDiagram
  organizations ||--o{ organization_members : contains
  users ||--o{ organization_members : joins
  users ||--o{ sessions : opens
  organization_members ||--o{ member_roles : receives
  roles ||--o{ member_roles : grants
  roles ||--o{ role_permissions : includes
  permissions ||--o{ role_permissions : defines
  organizations ||--o{ targets : owns
  organizations ||--o{ assets : owns
  assets ||--o{ targets : contains
  targets ||--o{ target_scopes : authorizes
  targets ||--o{ assessments : defines
  target_scopes ||--o{ assessments : bounds
  assessments ||--o{ assessment_runs : executes
  assessment_runs ||--o{ assessment_results : produces
  targets ||--o{ findings : contains
  organizations ||--o{ vulnerability_definitions : owns
  vulnerability_definitions ||--o{ findings : identifies
  findings ||--o{ finding_occurrences : observed
  assessment_results ||--o{ finding_occurrences : supplies
  findings ||--o{ vulnerability_references : cites
  findings ||--o{ risk_assessments : assessed
  organization_members ||--o{ risk_assessments : assesses
  risk_assessments ||--o{ risk_factor_values : contains
  risk_assessments ||--o{ ml_predictions : input
  ml_models ||--o{ ml_predictions : identifies
  findings ||--o{ priority_decisions : decided
  ml_predictions o|--o{ priority_decisions : informs
  organization_members ||--o{ priority_decisions : decides
  findings ||--o{ remediation_tasks : requires
  organization_members ||--o{ remediation_tasks : assigned
  remediation_tasks ||--o{ remediation_task_assessment_runs : linked
  assessment_runs ||--o{ remediation_task_assessment_runs : covers
  findings ||--o{ remediation_task_assessment_runs : constrained
  remediation_tasks ||--o{ remediation_updates : updated
  organization_members ||--o{ remediation_updates : authors
  remediation_updates ||--o{ remediation_evidence : attaches
  remediation_task_assessment_runs ||--o{ verifications : supports
  assessment_results ||--o{ verifications : evidence_source
  findings ||--o{ verifications : verified
  organization_members ||--o{ verifications : verifies
  findings ||--o{ finding_status_history : transitions
  organization_members ||--o{ finding_status_history : acts
  organizations ||--o{ audit_logs : records
  organization_members o|--o{ audit_logs : actor
  organizations ||--o{ outbox_events : dispatches
```

Composite FK keys, particularly the five-column verification-to-coverage link and four-column verification-to-result link, are listed in [CONSTRAINT_MATRIX](CONSTRAINT_MATRIX.md). `audit_logs.object_id` and `outbox_events.aggregate_id` are polymorphic and have no target FK. No dedicated reassessment-run table exists; `assessment_runs.run_kind` and the junction express that relationship. A run linked to a task must still be proven relevant by the approved workflow before verification can pass.
