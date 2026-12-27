-- +goose Up
-- Phase 02 domain schema; original 29-table proposal reviewed against controlling XLSX.
CREATE TABLE vulnerability_definitions (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 namespace text NOT NULL CHECK (length(btrim(namespace)) > 0),
 identifier text NOT NULL CHECK (length(btrim(identifier)) > 0),
 title text NOT NULL CHECK (length(btrim(title)) > 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, namespace, identifier)
);
CREATE TABLE findings (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL,
 target_id uuid NOT NULL,
 vulnerability_definition_id uuid NOT NULL,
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
 UNIQUE (organization_id, target_id, vulnerability_definition_id, affected_endpoint),
 FOREIGN KEY (organization_id, vulnerability_definition_id) REFERENCES vulnerability_definitions(organization_id, id) ON DELETE RESTRICT,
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
 reason text NOT NULL CHECK (length(btrim(reason)) > 0),
 decided_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, prediction_id, finding_id) REFERENCES ml_predictions(organization_id, id, finding_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, decided_by) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT
);
CREATE INDEX findings_tenant_status_idx ON findings (organization_id, status, last_seen_at DESC);
CREATE INDEX findings_tenant_severity_idx ON findings (organization_id, severity);
CREATE INDEX assessments_target_idx ON assessments (organization_id, target_id, created_at DESC);
CREATE INDEX runs_assessment_idx ON assessment_runs (organization_id, assessment_id, started_at DESC);
CREATE INDEX targets_asset_idx ON targets (organization_id, asset_id);
CREATE INDEX occurrences_finding_idx ON finding_occurrences (organization_id, finding_id, observed_at DESC);
CREATE INDEX predictions_finding_idx ON ml_predictions (organization_id, finding_id, predicted_at DESC);

-- +goose Down
-- Recovery is backup/restore; never drop domain records through goose down.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 02 domain migrations require backup/restore recovery'; END $$;
-- +goose StatementEnd
