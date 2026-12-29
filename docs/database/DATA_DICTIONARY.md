# Phase 02 PostgreSQL data dictionary

**Phase 05 note:** Goose v9 changes are recorded in the delta at the end. Existing inventories are historical snapshots. The isolated PostgreSQL 17 v9 catalogue contains 38 domain tables.

**Phase 04 note:** Goose v8 additions are recorded in the delta at the end. The original table inventory is a version 5 snapshot; current isolated PostgreSQL 17 has 35 domain tables.

**Phase 03 implementation update:** The Phase 02 inventory below describes Goose 1–5. Goose v6–7 add the columns/tables listed in the Phase 03 delta section at the end of this document. PostgreSQL 17 catalog inspection of a fresh v7 migration reports 34 domain tables. See [schema impact](PHASE_03_RBAC_SCHEMA_IMPACT.md).

**Implemented candidate schema on PostgreSQL 17.12.** Generated from `pg_catalog` after Goose versions 1–5 on an isolated synthetic database. SQL migrations are authoritative; GORM AutoMigrate is not used. All 31 domain tables are listed. FR references are design traceability to the controlling 2026-11-26 XLSX; FRs remain `PLANNED`.

Every table uses non-destructive lifecycle handling. Foreign keys are restrictive unless a constraint below says otherwise; there is no automatic retention purge. Tenant-scope relationships are composite where required. Permission, evidence adequacy, finding normalization, and closure transitions still require application checks. PostgreSQL indexes that back PK/UNIQUE are listed alongside explicit query indexes.

## Tables

### `organizations`

Purpose: Tenant root. Traceability: FR-008–013,064.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `name` | `text` | no | — |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- PK `organizations_pkey`: `PRIMARY KEY (id)`

Indexes: `organizations_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `users`

Purpose: Global login identity. Traceability: FR-001–007.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `email` | `text` | no | — |
| `password_hash` | `text` | no | — |
| `active` | `boolean` | no | `true` |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- PK `users_pkey`: `PRIMARY KEY (id)`
- UNIQUE `users_email_key`: `UNIQUE (email)`

Indexes: `users_email_key`, `users_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `organization_members`

Purpose: User membership in an organization. Traceability: FR-008–013,064.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `organization_id` | `uuid` | no | — |
| `user_id` | `uuid` | no | — |
| `active` | `boolean` | no | `true` |

Constraints:
- FK `organization_members_organization_id_fkey`: `FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE RESTRICT`
- FK `organization_members_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT`
- PK `organization_members_pkey`: `PRIMARY KEY (organization_id, user_id)`

Indexes: `organization_members_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `roles`

Purpose: Three application role definitions. Traceability: FR-011–013.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `name` | `text` | no | — |

Constraints:
- PK `roles_pkey`: `PRIMARY KEY (id)`
- UNIQUE `roles_name_key`: `UNIQUE (name)`

Indexes: `roles_name_key`, `roles_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `permissions`

Purpose: Permission catalogue; exact grants pending Phase 03. Traceability: FR-011–013.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `name` | `text` | no | — |

Constraints:
- PK `permissions_pkey`: `PRIMARY KEY (id)`
- UNIQUE `permissions_name_key`: `UNIQUE (name)`

Indexes: `permissions_name_key`, `permissions_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `role_permissions`

Purpose: Role-to-permission grants. Traceability: FR-011–013.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `role_id` | `uuid` | no | — |
| `permission_id` | `uuid` | no | — |

Constraints:
- FK `role_permissions_permission_id_fkey`: `FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE RESTRICT`
- FK `role_permissions_role_id_fkey`: `FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE RESTRICT`
- PK `role_permissions_pkey`: `PRIMARY KEY (role_id, permission_id)`

Indexes: `role_permissions_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `member_roles`

Purpose: Organization member role assignment. Traceability: FR-011–013,064.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `organization_id` | `uuid` | no | — |
| `user_id` | `uuid` | no | — |
| `role_id` | `uuid` | no | — |

Constraints:
- FK `member_roles_organization_id_user_id_fkey`: `FOREIGN KEY (organization_id, user_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- FK `member_roles_role_id_fkey`: `FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE RESTRICT`
- PK `member_roles_pkey`: `PRIMARY KEY (organization_id, user_id, role_id)`

Indexes: `member_roles_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `sessions`

Purpose: Revocable login session metadata. Traceability: FR-001–002.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `user_id` | `uuid` | no | — |
| `token_hash` | `text` | no | — |
| `expires_at` | `timestamp with time zone` | no | — |
| `revoked_at` | `timestamp with time zone` | yes | — |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `sessions_check`: `CHECK (expires_at > created_at)`
- FK `sessions_user_id_fkey`: `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT`
- PK `sessions_pkey`: `PRIMARY KEY (id)`
- UNIQUE `sessions_token_hash_key`: `UNIQUE (token_hash)`

Indexes: `sessions_pkey`, `sessions_token_hash_key`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `assets`

Purpose: Organization asset inventory. Traceability: FR-019–022; owner DEC-03 domain coverage.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `name` | `text` | no | — |
| `kind` | `text` | no | — |
| `status` | `text` | no | `'active'::text` |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `assets_kind_check`: `CHECK (length(btrim(kind)) > 0)`
- CHECK `assets_name_check`: `CHECK (length(btrim(name)) > 0)`
- CHECK `assets_status_check`: `CHECK (status = ANY (ARRAY['active'::text, 'archived'::text]))`
- FK `assets_organization_id_fkey`: `FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE RESTRICT`
- PK `assets_pkey`: `PRIMARY KEY (id)`
- UNIQUE `assets_organization_id_id_key`: `UNIQUE (organization_id, id)`

Indexes: `assets_organization_id_id_key`, `assets_pkey`.

Lifecycle/deletion/transaction: State changes are non-destructive; use a short transaction and optimistic version where available; retain dependent history. Retention duration and legal holds remain owner decisions.

### `targets`

Purpose: Assessment endpoint bound to an asset. Traceability: FR-019–022,065–066.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `asset_id` | `uuid` | no | — |
| `name` | `text` | no | — |
| `base_url` | `text` | no | — |
| `status` | `text` | no | — |
| `version` | `integer` | no | `1` |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `targets_status_check`: `CHECK (status = ANY (ARRAY['draft'::text, 'authorized'::text, 'archived'::text]))`
- CHECK `targets_version_check`: `CHECK (version > 0)`
- FK `targets_organization_id_asset_id_fkey`: `FOREIGN KEY (organization_id, asset_id) REFERENCES assets(organization_id, id) ON DELETE RESTRICT`
- FK `targets_organization_id_fkey`: `FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE RESTRICT`
- PK `targets_pkey`: `PRIMARY KEY (id)`
- UNIQUE `targets_organization_id_id_key`: `UNIQUE (organization_id, id)`

Indexes: `targets_asset_idx`, `targets_organization_id_id_key`, `targets_pkey`.

Lifecycle/deletion/transaction: State changes are non-destructive; use a short transaction and optimistic version where available; retain dependent history. Retention duration and legal holds remain owner decisions.

### `target_scopes`

Purpose: Authorized target scope and validity window. Traceability: FR-019–026,065–066.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `scope_spec` | `text` | no | — |
| `authorization_ref` | `text` | no | — |
| `valid_from` | `timestamp with time zone` | no | — |
| `valid_until` | `timestamp with time zone` | no | — |

Constraints:
- CHECK `target_scopes_check`: `CHECK (valid_until > valid_from)`
- FK `target_scopes_organization_id_target_id_fkey`: `FOREIGN KEY (organization_id, target_id) REFERENCES targets(organization_id, id) ON DELETE RESTRICT`
- PK `target_scopes_pkey`: `PRIMARY KEY (id)`
- UNIQUE `target_scopes_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `target_scopes_organization_id_id_target_id_key`: `UNIQUE (organization_id, id, target_id)`

Indexes: `target_scopes_organization_id_id_key`, `target_scopes_organization_id_id_target_id_key`, `target_scopes_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `assessments`

Purpose: Assessment definition for a target and scope. Traceability: FR-023–026.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `scope_id` | `uuid` | no | — |
| `status` | `text` | no | — |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `assessments_status_check`: `CHECK (status = ANY (ARRAY['draft'::text, 'active'::text, 'completed'::text, 'cancelled'::text]))`
- FK `assessments_organization_id_scope_id_target_id_fkey`: `FOREIGN KEY (organization_id, scope_id, target_id) REFERENCES target_scopes(organization_id, id, target_id) ON DELETE RESTRICT`
- FK `assessments_organization_id_target_id_fkey`: `FOREIGN KEY (organization_id, target_id) REFERENCES targets(organization_id, id) ON DELETE RESTRICT`
- PK `assessments_pkey`: `PRIMARY KEY (id)`
- UNIQUE `assessments_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `assessments_organization_id_id_target_id_key`: `UNIQUE (organization_id, id, target_id)`

Indexes: `assessments_organization_id_id_key`, `assessments_organization_id_id_target_id_key`, `assessments_pkey`, `assessments_target_idx`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `assessment_runs`

Purpose: Initial or reassessment execution attempt. Traceability: FR-023–026,054–055.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `assessment_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `run_kind` | `text` | no | `'initial'::text` |
| `status` | `text` | no | — |
| `source_tool` | `text` | no | — |
| `source_version` | `text` | yes | — |
| `started_at` | `timestamp with time zone` | yes | — |
| `finished_at` | `timestamp with time zone` | yes | — |

Constraints:
- CHECK `assessment_runs_run_kind_check`: `CHECK (run_kind = ANY (ARRAY['initial'::text, 'reassessment'::text]))`
- CHECK `assessment_runs_status_check`: `CHECK (status = ANY (ARRAY['queued'::text, 'running'::text, 'succeeded'::text, 'failed'::text, 'timed_out'::text]))`
- FK `assessment_runs_organization_id_assessment_id_target_id_fkey`: `FOREIGN KEY (organization_id, assessment_id, target_id) REFERENCES assessments(organization_id, id, target_id) ON DELETE RESTRICT`
- PK `assessment_runs_pkey`: `PRIMARY KEY (id)`
- UNIQUE `assessment_runs_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `assessment_runs_organization_id_id_target_id_key`: `UNIQUE (organization_id, id, target_id)`
- UNIQUE `assessment_runs_organization_id_id_target_id_run_kind_key`: `UNIQUE (organization_id, id, target_id, run_kind)`

Indexes: `assessment_runs_organization_id_id_key`, `assessment_runs_organization_id_id_target_id_key`, `assessment_runs_organization_id_id_target_id_run_kind_key`, `assessment_runs_pkey`, `runs_assessment_idx`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `assessment_results`

Purpose: Imported result artifact and digest. Traceability: FR-027–028,055.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `run_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `artifact_ref` | `text` | no | — |
| `content_digest` | `text` | no | — |
| `parser_version` | `text` | no | — |
| `received_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- FK `assessment_results_organization_id_run_id_target_id_fkey`: `FOREIGN KEY (organization_id, run_id, target_id) REFERENCES assessment_runs(organization_id, id, target_id) ON DELETE RESTRICT`
- PK `assessment_results_pkey`: `PRIMARY KEY (id)`
- UNIQUE `assessment_results_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `assessment_results_organization_id_id_run_id_target_id_key`: `UNIQUE (organization_id, id, run_id, target_id)`
- UNIQUE `assessment_results_organization_id_id_target_id_key`: `UNIQUE (organization_id, id, target_id)`
- UNIQUE `assessment_results_organization_id_run_id_content_digest_key`: `UNIQUE (organization_id, run_id, content_digest)`

Indexes: `assessment_results_organization_id_id_key`, `assessment_results_organization_id_id_run_id_target_id_key`, `assessment_results_organization_id_id_target_id_key`, `assessment_results_organization_id_run_id_content_digest_key`, `assessment_results_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `vulnerability_definitions`

Purpose: Tenant-local vulnerability identity catalogue. Traceability: FR-027–032; owner DEC-03 domain coverage.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `namespace` | `text` | no | — |
| `identifier` | `text` | no | — |
| `title` | `text` | no | — |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `vulnerability_definitions_identifier_check`: `CHECK (length(btrim(identifier)) > 0)`
- CHECK `vulnerability_definitions_namespace_check`: `CHECK (length(btrim(namespace)) > 0)`
- CHECK `vulnerability_definitions_title_check`: `CHECK (length(btrim(title)) > 0)`
- FK `vulnerability_definitions_organization_id_fkey`: `FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE RESTRICT`
- PK `vulnerability_definitions_pkey`: `PRIMARY KEY (id)`
- UNIQUE `vulnerability_definitions_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `vulnerability_definitions_organization_id_namespace_identif_key`: `UNIQUE (organization_id, namespace, identifier)`

Indexes: `vulnerability_definitions_organization_id_id_key`, `vulnerability_definitions_organization_id_namespace_identif_key`, `vulnerability_definitions_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `findings`

Purpose: Normalized target/vulnerability/endpoint identity and lifecycle. Traceability: FR-027–035.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `vulnerability_definition_id` | `uuid` | no | — |
| `title` | `text` | no | — |
| `affected_endpoint` | `text` | no | — |
| `fingerprint_version` | `text` | no | — |
| `fingerprint` | `text` | no | — |
| `status` | `text` | no | — |
| `severity` | `text` | yes | — |
| `first_seen_at` | `timestamp with time zone` | no | — |
| `last_seen_at` | `timestamp with time zone` | no | — |
| `version` | `integer` | no | `1` |

Constraints:
- CHECK `findings_check`: `CHECK (last_seen_at >= first_seen_at)`
- CHECK `findings_severity_check`: `CHECK (severity = ANY (ARRAY['critical'::text, 'high'::text, 'medium'::text, 'low'::text, 'informational'::text, 'unknown'::text]))`
- CHECK `findings_status_check`: `CHECK (status = ANY (ARRAY['open'::text, 'prioritized'::text, 'assigned'::text, 'in_remediation'::text, 'pending_verification'::text, 'verified'::text, 'closed'::text, 'reopened'::text]))`
- CHECK `findings_version_check`: `CHECK (version > 0)`
- FK `findings_organization_id_target_id_fkey`: `FOREIGN KEY (organization_id, target_id) REFERENCES targets(organization_id, id) ON DELETE RESTRICT`
- FK `findings_organization_id_vulnerability_definition_id_fkey`: `FOREIGN KEY (organization_id, vulnerability_definition_id) REFERENCES vulnerability_definitions(organization_id, id) ON DELETE RESTRICT`
- PK `findings_pkey`: `PRIMARY KEY (id)`
- UNIQUE `findings_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `findings_organization_id_id_target_id_key`: `UNIQUE (organization_id, id, target_id)`
- UNIQUE `findings_organization_id_target_id_fingerprint_version_fing_key`: `UNIQUE (organization_id, target_id, fingerprint_version, fingerprint)`
- UNIQUE `findings_organization_id_target_id_vulnerability_definition_key`: `UNIQUE (organization_id, target_id, vulnerability_definition_id, affected_endpoint)`

Indexes: `findings_organization_id_id_key`, `findings_organization_id_id_target_id_key`, `findings_organization_id_target_id_fingerprint_version_fing_key`, `findings_organization_id_target_id_vulnerability_definition_key`, `findings_pkey`, `findings_tenant_severity_idx`, `findings_tenant_status_idx`.

Lifecycle/deletion/transaction: The `findings_closure_guard` trigger requires `pending_verification → verified → closed` and the latest verification at or after `last_seen_at` to be passed; it does not establish analyst permission or evidence quality. State changes are non-destructive; use a short transaction, optimistic version and matching history/audit writes. Retention duration and legal holds remain owner decisions.

### `finding_occurrences`

Purpose: Per-result observation and evidence reference. Traceability: FR-027–035,057.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `result_id` | `uuid` | no | — |
| `source_record_key` | `text` | no | — |
| `observed_at` | `timestamp with time zone` | no | — |
| `evidence_ref` | `text` | yes | — |

Constraints:
- FK `finding_occurrences_organization_id_finding_id_target_id_fkey`: `FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT`
- FK `finding_occurrences_organization_id_result_id_target_id_fkey`: `FOREIGN KEY (organization_id, result_id, target_id) REFERENCES assessment_results(organization_id, id, target_id) ON DELETE RESTRICT`
- PK `finding_occurrences_pkey`: `PRIMARY KEY (id)`
- UNIQUE `finding_occurrences_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `finding_occurrences_organization_id_result_id_source_record_key`: `UNIQUE (organization_id, result_id, source_record_key)`

Indexes: `finding_occurrences_organization_id_id_key`, `finding_occurrences_organization_id_result_id_source_record_key`, `finding_occurrences_pkey`, `occurrences_finding_idx`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `vulnerability_references`

Purpose: Additional finding-local identifiers. Traceability: FR-027–032.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `reference_type` | `text` | no | — |
| `reference_value` | `text` | no | — |

Constraints:
- FK `vulnerability_references_organization_id_finding_id_fkey`: `FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT`
- PK `vulnerability_references_pkey`: `PRIMARY KEY (id)`
- UNIQUE `vulnerability_references_organization_id_finding_id_referen_key`: `UNIQUE (organization_id, finding_id, reference_type, reference_value)`

Indexes: `vulnerability_references_organization_id_finding_id_referen_key`, `vulnerability_references_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `risk_assessments`

Purpose: Contextual risk snapshot. Traceability: FR-036–039.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `assessed_by` | `uuid` | no | — |
| `cvss_version` | `text` | yes | — |
| `cvss_vector` | `text` | yes | — |
| `cvss_score` | `numeric(3,1)` | yes | — |
| `methodology_version` | `text` | no | — |
| `assessed_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `risk_assessments_cvss_score_check`: `CHECK (cvss_score >= 0::numeric AND cvss_score <= 10::numeric)`
- FK `risk_assessments_organization_id_assessed_by_fkey`: `FOREIGN KEY (organization_id, assessed_by) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- FK `risk_assessments_organization_id_finding_id_fkey`: `FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT`
- PK `risk_assessments_pkey`: `PRIMARY KEY (id)`
- UNIQUE `risk_assessments_organization_id_id_finding_id_key`: `UNIQUE (organization_id, id, finding_id)`
- UNIQUE `risk_assessments_organization_id_id_key`: `UNIQUE (organization_id, id)`

Indexes: `risk_assessments_organization_id_id_finding_id_key`, `risk_assessments_organization_id_id_key`, `risk_assessments_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `risk_factor_values`

Purpose: Named risk input values and provenance. Traceability: FR-037–039.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `risk_assessment_id` | `uuid` | no | — |
| `factor_key` | `text` | no | — |
| `value_text` | `text` | yes | — |
| `source` | `text` | no | — |
| `observed_at` | `timestamp with time zone` | yes | — |

Constraints:
- FK `risk_factor_values_organization_id_risk_assessment_id_fkey`: `FOREIGN KEY (organization_id, risk_assessment_id) REFERENCES risk_assessments(organization_id, id) ON DELETE RESTRICT`
- PK `risk_factor_values_pkey`: `PRIMARY KEY (id)`
- UNIQUE `risk_factor_values_organization_id_risk_assessment_id_facto_key`: `UNIQUE (organization_id, risk_assessment_id, factor_key)`

Indexes: `risk_factor_values_organization_id_risk_assessment_id_facto_key`, `risk_factor_values_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `ml_models`

Purpose: Inference model version and artifact digest metadata. Traceability: FR-040–045.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `model_name` | `text` | no | — |
| `model_version` | `text` | no | — |
| `feature_schema_version` | `text` | no | — |
| `artifact_digest` | `text` | no | — |

Constraints:
- PK `ml_models_pkey`: `PRIMARY KEY (id)`
- UNIQUE `ml_models_model_name_model_version_key`: `UNIQUE (model_name, model_version)`

Indexes: `ml_models_model_name_model_version_key`, `ml_models_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `ml_predictions`

Purpose: P1–P4 remediation priority recommendation. Traceability: FR-040–045.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `risk_assessment_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `model_id` | `uuid` | no | — |
| `request_id` | `uuid` | no | — |
| `feature_snapshot` | `jsonb` | no | — |
| `predicted_priority` | `text` | no | — |
| `confidence` | `numeric(6,5)` | yes | — |
| `class_probabilities` | `jsonb` | yes | — |
| `predicted_at` | `timestamp with time zone` | no | — |

Constraints:
- CHECK `ml_predictions_confidence_check`: `CHECK (confidence >= 0::numeric AND confidence <= 1::numeric)`
- CHECK `ml_predictions_predicted_priority_check`: `CHECK (predicted_priority = ANY (ARRAY['P1'::text, 'P2'::text, 'P3'::text, 'P4'::text]))`
- FK `ml_predictions_model_id_fkey`: `FOREIGN KEY (model_id) REFERENCES ml_models(id) ON DELETE RESTRICT`
- FK `ml_predictions_organization_id_risk_assessment_id_finding__fkey`: `FOREIGN KEY (organization_id, risk_assessment_id, finding_id) REFERENCES risk_assessments(organization_id, id, finding_id) ON DELETE RESTRICT`
- PK `ml_predictions_pkey`: `PRIMARY KEY (id)`
- UNIQUE `ml_predictions_organization_id_id_finding_id_key`: `UNIQUE (organization_id, id, finding_id)`
- UNIQUE `ml_predictions_organization_id_id_key`: `UNIQUE (organization_id, id)`
- UNIQUE `ml_predictions_organization_id_request_id_key`: `UNIQUE (organization_id, request_id)`

Indexes: `ml_predictions_organization_id_id_finding_id_key`, `ml_predictions_organization_id_id_key`, `ml_predictions_organization_id_request_id_key`, `ml_predictions_pkey`, `predictions_finding_idx`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `priority_decisions`

Purpose: Independent analyst accept/override/manual decision. Traceability: FR-046–048.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `prediction_id` | `uuid` | yes | — |
| `decided_by` | `uuid` | no | — |
| `priority` | `text` | no | — |
| `reason` | `text` | no | — |
| `decided_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `priority_decisions_priority_check`: `CHECK (priority = ANY (ARRAY['P1'::text, 'P2'::text, 'P3'::text, 'P4'::text]))`
- CHECK `priority_decisions_reason_check`: `CHECK (length(btrim(reason)) > 0)`
- FK `priority_decisions_organization_id_decided_by_fkey`: `FOREIGN KEY (organization_id, decided_by) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- FK `priority_decisions_organization_id_finding_id_fkey`: `FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT`
- FK `priority_decisions_organization_id_prediction_id_finding_i_fkey`: `FOREIGN KEY (organization_id, prediction_id, finding_id) REFERENCES ml_predictions(organization_id, id, finding_id) ON DELETE RESTRICT`
- PK `priority_decisions_pkey`: `PRIMARY KEY (id)`
- UNIQUE `priority_decisions_organization_id_id_key`: `UNIQUE (organization_id, id)`

Indexes: `decisions_finding_idx`, `priority_decisions_organization_id_id_key`, `priority_decisions_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `remediation_tasks`

Purpose: Finding remediation assignment and status. Traceability: FR-049–053.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `assignee_id` | `uuid` | no | — |
| `status` | `text` | no | — |
| `due_at` | `timestamp with time zone` | yes | — |
| `version` | `integer` | no | `1` |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `remediation_tasks_status_check`: `CHECK (status = ANY (ARRAY['open'::text, 'in_progress'::text, 'submitted'::text, 'done'::text, 'reopened'::text]))`
- CHECK `remediation_tasks_version_check`: `CHECK (version > 0)`
- FK `remediation_tasks_organization_id_assignee_id_fkey`: `FOREIGN KEY (organization_id, assignee_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- FK `remediation_tasks_organization_id_finding_id_fkey`: `FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT`
- PK `remediation_tasks_pkey`: `PRIMARY KEY (id)`
- UNIQUE `remediation_tasks_organization_id_id_finding_id_key`: `UNIQUE (organization_id, id, finding_id)`
- UNIQUE `remediation_tasks_organization_id_id_key`: `UNIQUE (organization_id, id)`

Indexes: `remediation_tasks_organization_id_id_finding_id_key`, `remediation_tasks_organization_id_id_key`, `remediation_tasks_pkey`, `tasks_due_idx`.

Lifecycle/deletion/transaction: State changes are non-destructive; use a short transaction and optimistic version where available; retain dependent history. Retention duration and legal holds remain owner decisions.

### `remediation_task_assessment_runs`

Purpose: Per-task reassessment coverage assertion. Traceability: FR-054–056.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `organization_id` | `uuid` | no | — |
| `task_id` | `uuid` | no | — |
| `run_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `run_kind` | `text` | no | `'reassessment'::text` |
| `coverage_note` | `text` | no | — |
| `linked_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `remediation_task_assessment_runs_run_kind_check`: `CHECK (run_kind = 'reassessment'::text)`
- FK `remediation_task_assessment_r_organization_id_finding_id_t_fkey`: `FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT`
- FK `remediation_task_assessment_r_organization_id_run_id_targe_fkey`: `FOREIGN KEY (organization_id, run_id, target_id, run_kind) REFERENCES assessment_runs(organization_id, id, target_id, run_kind) ON DELETE RESTRICT`
- FK `remediation_task_assessment_r_organization_id_task_id_find_fkey`: `FOREIGN KEY (organization_id, task_id, finding_id) REFERENCES remediation_tasks(organization_id, id, finding_id) ON DELETE RESTRICT`
- PK `remediation_task_assessment_runs_pkey`: `PRIMARY KEY (organization_id, task_id, run_id)`
- UNIQUE `remediation_task_assessment_r_organization_id_task_id_run_i_key`: `UNIQUE (organization_id, task_id, run_id, finding_id, target_id)`

Indexes: `coverage_run_idx`, `remediation_task_assessment_r_organization_id_task_id_run_i_key`, `remediation_task_assessment_runs_pkey`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

### `remediation_updates`

Purpose: Task progress history. Traceability: FR-050–053.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `task_id` | `uuid` | no | — |
| `author_id` | `uuid` | no | — |
| `note` | `text` | no | — |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- FK `remediation_updates_organization_id_author_id_fkey`: `FOREIGN KEY (organization_id, author_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- FK `remediation_updates_organization_id_task_id_fkey`: `FOREIGN KEY (organization_id, task_id) REFERENCES remediation_tasks(organization_id, id) ON DELETE RESTRICT`
- PK `remediation_updates_pkey`: `PRIMARY KEY (id)`
- UNIQUE `remediation_updates_organization_id_id_key`: `UNIQUE (organization_id, id)`

Indexes: `remediation_updates_organization_id_id_key`, `remediation_updates_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `remediation_evidence`

Purpose: Private remediation artifact reference. Traceability: FR-052–053.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `update_id` | `uuid` | no | — |
| `artifact_ref` | `text` | no | — |
| `content_digest` | `text` | no | — |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- FK `remediation_evidence_organization_id_update_id_fkey`: `FOREIGN KEY (organization_id, update_id) REFERENCES remediation_updates(organization_id, id) ON DELETE RESTRICT`
- PK `remediation_evidence_pkey`: `PRIMARY KEY (id)`

Indexes: `remediation_evidence_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `verifications`

Purpose: Analyst outcome bound to coverage, run result and evidence. Traceability: FR-054–058.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `target_id` | `uuid` | no | — |
| `task_id` | `uuid` | no | — |
| `run_id` | `uuid` | no | — |
| `result_id` | `uuid` | no | — |
| `evidence_ref` | `text` | no | — |
| `evidence_digest` | `text` | no | — |
| `verified_by` | `uuid` | no | — |
| `outcome` | `text` | no | — |
| `rationale` | `text` | no | — |
| `verified_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `verifications_evidence_digest_check`: `CHECK (length(btrim(evidence_digest)) > 0)`
- CHECK `verifications_evidence_ref_check`: `CHECK (length(btrim(evidence_ref)) > 0)`
- CHECK `verifications_outcome_check`: `CHECK (outcome = ANY (ARRAY['passed'::text, 'failed'::text, 'inconclusive'::text]))`
- FK `verifications_organization_id_finding_id_target_id_fkey`: `FOREIGN KEY (organization_id, finding_id, target_id) REFERENCES findings(organization_id, id, target_id) ON DELETE RESTRICT`
- FK `verifications_organization_id_result_id_run_id_target_id_fkey`: `FOREIGN KEY (organization_id, result_id, run_id, target_id) REFERENCES assessment_results(organization_id, id, run_id, target_id) ON DELETE RESTRICT`
- FK `verifications_organization_id_run_id_target_id_fkey`: `FOREIGN KEY (organization_id, run_id, target_id) REFERENCES assessment_runs(organization_id, id, target_id) ON DELETE RESTRICT`
- FK `verifications_organization_id_task_id_finding_id_fkey`: `FOREIGN KEY (organization_id, task_id, finding_id) REFERENCES remediation_tasks(organization_id, id, finding_id) ON DELETE RESTRICT`
- FK `verifications_organization_id_task_id_run_id_finding_id_ta_fkey`: `FOREIGN KEY (organization_id, task_id, run_id, finding_id, target_id) REFERENCES remediation_task_assessment_runs(organization_id, task_id, run_id, finding_id, target_id) ON DELETE RESTRICT`
- FK `verifications_organization_id_verified_by_fkey`: `FOREIGN KEY (organization_id, verified_by) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- PK `verifications_pkey`: `PRIMARY KEY (id)`
- UNIQUE `verifications_organization_id_id_key`: `UNIQUE (organization_id, id)`

Indexes: `verifications_finding_idx`, `verifications_organization_id_id_key`, `verifications_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `finding_status_history`

Purpose: Finding lifecycle transition record. Traceability: FR-034–035,057–058.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `finding_id` | `uuid` | no | — |
| `actor_id` | `uuid` | no | — |
| `from_status` | `text` | yes | — |
| `to_status` | `text` | no | — |
| `reason` | `text` | yes | — |
| `created_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- FK `finding_status_history_organization_id_actor_id_fkey`: `FOREIGN KEY (organization_id, actor_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- FK `finding_status_history_organization_id_finding_id_fkey`: `FOREIGN KEY (organization_id, finding_id) REFERENCES findings(organization_id, id) ON DELETE RESTRICT`
- PK `finding_status_history_pkey`: `PRIMARY KEY (id)`

Indexes: `finding_status_history_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `audit_logs`

Purpose: Tenant audit record. Traceability: FR-062–064.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `actor_id` | `uuid` | yes | — |
| `system_actor` | `text` | yes | — |
| `action` | `text` | no | — |
| `object_type` | `text` | no | — |
| `object_id` | `uuid` | yes | — |
| `request_id` | `uuid` | yes | — |
| `outcome` | `text` | no | — |
| `occurred_at` | `timestamp with time zone` | no | `now()` |

Constraints:
- CHECK `audit_logs_check`: `CHECK ((actor_id IS NOT NULL) <> (system_actor IS NOT NULL))`
- CHECK `audit_logs_outcome_check`: `CHECK (outcome = ANY (ARRAY['success'::text, 'denied'::text, 'failure'::text]))`
- CHECK `audit_logs_system_actor_check`: `CHECK (system_actor IS NULL OR length(btrim(system_actor)) > 0)`
- FK `audit_logs_organization_id_actor_id_fkey`: `FOREIGN KEY (organization_id, actor_id) REFERENCES organization_members(organization_id, user_id) ON DELETE RESTRICT`
- FK `audit_logs_organization_id_fkey`: `FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE RESTRICT`
- PK `audit_logs_pkey`: `PRIMARY KEY (id)`

Indexes: `audit_history_idx`, `audit_logs_pkey`.

Lifecycle/deletion/transaction: Append-only trigger rejects UPDATE/DELETE; insert with related state/audit in one transaction where workflow requires it. Retention duration and legal holds remain owner decisions.

### `outbox_events`

Purpose: Transactional dispatch intent; PostgreSQL authority. Traceability: FR-023–026,049–058.

| Column | PostgreSQL type | Nullable | Default |
|---|---|---|---|
| `id` | `uuid` | no | — |
| `organization_id` | `uuid` | no | — |
| `event_type` | `text` | no | — |
| `aggregate_id` | `uuid` | no | — |
| `payload` | `jsonb` | no | — |
| `created_at` | `timestamp with time zone` | no | `now()` |
| `delivered_at` | `timestamp with time zone` | yes | — |

Constraints:
- FK `outbox_events_organization_id_fkey`: `FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE RESTRICT`
- PK `outbox_events_pkey`: `PRIMARY KEY (id)`

Indexes: `outbox_events_pkey`, `outbox_pending_idx`.

Lifecycle/deletion/transaction: No cascade deletion; changes require a tenant/actor-aware transaction and authorization when exposed by future APIs. Retention duration and legal holds remain owner decisions.

## Phase 03 delta — Goose v6–7

This section supplements the Phase 02 inventory above; the old per-table column lists remain an exact version 5 snapshot. PostgreSQL 17 catalog inspection on a fresh v7 database confirmed these added columns and tables.

| Existing table | Added columns / changed constraints | Enforcement |
|---|---|---|
| roles | organization_id UUID nullable FK organizations; description TEXT NOT NULL; system_defined BOOLEAN NOT NULL; status TEXT NOT NULL ACTIVE/ARCHIVED; global name UNIQUE replaced by system lower(name) and custom (organization_id, lower(name)) unique indexes | Scope check requires system role to have no organization and custom role to have one. v7 trigger blocks system-role INSERT/UPDATE/DELETE and custom-role DELETE/scope changes. |
| permissions | delegable BOOLEAN NOT NULL DEFAULT false | System-controlled catalogue. Only seven read keys are seeded delegable. Runtime role has SELECT only. |
| role_permissions | No column change | Trigger rejects system-role grant changes and non-delegable/archived custom grants. |
| member_roles | No column change | Trigger rejects cross-organization or archived custom role assignment. API protects self-change and last active Administrator. |
| sessions | last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now() | API enforces 30-minute idle and eight-hour absolute expiry. |
| audit_logs | details JSONB NOT NULL DEFAULT empty object | Existing append-only trigger preserves structured role-change history. |

| New table | Columns | Key constraints / indexes |
|---|---|---|
| password_resets | id UUID PK; user_id UUID FK users; token_hash TEXT; expires_at TIMESTAMPTZ; consumed_at TIMESTAMPTZ nullable; created_at TIMESTAMPTZ | token_hash UNIQUE; one-time consumption is an atomic conditional UPDATE. |
| invitations | id UUID PK; organization_id UUID FK organizations; email TEXT; role_id UUID FK roles; inviter_id UUID; token_hash TEXT; expires_at TIMESTAMPTZ; accepted_at TIMESTAMPTZ nullable; created_at TIMESTAMPTZ | Composite FK (organization_id, inviter_id) to membership; token_hash UNIQUE. API checks role ownership/status and inviter authority at acceptance. |
| auth_audit_events | id UUID PK; organization_id UUID nullable FK organizations; user_id UUID nullable FK users; action TEXT; outcome TEXT; email_digest TEXT nullable; source_digest TEXT nullable; occurred_at TIMESTAMPTZ | Append-only trigger; failure indexes on email/source digests and time; outcomes success/denied/failure. No plaintext token, password or email in failed-login audit. |

These three new tables make 34 domain tables at v7; Goose's version table is separate. Runtime role DML grants are limited to auth and role-management tables. RLS remains disabled pending a separate fully tested policy rollout.

## Phase 04 delta — Goose v8

| Table | Added columns or table definition | Constraints and use |
|---|---|---|
| `target_scopes` | `activity` (offline_import only), `status` (DRAFT/APPROVED/REVOKED; EXPIRED derived from time), `authorizing_party`, `created_by`, `approved_by/approved_at`, `revoked_by/revoked_at` | Same-organization membership FKs for actors; approved/revoked row needs evidence, authorizing party, creator, different approver and approval time. API additionally checks current validity, active membership, role and target boundary. |
| `finding_occurrences` | `source_tool`, `source_vulnerability_id`, `source_endpoint`, `source_method`, `source_location`, `original_severity`, `original_description`, `original_cvss`, `original_cve`, `original_cwe`, `source_evidence` | Original scanner fields are append-only under existing occurrence trigger. Runtime application role cannot UPDATE them. Phase 02 occurrences remain valid with nullable source fields. |
| `finding_annotations` | `id` UUID PK, `organization_id`, `finding_id`, `actor_id`, `note`, `description`, `created_at` | Tenant composite FKs to finding and member, nonempty note/description check, (tenant,finding,time) index and immutable UPDATE/DELETE trigger. Analyst interpretation is separate from scanner source. |
| `permissions` / `role_permissions` | `scope.approve` and `scope.revoke` non-delegable keys on protected Administrator system role | Migration role seeds these grants. Runtime cannot modify catalog or system grants. |

Migration v8 does not introduce asset criticality/exposure or analyst severity. Those remain Phase 05 design work. The runtime role is provisioned after migration with narrow operational table/column grants; RLS remains disabled. PostgreSQL constraints alone do not validate owner evidence or authorize a request.

## Phase 05 delta — Goose v9

| Table | Added fields / constraints | Operational rule |
|---|---|---|
| `assets` | `criticality` SMALLINT NULL, CHECK 1–5; `exposure` TEXT NOT NULL DEFAULT UNKNOWN, CHECK INTERNET/INTERNAL/ISOLATED/UNKNOWN | Legacy criticality remains NULL and exposure UNKNOWN; Analyst-only update through explicit API. |
| `asset_context_history` (new) | UUID PK; tenant/asset/actor FKs; previous/new criticality/exposure, justification, information source and timestamp | Append-only trigger; source/actor/history preserved. |
| `finding_context_evidence` (new) | UUID PK; tenant/finding/actor FKs; kind/state, source/ref, observed/verified times, CVSS version/vector/score and vector_verified | Append-only trigger; PostgreSQL checks valid kind/state/version/score shape, API checks source allowlist, vector and freshness. |
| `finding_analyst_severity` (new) | UUID PK; tenant/finding/actor FKs; INFO/LOW/MEDIUM/HIGH/CRITICAL, justification, timestamp | Append-only and separate from scanner severity. |
| `risk_assessments` | calculation_status COMPLETE/INSUFFICIENT_DATA, risk_score numeric(4,2) NULL, risk_class NULL, missing_reasons JSONB, input_snapshot JSONB | CHECK enforces score/class both present only when complete; historical trigger remains. Methodology ID stored in existing methodology_version. |
| `risk_factor_values` | normalized_value, weight, contribution numeric; optional evidence_id FK | Immutable factors and provenance snapshots. |
| `priority_decisions` | decision_type MANUAL/ACCEPT/OVERRIDE and provenance nullable for historical rows; CHECK ties manual to NULL prediction | New API records explicit type; existing historical rows are not arbitrarily relabeled. |
| `ml_predictions` | prediction_provenance REAL/MOCK nullable for historical rows | Operational reads/decisions exclude MOCK. No real model is deployed. |
| `permissions` / `role_permissions` | Non-delegable `asset.context.update`, `finding.context.update`, `finding.severity.update`, `priority.manual` seeded for system Security Analyst | Backend middleware still checks active membership, tenant and object; no Administrator/Developer/custom mutation grant. |

Runtime provisioning grants SELECT/INSERT on new immutable tables, column-limited UPDATE on asset criticality/exposure, and INSERT on predictions for the internal persistence boundary. Runtime owns no table and cannot modify historical evidence or schema. RLS remains disabled; all operational reads and writes must enforce tenant/assignment predicates in the API.

## Phase 06 additive schema (Goose v10–11, owner decision 2026-12-29)

| Relation/column | Purpose and constraints |
|---|---|
| `remediation_tasks.status` | Same authoritative column; CHECK additionally permits `under_verification`. Existing `open/in_progress/submitted/done/reopened` are preserved and map to owner logical labels. `version` is optimistic concurrency token. |
| `remediation_task_events` | Append-only assignment/status history: tenant/task/actor, event type, before/after state and assignee, reason/time. Composite tenant/member FKs. |
| `remediation_submissions` | Append-only task/tenant/submitting actor/time. Latest row identifies current work and prevents old verification reuse. Composite unique key supports coverage FK. |
| `remediation_task_assessment_runs.submission_id` | Composite FK to exact task submission, preserving historical nullable rows. New API requires non-null and complete task/run/finding/target link. Junction is append-only. |
| `reassessment_observations` | Immutable exact task/run/finding/target/submission/result binding; state REMEDIATED/PERSISTENT/INCONCLUSIVE, endpoint, method, vulnerability identifier, procedure, evidence reference/digest, limitations, actor/time. Composite FKs enforce tenant relationship shape; API checks actual adequacy. |
| `remediation_evidence` v10 fields | Existing append-only row gains nullable legacy-compatible task/actor/storage UUID/filename/type/byte size; new upload fills them. Byte size CHECK 1–10 MiB; storage ID unique. Private filesystem holds bytes and PostgreSQL holds SHA-256. |
| `verifications.submission_id/observation_id` | Nullable for historical rows; new workflow requires both. API binds latest submission to exact observation, run, result and task, and rejects contributor self-verification. |
| `permissions` | New `remediation.evidence.read` is non-delegable; only canonical Analyst/Developer grants. |

Migration 1–9 are unchanged. Runtime role has SELECT/INSERT for new append-only relations, column-limited task/finding status UPDATE, and no DDL or ownership. Retention duration and legal holds remain undecided; no delete/purge is implemented. See [Phase 06 design](../architecture/REMEDIATION_DESIGN.md).

Goose v11 additionally binds evidence to the exact update/task, observations to the exact coverage/submission, and verification to the exact observation/task/run/submission through composite tenant FKs. Historical nullable references remain valid; all new API records must populate them.
