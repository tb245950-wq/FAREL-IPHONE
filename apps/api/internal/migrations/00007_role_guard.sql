-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION guard_role_change_v2() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP = 'DELETE' THEN
  RAISE EXCEPTION 'roles are archived, not deleted' USING ERRCODE='23514';
 END IF;
 IF TG_OP = 'INSERT' AND NEW.system_defined THEN
  RAISE EXCEPTION 'system role creation is restricted to migrations' USING ERRCODE='23514';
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
DROP TRIGGER roles_change_guard ON roles;
CREATE TRIGGER roles_change_guard BEFORE INSERT OR UPDATE OR DELETE ON roles FOR EACH ROW EXECUTE FUNCTION guard_role_change_v2();

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 03 role guard requires backup/restore recovery'; END $$;
-- +goose StatementEnd
