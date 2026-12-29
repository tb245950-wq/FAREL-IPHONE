-- +goose Up
-- Reinforce API semantic bindings with tenant/task/submission composite foreign keys.
ALTER TABLE remediation_updates ADD CONSTRAINT remediation_updates_task_identity UNIQUE (organization_id,id,task_id);
ALTER TABLE remediation_evidence ADD CONSTRAINT remediation_evidence_update_task_fk FOREIGN KEY (organization_id,update_id,task_id) REFERENCES remediation_updates(organization_id,id,task_id) ON DELETE RESTRICT;

ALTER TABLE remediation_task_assessment_runs ADD CONSTRAINT coverage_submission_identity UNIQUE (organization_id,task_id,run_id,submission_id);
ALTER TABLE reassessment_observations ADD CONSTRAINT observation_coverage_submission_fk FOREIGN KEY (organization_id,task_id,run_id,submission_id) REFERENCES remediation_task_assessment_runs(organization_id,task_id,run_id,submission_id) ON DELETE RESTRICT;
ALTER TABLE reassessment_observations ADD CONSTRAINT observation_verification_identity UNIQUE (organization_id,id,task_id,run_id,submission_id);
ALTER TABLE verifications ADD CONSTRAINT verification_observation_binding_fk FOREIGN KEY (organization_id,observation_id,task_id,run_id,submission_id) REFERENCES reassessment_observations(organization_id,id,task_id,run_id,submission_id) ON DELETE RESTRICT;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 06 binding migration requires backup/restore recovery'; END $$;
-- +goose StatementEnd
