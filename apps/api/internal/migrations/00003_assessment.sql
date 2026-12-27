-- +goose Up
-- Phase 02 domain schema; original 29-table proposal reviewed against controlling XLSX.
CREATE TABLE assets (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 name text NOT NULL CHECK (length(btrim(name)) > 0),
 kind text NOT NULL CHECK (length(btrim(kind)) > 0),
 status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','archived')),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id)
);
CREATE TABLE targets (
 id uuid PRIMARY KEY,
 organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
 asset_id uuid NOT NULL,
 name text NOT NULL,
 base_url text NOT NULL,
 status text NOT NULL CHECK (status IN ('draft','authorized','archived')),
 version integer NOT NULL DEFAULT 1 CHECK (version > 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id, id),
 FOREIGN KEY (organization_id, asset_id) REFERENCES assets(organization_id, id) ON DELETE RESTRICT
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
 run_kind text NOT NULL DEFAULT 'initial' CHECK (run_kind IN ('initial','reassessment')),
 status text NOT NULL CHECK (status IN ('queued','running','succeeded','failed','timed_out')),
 source_tool text NOT NULL,
 source_version text,
 started_at timestamptz,
 finished_at timestamptz,
 UNIQUE (organization_id, id),
 UNIQUE (organization_id, id, target_id),
 UNIQUE (organization_id, id, target_id, run_kind),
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
 UNIQUE (organization_id, id, run_id, target_id),
 UNIQUE (organization_id, run_id, content_digest),
 FOREIGN KEY (organization_id, run_id, target_id) REFERENCES assessment_runs(organization_id, id, target_id) ON DELETE RESTRICT
);

-- +goose Down
-- Recovery is backup/restore; never drop domain records through goose down.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Phase 02 domain migrations require backup/restore recovery'; END $$;
-- +goose StatementEnd
