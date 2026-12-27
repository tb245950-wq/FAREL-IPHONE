-- +goose Up
-- Phase 02 domain schema; original 29-table proposal reviewed against controlling XLSX.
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
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK (expires_at > created_at)
);

-- +goose Down
-- Recovery is backup/restore; never drop domain records through goose down.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 02 domain migrations require backup/restore recovery'; END $$;
-- +goose StatementEnd
