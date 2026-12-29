-- +goose Up
ALTER TABLE assets ADD COLUMN criticality smallint CHECK (criticality BETWEEN 1 AND 5);
ALTER TABLE assets ADD COLUMN exposure text NOT NULL DEFAULT 'UNKNOWN' CHECK (exposure IN ('INTERNET','INTERNAL','ISOLATED','UNKNOWN'));

CREATE TABLE asset_context_history (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL, asset_id uuid NOT NULL,
 actor_id uuid NOT NULL, previous_criticality smallint, criticality smallint,
 previous_exposure text NOT NULL, exposure text NOT NULL,
 justification text NOT NULL CHECK (length(btrim(justification)) > 0),
 information_source text NOT NULL CHECK (length(btrim(information_source)) > 0),
 changed_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (organization_id,asset_id) REFERENCES assets(organization_id,id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,actor_id) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT
);
CREATE INDEX asset_context_history_idx ON asset_context_history(organization_id,asset_id,changed_at DESC);
CREATE TRIGGER asset_context_history_immutable BEFORE UPDATE OR DELETE ON asset_context_history FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

CREATE TABLE finding_context_evidence (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL, finding_id uuid NOT NULL,
 actor_id uuid NOT NULL, kind text NOT NULL CHECK (kind IN ('CVSS','EXPLOITABILITY','THREAT')),
 state text, source text NOT NULL CHECK (length(btrim(source)) > 0),
 reference text NOT NULL CHECK (length(btrim(reference)) > 0),
 observed_at timestamptz NOT NULL, verified_at timestamptz NOT NULL,
 cvss_version text, cvss_vector text, cvss_score numeric(3,1) CHECK (cvss_score BETWEEN 0 AND 10),
 vector_verified boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK (observed_at <= verified_at),
 CHECK ((kind='CVSS' AND state IS NULL AND cvss_version IN ('3.0','3.1','4.0') AND cvss_score IS NOT NULL)
    OR (kind='EXPLOITABILITY' AND state IN ('CONFIRMED','NOT_OBSERVED','UNKNOWN') AND cvss_version IS NULL AND cvss_score IS NULL)
    OR (kind='THREAT' AND state IN ('ACTIVE','NOT_OBSERVED','UNKNOWN') AND cvss_version IS NULL AND cvss_score IS NULL)),
 CHECK (vector_verified = (cvss_vector IS NOT NULL)),
 FOREIGN KEY (organization_id,finding_id) REFERENCES findings(organization_id,id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,actor_id) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT
);
CREATE INDEX finding_context_evidence_idx ON finding_context_evidence(organization_id,finding_id,kind,verified_at DESC,created_at DESC);
CREATE TRIGGER finding_context_evidence_immutable BEFORE UPDATE OR DELETE ON finding_context_evidence FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

CREATE TABLE finding_analyst_severity (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL, finding_id uuid NOT NULL,
 actor_id uuid NOT NULL, severity text NOT NULL CHECK (severity IN ('INFO','LOW','MEDIUM','HIGH','CRITICAL')),
 justification text NOT NULL CHECK (length(btrim(justification)) > 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (organization_id,finding_id) REFERENCES findings(organization_id,id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,actor_id) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT
);
CREATE INDEX finding_analyst_severity_idx ON finding_analyst_severity(organization_id,finding_id,created_at DESC);
CREATE TRIGGER finding_analyst_severity_immutable BEFORE UPDATE OR DELETE ON finding_analyst_severity FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

ALTER TABLE risk_assessments ADD COLUMN calculation_status text NOT NULL DEFAULT 'INSUFFICIENT_DATA' CHECK (calculation_status IN ('COMPLETE','INSUFFICIENT_DATA'));
ALTER TABLE risk_assessments ADD COLUMN risk_score numeric(4,2) CHECK (risk_score BETWEEN 0 AND 10);
ALTER TABLE risk_assessments ADD COLUMN risk_class text CHECK (risk_class IN ('LOW','MEDIUM','HIGH','CRITICAL'));
ALTER TABLE risk_assessments ADD COLUMN missing_reasons jsonb NOT NULL DEFAULT '[]'::jsonb;
ALTER TABLE risk_assessments ADD COLUMN input_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE risk_assessments ADD CONSTRAINT risk_assessment_output_check CHECK ((calculation_status='COMPLETE' AND risk_score IS NOT NULL AND risk_class IS NOT NULL) OR (calculation_status='INSUFFICIENT_DATA' AND risk_score IS NULL AND risk_class IS NULL));
ALTER TABLE risk_factor_values ADD COLUMN normalized_value numeric(4,2) CHECK (normalized_value BETWEEN 0 AND 10);
ALTER TABLE risk_factor_values ADD COLUMN weight numeric(4,2) CHECK (weight BETWEEN 0 AND 1);
ALTER TABLE risk_factor_values ADD COLUMN contribution numeric(4,2) CHECK (contribution BETWEEN 0 AND 10);
ALTER TABLE risk_factor_values ADD COLUMN evidence_id uuid REFERENCES finding_context_evidence(id) ON DELETE RESTRICT;

ALTER TABLE priority_decisions ADD COLUMN decision_type text CHECK (decision_type IN ('MANUAL','ACCEPT','OVERRIDE'));
ALTER TABLE priority_decisions ADD COLUMN provenance text;
ALTER TABLE priority_decisions ADD CONSTRAINT decision_type_prediction_check CHECK (decision_type IS NULL OR (decision_type='MANUAL' AND prediction_id IS NULL) OR (decision_type IN ('ACCEPT','OVERRIDE') AND prediction_id IS NOT NULL));
ALTER TABLE ml_predictions ADD COLUMN prediction_provenance text CHECK (prediction_provenance IN ('REAL','MOCK'));

INSERT INTO permissions(id,name,delegable) SELECT gen_random_uuid(),v.name,false FROM (VALUES
 ('asset.context.update'),('finding.context.update'),('finding.severity.update'),('priority.manual')) v(name)
WHERE NOT EXISTS (SELECT 1 FROM permissions p WHERE p.name=v.name);
ALTER TABLE role_permissions DISABLE TRIGGER role_permission_guard;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.system_defined AND r.name='Security Analyst'
 AND p.name IN ('asset.context.update','finding.context.update','finding.severity.update','priority.manual') ON CONFLICT DO NOTHING;
ALTER TABLE role_permissions ENABLE TRIGGER role_permission_guard;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 05 migration requires backup/restore recovery'; END $$;
-- +goose StatementEnd
