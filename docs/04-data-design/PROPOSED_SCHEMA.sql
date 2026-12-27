-- PROPOSED: REVIEW ONLY. Bukan migrasi; jangan jalankan sebelum approval dan review keamanan.
-- UUID disediakan aplikasi. Tenant FK menggunakan (organization_id, id).
CREATE TABLE organizations (
 id uuid PRIMARY KEY,
 name text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE users (
 id uuid PRIMARY KEY,
 email text NOT NULL UNIQUE,
 password_hash text NOT NULL,
 active boolean NOT NULL DEFAULT true,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE organization_members (
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 active boolean NOT NULL DEFAULT true,
 PRIMARY KEY (organization_id, user_id)
);
CREATE TABLE roles (
 id uuid PRIMARY KEY,
 name text NOT NULL UNIQUE
);
CREATE TABLE permissions (
 id uuid PRIMARY KEY,
 name text NOT NULL UNIQUE
);
CREATE TABLE role_permissions (
 role_id uuid NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
 permission_id uuid NOT NULL REFERENCES permissions(id) ON DELETE RESTRICT,
 PRIMARY KEY (role_id, permission_id)
);
CREATE TABLE member_roles (
 organization_id uuid NOT NULL,
 user_id uuid NOT NULL,
 role_id uuid NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
 PRIMARY KEY (organization_id, user_id, role_id),
 FOREIGN KEY (organization_id, user_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE TABLE sessions (
 id uuid PRIMARY KEY,
 user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 token_hash text NOT NULL UNIQUE,
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE targets (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 name text NOT NULL,
 base_url text NOT NULL,
 status text NOT NULL CHECK (status IN ('draft','authorized','archived')),
 version integer NOT NULL DEFAULT 1 CHECK (version > 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id)
);
CREATE TABLE target_scopes (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 target_id uuid NOT NULL,
 scope_spec text NOT NULL,
 authorization_ref text NOT NULL,
 valid_from timestamptz NOT NULL,
 valid_until timestamptz NOT NULL CHECK (valid_until > valid_from),
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, target_id),
 FOREIGN KEY (organization_id, target_id) REFERENCES targets(organization_id, id) ON DELETE RESTRICT
);
CREATE TABLE assessments (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 target_id uuid NOT NULL,
 scope_id uuid NOT NULL,
 status text NOT NULL CHECK (status IN ('draft','active','completed','cancelled')),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, target_id),
 FOREIGN KEY (organization_id, target_id) REFERENCES targets(organization_id, id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, scope_id, target_id) REFERENCES target_scopes(organization_id, id, target_id) ON DELETE RESTRICT
);
CREATE TABLE assessment_runs (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 assessment_id uuid NOT NULL,
 target_id uuid NOT NULL,
 status text NOT NULL CHECK (status IN ('queued','running','succeeded','failed','timed_out')),
 source_tool text NOT NULL,
 source_version text,
 started_at timestamptz,
 finished_at timestamptz,
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, target_id),
 FOREIGN KEY (organization_id, assessment_id, target_id) REFERENCES assessments(organization_id, id, target_id) ON DELETE RESTRICT
);
CREATE TABLE assessment_results (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 run_id uuid NOT NULL,
 target_id uuid NOT NULL,
 artifact_ref text NOT NULL,
 content_digest text NOT NULL,
 parser_version text NOT NULL,
 received_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, target_id),
 UNIQUE (organization_id, run_id, content_digest),
 FOREIGN KEY (organization_id, run_id, target_id) REFERENCES assessment_runs(organization_id, id, target_id) ON DELETE RESTRICT
);
CREATE TABLE findings (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 target_id uuid NOT NULL,
 title text NOT NULL,
 affected_endpoint text NOT NULL,
 fingerprint_version text NOT NULL,
 fingerprint text NOT NULL,
 status text NOT NULL CHECK (status IN ('open','prioritized','assigned','in_remediation','pending_verification','verified','closed','reopened')),
 severity text CHECK (severity IN ('critical','high','medium','low','informational','unknown')),
 first_seen_at timestamptz NOT NULL,
 last_seen_at timestamptz NOT NULL CHECK (last_seen_at >= first_seen_at),
 version integer NOT NULL DEFAULT 1 CHECK (version > 0),
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, target_id),
 UNIQUE (organization_id, target_id, fingerprint_version, fingerprint),
 FOREIGN KEY (organization_id, target_id) REFERENCES targets(organization_id, id) ON DELETE RESTRICT
);
CREATE TABLE finding_occurrences (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 target_id uuid NOT NULL,
 result_id uuid NOT NULL,
 source_record_key text NOT NULL,
 observed_at timestamptz NOT NULL,
 evidence_ref text,
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, result_id, source_record_key),
 FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, result_id, target_id) REFERENCES assessment_results(organization_id, id, target_id) ON DELETE RESTRICT
);
CREATE TABLE vulnerability_references (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 reference_type text NOT NULL,
 reference_value text NOT NULL,
 UNIQUE (organization_id, finding_id, reference_type, reference_value),
 FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT
);
CREATE TABLE risk_assessments (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 assessed_by uuid NOT NULL,
 cvss_version text,
 cvss_vector text,
 cvss_score numeric(3,1) CHECK (cvss_score BETWEEN 0 AND 10),
 methodology_version text NOT NULL,
 assessed_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, finding_id),
 FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, assessed_by) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE TABLE risk_factor_values (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 risk_assessment_id uuid NOT NULL,
 factor_key text NOT NULL,
 value_text text,
 source text NOT NULL,
 observed_at timestamptz,
 UNIQUE (organization_id, risk_assessment_id, factor_key),
 FOREIGN KEY (organization_id, risk_assessment_id) REFERENCES risk_assessments(organization_id, id) ON DELETE RESTRICT
);
CREATE TABLE ml_models (
 id uuid PRIMARY KEY,
 model_name text NOT NULL,
 model_version text NOT NULL,
 feature_schema_version text NOT NULL,
 artifact_digest text NOT NULL,
 UNIQUE (model_name, model_version)
);
CREATE TABLE ml_predictions (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 risk_assessment_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 model_id uuid NOT NULL REFERENCES ml_models(id) ON DELETE RESTRICT,
 request_id uuid NOT NULL,
 feature_snapshot jsonb NOT NULL,
 predicted_priority text NOT NULL CHECK (predicted_priority IN ('P1','P2','P3','P4')),
 confidence numeric(6,5) CHECK (confidence BETWEEN 0 AND 1),
 class_probabilities jsonb,
 predicted_at timestamptz NOT NULL,
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, finding_id),
 UNIQUE (organization_id, request_id),
 FOREIGN KEY (organization_id, risk_assessment_id, finding_id) REFERENCES risk_assessments(organization_id, id, finding_id) ON DELETE RESTRICT
);
CREATE TABLE priority_decisions (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 prediction_id uuid,
 decided_by uuid NOT NULL,
 priority text NOT NULL CHECK (priority IN ('P1','P2','P3','P4')),
 reason text,
 decided_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, prediction_id, finding_id) REFERENCES ml_predictions(organization_id, id, finding_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, decided_by) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE TABLE remediation_tasks (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 assignee_id uuid NOT NULL,
 status text NOT NULL CHECK (status IN ('open','in_progress','submitted','done','reopened')),
 due_at timestamptz,
 version integer NOT NULL DEFAULT 1 CHECK (version > 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, finding_id),
 FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, assignee_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
-- Explicitly links one reassessment run to multiple relevant tasks, constrained by tenant/target/finding.
CREATE TABLE remediation_task_assessment_runs (
 organization_id uuid NOT NULL,
 task_id uuid NOT NULL,
 run_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 target_id uuid NOT NULL,
 coverage_note text NOT NULL,
 linked_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY (organization_id, task_id, run_id),
 UNIQUE (organization_id, task_id, run_id, finding_id, target_id),
 FOREIGN KEY (organization_id, task_id, finding_id) REFERENCES remediation_tasks(organization_id, id, finding_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, run_id, target_id) REFERENCES assessment_runs(organization_id, id, target_id) ON DELETE RESTRICT
);
CREATE TABLE remediation_updates (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 task_id uuid NOT NULL,
 author_id uuid NOT NULL,
 note text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 FOREIGN KEY (organization_id, task_id) REFERENCES remediation_tasks(organization_id, id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, author_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE TABLE remediation_evidence (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 update_id uuid NOT NULL,
 artifact_ref text NOT NULL,
 content_digest text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (organization_id, update_id) REFERENCES remediation_updates(organization_id, id) ON DELETE RESTRICT
);
CREATE TABLE verifications (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 target_id uuid NOT NULL,
 task_id uuid NOT NULL,
 run_id uuid NOT NULL,
 verified_by uuid NOT NULL,
 outcome text NOT NULL CHECK (outcome IN ('passed','failed','inconclusive')),
 rationale text NOT NULL,
 verified_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, run_id, target_id) REFERENCES assessment_runs(organization_id, id, target_id),
 FOREIGN KEY (organization_id, task_id, finding_id) REFERENCES remediation_tasks(organization_id, id, finding_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, task_id, run_id, finding_id, target_id) REFERENCES remediation_task_assessment_runs(organization_id, task_id, run_id, finding_id, target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, verified_by) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE TABLE finding_status_history (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 from_status text,
 to_status text NOT NULL,
 reason text,
 created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, actor_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE TABLE audit_logs (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 actor_id uuid,
 action text NOT NULL,
 object_type text NOT NULL,
 object_id uuid,
 request_id uuid,
 outcome text NOT NULL CHECK (outcome IN ('success','denied','failure')),
 occurred_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (organization_id, actor_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE TABLE outbox_events (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 event_type text NOT NULL,
 aggregate_id uuid NOT NULL,
 payload jsonb NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 delivered_at timestamptz
);
CREATE INDEX findings_tenant_status_idx ON findings (organization_id, status, last_seen_at DESC);
CREATE INDEX findings_tenant_severity_idx ON findings (organization_id, severity);
CREATE INDEX assessments_target_idx ON assessments (organization_id, target_id, created_at DESC);
CREATE INDEX runs_assessment_idx ON assessment_runs (organization_id, assessment_id, started_at DESC);
CREATE INDEX decisions_finding_idx ON priority_decisions (organization_id, finding_id, decided_at DESC);
CREATE INDEX tasks_due_idx ON remediation_tasks (organization_id, status, due_at);
CREATE INDEX audit_history_idx ON audit_logs (organization_id, occurred_at DESC);
CREATE INDEX outbox_pending_idx ON outbox_events (created_at) WHERE delivered_at IS NULL;
