-- +goose Up
ALTER TABLE target_scopes ADD COLUMN activity text NOT NULL DEFAULT 'offline_import' CHECK (activity = 'offline_import');
ALTER TABLE target_scopes ADD COLUMN status text NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT','APPROVED','REVOKED'));
ALTER TABLE target_scopes ADD COLUMN authorizing_party text NOT NULL DEFAULT '';
ALTER TABLE target_scopes ADD COLUMN created_by uuid;
ALTER TABLE target_scopes ADD COLUMN approved_by uuid;
ALTER TABLE target_scopes ADD COLUMN approved_at timestamptz;
ALTER TABLE target_scopes ADD COLUMN revoked_by uuid;
ALTER TABLE target_scopes ADD COLUMN revoked_at timestamptz;
ALTER TABLE target_scopes ADD CONSTRAINT scope_creator_member FOREIGN KEY (organization_id,created_by) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT;
ALTER TABLE target_scopes ADD CONSTRAINT scope_approver_member FOREIGN KEY (organization_id,approved_by) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT;
ALTER TABLE target_scopes ADD CONSTRAINT scope_revoker_member FOREIGN KEY (organization_id,revoked_by) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT;
ALTER TABLE target_scopes ADD CONSTRAINT scope_approval_check CHECK (status = 'DRAFT' OR (length(btrim(authorizing_party)) > 0 AND length(btrim(authorization_ref)) > 0 AND created_by IS NOT NULL AND approved_by IS NOT NULL AND approved_by <> created_by AND approved_at IS NOT NULL));

ALTER TABLE finding_occurrences ADD COLUMN source_tool text;
ALTER TABLE finding_occurrences ADD COLUMN source_vulnerability_id text;
ALTER TABLE finding_occurrences ADD COLUMN source_endpoint text;
ALTER TABLE finding_occurrences ADD COLUMN source_method text;
ALTER TABLE finding_occurrences ADD COLUMN source_location text;
ALTER TABLE finding_occurrences ADD COLUMN original_severity text;
ALTER TABLE finding_occurrences ADD COLUMN original_description text;
ALTER TABLE finding_occurrences ADD COLUMN original_cvss text;
ALTER TABLE finding_occurrences ADD COLUMN original_cve jsonb;
ALTER TABLE finding_occurrences ADD COLUMN original_cwe jsonb;
ALTER TABLE finding_occurrences ADD COLUMN source_evidence text;

CREATE TABLE finding_annotations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 organization_id uuid NOT NULL,
 finding_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 note text,
 description text,
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK ((note IS NOT NULL AND length(btrim(note)) > 0) OR (description IS NOT NULL AND length(btrim(description)) > 0)),
 FOREIGN KEY (organization_id,finding_id) REFERENCES findings(organization_id,id) ON DELETE RESTRICT,
 FOREIGN KEY (organization_id,actor_id) REFERENCES organization_members(organization_id,user_id) ON DELETE RESTRICT
);
CREATE INDEX finding_annotations_idx ON finding_annotations(organization_id,finding_id,created_at DESC);
CREATE TRIGGER finding_annotations_immutable BEFORE UPDATE OR DELETE ON finding_annotations FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

INSERT INTO permissions(id,name,delegable) SELECT gen_random_uuid(),v.name,false FROM (VALUES ('scope.approve'),('scope.revoke')) v(name)
WHERE NOT EXISTS (SELECT 1 FROM permissions p WHERE p.name=v.name);
ALTER TABLE role_permissions DISABLE TRIGGER role_permission_guard;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.system_defined AND r.name='Administrator' AND p.name IN ('scope.approve','scope.revoke') ON CONFLICT DO NOTHING;
ALTER TABLE role_permissions ENABLE TRIGGER role_permission_guard;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 04 migration requires backup/restore recovery'; END $$;
-- +goose StatementEnd
