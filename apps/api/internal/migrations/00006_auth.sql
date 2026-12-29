-- +goose Up
ALTER TABLE roles ADD COLUMN organization_id uuid REFERENCES organizations(id) ON DELETE RESTRICT;
ALTER TABLE roles ADD COLUMN description text NOT NULL DEFAULT '';
ALTER TABLE roles ADD COLUMN system_defined boolean NOT NULL DEFAULT true;
ALTER TABLE roles ADD COLUMN status text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','ARCHIVED'));
ALTER TABLE roles ADD CONSTRAINT roles_scope_check CHECK (system_defined = (organization_id IS NULL));
ALTER TABLE roles DROP CONSTRAINT roles_name_key;
CREATE UNIQUE INDEX roles_system_name ON roles (lower(name)) WHERE system_defined;
CREATE UNIQUE INDEX roles_tenant_name ON roles (organization_id, lower(name)) WHERE NOT system_defined;
ALTER TABLE permissions ADD COLUMN delegable boolean NOT NULL DEFAULT false;
ALTER TABLE sessions ADD COLUMN last_seen_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE audit_logs ADD COLUMN details jsonb NOT NULL DEFAULT '{}'::jsonb;

INSERT INTO roles (id,name) SELECT gen_random_uuid(), v.name
FROM (VALUES ('Administrator'),('Security Analyst'),('Developer')) v(name)
WHERE NOT EXISTS (SELECT 1 FROM roles r WHERE r.name=v.name AND r.system_defined);

INSERT INTO permissions (id,name,delegable)
SELECT gen_random_uuid(),v.name,v.delegable FROM (VALUES
 ('organization.read',false),('profile.read',false),('profile.update',false),('password.change',false),
 ('member.read',false),('member.update',false),('member.remove',false),('member.invite',false),
 ('member.role.assign',false),('member.suspend',false),('member.reactivate',false),
 ('role.list',false),('role.read',false),('role.create',false),('role.update',false),
 ('role.permissions.update',false),('role.archive',false),('role.assignment.read',false),
 ('role.assignment.create',false),('role.assignment.revoke',false),
 ('dashboard.read',true),('target.read',true),('target.create',false),('target.update',false),
 ('target.archive',false),('assessment.create',false),('assessment.import',false),
 ('finding.read',true),('finding.update',false),('finding.history.read',true),
 ('risk.assess',false),('prediction.request',false),('prediction.read',true),
 ('priority.accept',false),('priority.override',false),('remediation.assign',false),
 ('remediation.read',true),('remediation.progress.update',false),('remediation.note.add',false),
 ('remediation.evidence.add',false),('reassessment.create',false),('reassessment.read',true),
 ('verification.decide',false),('finding.reopen',false),('finding.close',false),
 ('report.read',false),('audit.read',false)
) v(name,delegable)
WHERE NOT EXISTS (SELECT 1 FROM permissions p WHERE p.name=v.name);

INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM (VALUES
 ('Administrator','organization.read'),('Administrator','profile.read'),('Administrator','profile.update'),
 ('Administrator','password.change'),('Administrator','member.read'),('Administrator','member.update'),
 ('Administrator','member.remove'),('Administrator','member.invite'),('Administrator','member.role.assign'),
 ('Administrator','member.suspend'),('Administrator','member.reactivate'),('Administrator','role.list'),
 ('Administrator','role.read'),('Administrator','role.create'),('Administrator','role.update'),
 ('Administrator','role.permissions.update'),('Administrator','role.archive'),
 ('Administrator','role.assignment.read'),('Administrator','role.assignment.create'),
 ('Administrator','role.assignment.revoke'),('Administrator','dashboard.read'),
 ('Administrator','report.read'),('Administrator','audit.read'),
 ('Security Analyst','organization.read'),('Security Analyst','profile.read'),
 ('Security Analyst','profile.update'),('Security Analyst','password.change'),
 ('Security Analyst','dashboard.read'),('Security Analyst','target.read'),
 ('Security Analyst','target.create'),('Security Analyst','target.update'),
 ('Security Analyst','target.archive'),('Security Analyst','assessment.create'),
 ('Security Analyst','assessment.import'),('Security Analyst','finding.read'),
 ('Security Analyst','finding.update'),('Security Analyst','finding.history.read'),
 ('Security Analyst','risk.assess'),('Security Analyst','prediction.request'),
 ('Security Analyst','prediction.read'),('Security Analyst','priority.accept'),
 ('Security Analyst','priority.override'),('Security Analyst','remediation.assign'),
 ('Security Analyst','remediation.read'),('Security Analyst','reassessment.create'),
 ('Security Analyst','reassessment.read'),('Security Analyst','verification.decide'),
 ('Security Analyst','finding.reopen'),('Security Analyst','finding.close'),
 ('Security Analyst','report.read'),
 ('Developer','organization.read'),('Developer','profile.read'),('Developer','profile.update'),
 ('Developer','password.change'),('Developer','dashboard.read'),('Developer','target.read'),
 ('Developer','finding.read'),('Developer','finding.history.read'),('Developer','prediction.read'),
 ('Developer','remediation.read'),('Developer','remediation.progress.update'),
 ('Developer','remediation.note.add'),('Developer','remediation.evidence.add'),
 ('Developer','reassessment.read')
) v(role_name,permission_name)
JOIN roles r ON r.name=v.role_name AND r.system_defined
JOIN permissions p ON p.name=v.permission_name
ON CONFLICT DO NOTHING;

-- +goose StatementBegin
CREATE FUNCTION guard_role_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP = 'DELETE' THEN
  RAISE EXCEPTION 'roles are archived, not deleted' USING ERRCODE='23514';
 END IF;
 IF TG_OP = 'UPDATE' AND OLD.system_defined THEN
  RAISE EXCEPTION 'system role is immutable' USING ERRCODE='23514';
 END IF;
 IF NOT NEW.system_defined AND lower(NEW.name) IN ('administrator','security analyst','developer') THEN
  RAISE EXCEPTION 'reserved role name' USING ERRCODE='23514';
 END IF;
 IF TG_OP = 'UPDATE' AND (NEW.organization_id IS DISTINCT FROM OLD.organization_id OR NEW.system_defined IS DISTINCT FROM OLD.system_defined) THEN
  RAISE EXCEPTION 'role scope is immutable' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER roles_change_guard BEFORE INSERT OR UPDATE OR DELETE ON roles FOR EACH ROW EXECUTE FUNCTION guard_role_change();

-- +goose StatementBegin
CREATE FUNCTION guard_role_permission() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE role_system boolean; role_status text; can_delegate boolean;
BEGIN
 SELECT system_defined,status INTO role_system,role_status FROM roles WHERE id=COALESCE(NEW.role_id,OLD.role_id);
 IF role_system THEN
  RAISE EXCEPTION 'system role grants are immutable' USING ERRCODE='23514';
 END IF;
 IF TG_OP = 'INSERT' THEN
  SELECT delegable INTO can_delegate FROM permissions WHERE id=NEW.permission_id;
  IF role_status <> 'ACTIVE' OR NOT coalesce(can_delegate,false) THEN
   RAISE EXCEPTION 'permission is not delegable' USING ERRCODE='23514';
  END IF;
  RETURN NEW;
 END IF;
 IF TG_OP = 'UPDATE' THEN
  RAISE EXCEPTION 'replace grants by delete/insert' USING ERRCODE='23514';
 END IF;
 RETURN OLD;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER role_permission_guard BEFORE INSERT OR UPDATE OR DELETE ON role_permissions FOR EACH ROW EXECUTE FUNCTION guard_role_permission();

-- +goose StatementBegin
CREATE FUNCTION guard_member_role() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE role_org uuid; role_system boolean; role_status text;
BEGIN
 IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
 SELECT organization_id,system_defined,status INTO role_org,role_system,role_status FROM roles WHERE id=NEW.role_id;
 IF role_status <> 'ACTIVE' OR (NOT role_system AND role_org IS DISTINCT FROM NEW.organization_id) THEN
  RAISE EXCEPTION 'role is not available in organization' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER member_role_guard BEFORE INSERT OR UPDATE ON member_roles FOR EACH ROW EXECUTE FUNCTION guard_member_role();

CREATE TABLE password_resets (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 token_hash text NOT NULL UNIQUE,
 expires_at timestamptz NOT NULL,
 consumed_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE invitations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 email text NOT NULL,
 role_id uuid NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
 inviter_id uuid NOT NULL,
 token_hash text NOT NULL UNIQUE,
 expires_at timestamptz NOT NULL,
 accepted_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (organization_id,inviter_id) REFERENCES organization_members(organization_id,user_id)
);
CREATE TABLE auth_audit_events (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 organization_id uuid REFERENCES organizations(id) ON DELETE RESTRICT,
 user_id uuid REFERENCES users(id) ON DELETE RESTRICT,
 action text NOT NULL,
 outcome text NOT NULL CHECK (outcome IN ('success','denied','failure')),
 email_digest text,
 source_digest text,
 occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX auth_audit_email_idx ON auth_audit_events(email_digest,occurred_at DESC) WHERE outcome='failure';
CREATE INDEX auth_audit_source_idx ON auth_audit_events(source_digest,occurred_at DESC) WHERE outcome='failure';
CREATE TRIGGER auth_audit_immutable BEFORE UPDATE OR DELETE ON auth_audit_events FOR EACH ROW EXECUTE FUNCTION reject_historical_mutation();

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 03 auth migration requires backup/restore recovery'; END $$;
-- +goose StatementEnd
