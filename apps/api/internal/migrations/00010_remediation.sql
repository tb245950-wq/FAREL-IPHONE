-- +goose Up
-- The existing status column remains authoritative; API labels map to these stored values.
ALTER TABLE remediation_tasks DROP CONSTRAINT remediation_tasks_status_check;
ALTER TABLE remediation_tasks ADD CONSTRAINT remediation_tasks_status_check CHECK (status IN ('open','in_progress','submitted','under_verification','done','reopened'));

CREATE TABLE remediation_task_events (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL, task_id uuid NOT NULL,
 actor_id uuid NOT NULL, event_type text NOT NULL CHECK (event_type IN ('ASSIGNED','REASSIGNED','STATUS')),
 from_status text, to_status text, previous_assignee uuid, new_assignee uuid,
 reason text NOT NULL CHECK (length(btrim(reason)) > 0), created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (organization_id,task_id) REFERENCES remediation_tasks(organization_id,id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,actor_id) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,previous_assignee) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,new_assignee) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT
);
CREATE INDEX remediation_task_events_task_idx ON remediation_task_events(organization_id,task_id,created_at DESC);
CREATE TRIGGER remediation_task_events_immutable BEFORE UPDATE OR DELETE ON remediation_task_events FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

CREATE TABLE remediation_submissions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL, task_id uuid NOT NULL,
 submitted_by uuid NOT NULL, submitted_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id,id,task_id),
 FOREIGN KEY (organization_id,task_id) REFERENCES remediation_tasks(organization_id,id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,submitted_by) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT
);
CREATE INDEX remediation_submissions_task_idx ON remediation_submissions(organization_id,task_id,submitted_at DESC);
CREATE TRIGGER remediation_submissions_immutable BEFORE UPDATE OR DELETE ON remediation_submissions FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

ALTER TABLE remediation_task_assessment_runs ADD COLUMN submission_id uuid;
ALTER TABLE remediation_task_assessment_runs ADD CONSTRAINT coverage_submission_fk FOREIGN KEY (organization_id,submission_id,task_id) REFERENCES remediation_submissions(organization_id,id,task_id) ON DELETE RESTRICT;
CREATE TRIGGER remediation_coverage_immutable BEFORE UPDATE OR DELETE ON remediation_task_assessment_runs FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

CREATE TABLE reassessment_observations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL, task_id uuid NOT NULL,
 run_id uuid NOT NULL, finding_id uuid NOT NULL, target_id uuid NOT NULL, submission_id uuid NOT NULL,
 result_id uuid NOT NULL, observed_state text NOT NULL CHECK (observed_state IN ('REMEDIATED','PERSISTENT','INCONCLUSIVE')),
 endpoint text NOT NULL, method text NOT NULL, vulnerability_context text NOT NULL,
 procedure text NOT NULL, evidence_ref text NOT NULL, evidence_digest text NOT NULL,
 limitations text NOT NULL DEFAULT '', recorded_by uuid NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 CHECK (length(btrim(procedure)) > 0 AND length(btrim(evidence_ref)) > 0 AND length(btrim(evidence_digest))=64),
 UNIQUE (organization_id,task_id,run_id),
 FOREIGN KEY (organization_id,task_id,run_id,finding_id,target_id) REFERENCES remediation_task_assessment_runs(organization_id,task_id,run_id,finding_id,target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,submission_id,task_id) REFERENCES remediation_submissions(organization_id,id,task_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,result_id,run_id,target_id) REFERENCES assessment_results(organization_id,id,run_id,target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,recorded_by) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT
);
CREATE TRIGGER reassessment_observations_immutable BEFORE UPDATE OR DELETE ON reassessment_observations FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

ALTER TABLE remediation_evidence ADD COLUMN task_id uuid;
ALTER TABLE remediation_evidence ADD COLUMN uploaded_by uuid;
ALTER TABLE remediation_evidence ADD COLUMN storage_id uuid;
ALTER TABLE remediation_evidence ADD COLUMN original_filename text;
ALTER TABLE remediation_evidence ADD COLUMN content_type text;
ALTER TABLE remediation_evidence ADD COLUMN byte_size bigint CHECK (byte_size BETWEEN 1 AND 10485760);
ALTER TABLE remediation_evidence ADD CONSTRAINT remediation_evidence_task_fk FOREIGN KEY (organization_id,task_id) REFERENCES remediation_tasks(organization_id,id) ON DELETE RESTRICT;
ALTER TABLE remediation_evidence ADD CONSTRAINT remediation_evidence_actor_fk FOREIGN KEY (organization_id,uploaded_by) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT;
CREATE UNIQUE INDEX remediation_evidence_storage_id_idx ON remediation_evidence(storage_id) WHERE storage_id IS NOT NULL;
CREATE INDEX remediation_evidence_task_idx ON remediation_evidence(organization_id,task_id,created_at DESC);

ALTER TABLE verifications ADD COLUMN submission_id uuid;
ALTER TABLE verifications ADD COLUMN observation_id uuid REFERENCES reassessment_observations(id) ON DELETE RESTRICT;
ALTER TABLE verifications ADD CONSTRAINT verification_submission_fk FOREIGN KEY (organization_id,submission_id,task_id) REFERENCES remediation_submissions(organization_id,id,task_id) ON DELETE RESTRICT;

INSERT INTO permissions(id,name,delegable) SELECT gen_random_uuid(),'remediation.evidence.read',false
WHERE NOT EXISTS (SELECT 1 FROM permissions WHERE name='remediation.evidence.read');
ALTER TABLE role_permissions DISABLE TRIGGER role_permission_guard;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.system_defined
AND r.name IN ('Security Analyst','Developer') AND p.name='remediation.evidence.read' ON CONFLICT DO NOTHING;
ALTER TABLE role_permissions ENABLE TRIGGER role_permission_guard;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 06 migration requires backup/restore recovery'; END $$;
-- +goose StatementEnd
