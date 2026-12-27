-- +goose Up
-- Phase 02 domain schema; original 29-table proposal reviewed against controlling XLSX.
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
CREATE TABLE remediation_task_assessment_runs (
 organization_id uuid NOT NULL,
 task_id uuid NOT NULL,
 run_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 target_id uuid NOT NULL,
 run_kind text NOT NULL DEFAULT 'reassessment' CHECK (run_kind = 'reassessment'),
 coverage_note text NOT NULL,
 linked_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY (organization_id, task_id, run_id),
 UNIQUE (organization_id, task_id, run_id, finding_id, target_id),
 FOREIGN KEY (organization_id, task_id, finding_id) REFERENCES remediation_tasks(organization_id, id, finding_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, run_id, target_id, run_kind) REFERENCES assessment_runs(organization_id, id, target_id, run_kind) ON DELETE RESTRICT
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
 result_id uuid NOT NULL,
 evidence_ref text NOT NULL CHECK (length(btrim(evidence_ref)) > 0),
 evidence_digest text NOT NULL CHECK (length(btrim(evidence_digest)) > 0),
 verified_by uuid NOT NULL,
 outcome text NOT NULL CHECK (outcome IN ('passed','failed','inconclusive')),
 rationale text NOT NULL,
 verified_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, run_id, target_id) REFERENCES assessment_runs(organization_id, id, target_id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id, result_id, run_id, target_id) REFERENCES assessment_results(organization_id, id, run_id, target_id) ON DELETE RESTRICT,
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
 system_actor text,
 action text NOT NULL,
 object_type text NOT NULL,
 object_id uuid,
 request_id uuid,
 outcome text NOT NULL CHECK (outcome IN ('success','denied','failure')),
 CHECK ((actor_id IS NOT NULL) <> (system_actor IS NOT NULL)),
 CHECK (system_actor IS NULL OR length(btrim(system_actor)) > 0),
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
CREATE INDEX decisions_finding_idx ON priority_decisions (organization_id, finding_id, decided_at DESC);
CREATE INDEX tasks_due_idx ON remediation_tasks (organization_id, status, due_at);
CREATE INDEX audit_history_idx ON audit_logs (organization_id, occurred_at DESC);
CREATE INDEX outbox_pending_idx ON outbox_events (created_at) WHERE delivered_at IS NULL;
CREATE INDEX coverage_run_idx ON remediation_task_assessment_runs (organization_id, run_id);
CREATE INDEX verifications_finding_idx ON verifications (organization_id, finding_id, verified_at DESC);
-- Structural closure guard; Security Analyst authorization and evidence adequacy remain API checks.
-- +goose StatementBegin
CREATE FUNCTION guard_finding_closure() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE latest_outcome text;
BEGIN
 IF NEW.status NOT IN ('verified','closed') THEN RETURN NEW; END IF;
 IF TG_OP = 'INSERT' THEN
  RAISE EXCEPTION 'invalid finding verification transition' USING ERRCODE = '23514';
 END IF;
 IF (NEW.status = 'verified' AND OLD.status <> 'pending_verification') OR
    (NEW.status = 'closed' AND OLD.status <> 'verified') THEN
  RAISE EXCEPTION 'invalid finding verification transition' USING ERRCODE = '23514';
 END IF;
 SELECT v.outcome INTO latest_outcome
 FROM verifications v
 WHERE v.organization_id = NEW.organization_id AND v.finding_id = NEW.id
   AND v.verified_at >= NEW.last_seen_at
 ORDER BY v.verified_at DESC, v.id DESC LIMIT 1;
 IF latest_outcome IS DISTINCT FROM 'passed' THEN
  RAISE EXCEPTION 'passed verification required' USING ERRCODE = '23514';
 END IF;
 RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER findings_closure_guard BEFORE INSERT OR UPDATE OF status ON findings FOR EACH ROW EXECUTE FUNCTION guard_finding_closure();
-- Retain history; runtime writes must still be authorized by the API.
-- +goose StatementBegin
CREATE FUNCTION reject_historical_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'historical record is append-only' USING ERRCODE = '23514';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER assessment_results_immutable BEFORE UPDATE OR DELETE ON assessment_results FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER finding_occurrences_immutable BEFORE UPDATE OR DELETE ON finding_occurrences FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER risk_assessments_immutable BEFORE UPDATE OR DELETE ON risk_assessments FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER risk_factor_values_immutable BEFORE UPDATE OR DELETE ON risk_factor_values FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER ml_predictions_immutable BEFORE UPDATE OR DELETE ON ml_predictions FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER priority_decisions_immutable BEFORE UPDATE OR DELETE ON priority_decisions FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER remediation_updates_immutable BEFORE UPDATE OR DELETE ON remediation_updates FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER remediation_evidence_immutable BEFORE UPDATE OR DELETE ON remediation_evidence FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER verifications_immutable BEFORE UPDATE OR DELETE ON verifications FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER finding_status_history_immutable BEFORE UPDATE OR DELETE ON finding_status_history FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();
CREATE TRIGGER audit_logs_immutable BEFORE UPDATE OR DELETE ON audit_logs FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

-- +goose Down
-- Recovery is backup/restore; never drop domain records through goose down.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 02 domain migrations require backup/restore recovery'; END $$;
-- +goose StatementEnd
