# Phase 02 database ERD

**Phase 06 delta (Goose v10–11):** task status remains one column; events/submissions are immutable. Each coverage and observation binds one submission and one reassessment run; verification binds that observation. Evidence metadata binds its tenant task, while file bytes stay private in the dedicated volume.

~~~mermaid
erDiagram
  findings ||--o{ remediation_tasks : requires
  remediation_tasks ||--o{ remediation_task_events : history
  remediation_tasks ||--o{ remediation_submissions : submitted_as
  remediation_tasks ||--o{ remediation_updates : notes
  remediation_tasks ||--o{ remediation_evidence : attachments
  remediation_submissions ||--o{ remediation_task_assessment_runs : covered_by
  assessment_runs ||--o{ remediation_task_assessment_runs : covers
  remediation_task_assessment_runs ||--o| reassessment_observations : observed
  reassessment_observations ||--o{ verifications : supports
~~~

**Phase 05 delta (Goose v9):** asset context history belongs to the asset and actor; CVSS/exploitability/threat evidence and analyst severity belong to the finding and actor. Risk factor snapshots can reference immutable finding evidence. Prediction and final decision remain separate.

~~~mermaid
erDiagram
  assets ||--o{ asset_context_history : changes
  organization_members ||--o{ asset_context_history : records
  findings ||--o{ finding_context_evidence : supports
  findings ||--o{ finding_analyst_severity : assessed
  finding_context_evidence o|--o{ risk_factor_values : referenced_by
  risk_assessments ||--o{ risk_factor_values : snapshots
  risk_assessments ||--o{ ml_predictions : informs
  ml_predictions o|--o{ priority_decisions : reviewed_by
  findings ||--o{ priority_decisions : receives
~~~

**Phase 04 delta (Goose v8):** `target_scopes` records creator, approver/revoker, owner/representative evidence, activity and state; `finding_occurrences` stores original source metadata; `finding_annotations` is append-only and belongs to one tenant finding and one member actor. The old diagram below is a Phase 02 snapshot.

~~~mermaid
erDiagram
  organization_members ||--o{ target_scopes : creates_or_reviews
  targets ||--o{ target_scopes : bounds
  target_scopes ||--o{ assessments : authorizes
  findings ||--o{ finding_occurrences : observed
  assessment_results ||--o{ finding_occurrences : supplies
  findings ||--o{ finding_annotations : annotated
  organization_members ||--o{ finding_annotations : writes
~~~

**Phase 03 implementation update:** Goose v6–7 add tenant ownership to custom roles, guards for role grants/assignment, and three auth tables. The original diagram below remains the Phase 02 relationship view; the delta diagram records the migrated Phase 03 additions. The PostgreSQL 17 catalog reports 34 domain tables after v7.

~~~mermaid
erDiagram
  organizations o|--o{ roles : owns_custom
  roles ||--o{ role_permissions : grants
  permissions ||--o{ role_permissions : catalog
  organization_members ||--o{ member_roles : receives
  roles ||--o{ member_roles : assigned
  users ||--o{ password_resets : requests
  organizations ||--o{ invitations : invites
  roles ||--o{ invitations : proposes
  users o|--o{ auth_audit_events : actor
  organizations o|--o{ auth_audit_events : context
~~~

System-defined roles have no organization_id; custom roles require one. A database trigger rejects assigning a foreign or archived custom role. The API additionally checks active membership, permission and last-Administrator safeguards.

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
