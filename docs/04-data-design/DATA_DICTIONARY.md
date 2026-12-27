# Data dictionary

**Tujuan:** mendokumentasikan skema untuk review. **Scope:** seluruh tabel SQL usulan. **Status:** PROPOSED. **Sumber:** PROPOSED_SCHEMA.sql, overview dan discovery. **Requirement:** TRACEABILITY_PENDING. **Asumsi:** UUID dibuat aplikasi; UTC/TIMESTAMPTZ; delete RESTRICT; tenant global hanya organizations, users, roles, permissions, role_permissions, sessions, ml_models. **Open decisions:** ADR-P01, P05–P08, P11. **Acceptance:** setiap constraint diuji di PostgreSQL setelah approval; SQL belum dieksekusi.

Nama snake_case; `id` UUID PK; waktu `timestamptz`; semua kolom NOT NULL kecuali dinyatakan nullable; state memakai text dengan CHECK bila tersedia. Tabel append-only: observations, risk, predictions, decisions, updates, verifications, history dan audit; mutabilitas harus ditegakkan oleh privilege aplikasi/database. Nilai contoh adalah ilustrasi, bukan data nyata. Retensi dan archive belum diputuskan (ADR-P07).

| Table | Column | Type | PK | FK | Nullable | Default | Constraint | Description | Example | Sensitivity |
|---|---|---|---|---|---|---|---|---|---|
| organizations | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| organizations | name | text | no | — | no | — | — | Nilai name pada organizations | contoh | internal |
| organizations | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| users | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| users | email | text | no | — | no | — | unique atau composite unique | Nilai email pada users | contoh | restricted |
| users | password_hash | text | no | — | no | — | — | Nilai password hash pada users | contoh | secret |
| users | active | boolean | no | — | no | true | — | Nilai active pada users | true | internal |
| users | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| organization_members | organization_id | uuid | yes | organizations | no | — | — | Tenant pemilik | UUID | internal |
| organization_members | user_id | uuid | yes | users | no | — | — | Identitas pengguna | UUID | internal |
| organization_members | active | boolean | no | — | no | true | — | Nilai active pada organization_members | true | internal |
| roles | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| roles | name | text | no | — | no | — | unique atau composite unique | Nilai name pada roles | contoh | internal |
| permissions | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| permissions | name | text | no | — | no | — | unique atau composite unique | Nilai name pada permissions | contoh | internal |
| role_permissions | role_id | uuid | yes | roles | no | — | — | Nilai role id pada role_permissions | UUID | internal |
| role_permissions | permission_id | uuid | yes | permissions | no | — | — | Nilai permission id pada role_permissions | UUID | internal |
| member_roles | organization_id | uuid | yes | organization_members | no | — | — | Tenant pemilik | UUID | internal |
| member_roles | user_id | uuid | yes | organization_members | no | — | — | Identitas pengguna | UUID | internal |
| member_roles | role_id | uuid | yes | roles | no | — | — | Nilai role id pada member_roles | UUID | internal |
| sessions | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| sessions | user_id | uuid | no | users | no | — | — | Identitas pengguna | UUID | internal |
| sessions | token_hash | text | no | — | no | — | unique atau composite unique | Nilai token hash pada sessions | contoh | secret |
| sessions | expires_at | timestamptz | no | — | no | — | — | Nilai expires at pada sessions | 2026-01-01T00:00:00Z | internal |
| sessions | revoked_at | timestamptz | no | — | yes | — | — | Nilai revoked at pada sessions | 2026-01-01T00:00:00Z | internal |
| sessions | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| targets | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| targets | organization_id | uuid | no | organizations | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| targets | name | text | no | — | no | — | — | Nilai name pada targets | contoh | internal |
| targets | base_url | text | no | — | no | — | — | Nilai base url pada targets | contoh | restricted |
| targets | status | text | no | — | no | — | CHECK status IN ('draft','authorized','archived') | Status lifecycle | contoh | internal |
| targets | version | integer | no | — | no | 1 | CHECK version > 0 | Nilai version pada targets | 1 | internal |
| targets | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| target_scopes | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| target_scopes | organization_id | uuid | no | targets | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| target_scopes | target_id | uuid | no | targets | no | — | unique atau composite unique | Nilai target id pada target_scopes | UUID | internal |
| target_scopes | scope_spec | text | no | — | no | — | — | Nilai scope spec pada target_scopes | contoh | restricted |
| target_scopes | authorization_ref | text | no | — | no | — | — | Nilai authorization ref pada target_scopes | contoh | restricted |
| target_scopes | valid_from | timestamptz | no | — | no | — | — | Nilai valid from pada target_scopes | 2026-01-01T00:00:00Z | internal |
| target_scopes | valid_until | timestamptz | no | — | no | — | CHECK valid_until > valid_from | Nilai valid until pada target_scopes | 2026-01-01T00:00:00Z | internal |
| assessments | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| assessments | organization_id | uuid | no | targets,target_scopes | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| assessments | target_id | uuid | no | targets,target_scopes | no | — | unique atau composite unique | Nilai target id pada assessments | UUID | internal |
| assessments | scope_id | uuid | no | target_scopes | no | — | — | Nilai scope id pada assessments | UUID | restricted |
| assessments | status | text | no | — | no | — | CHECK status IN ('draft','active','completed','cancelled') | Status lifecycle | contoh | internal |
| assessments | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| assessment_runs | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| assessment_runs | organization_id | uuid | no | assessments | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| assessment_runs | assessment_id | uuid | no | assessments | no | — | — | Nilai assessment id pada assessment_runs | UUID | internal |
| assessment_runs | target_id | uuid | no | assessments | no | — | unique atau composite unique | Nilai target id pada assessment_runs | UUID | internal |
| assessment_runs | status | text | no | — | no | — | CHECK status IN ('queued','running','succeeded','failed','timed_out') | Status lifecycle | contoh | internal |
| assessment_runs | source_tool | text | no | — | no | — | — | Nilai source tool pada assessment_runs | contoh | internal |
| assessment_runs | source_version | text | no | — | yes | — | — | Nilai source version pada assessment_runs | contoh | internal |
| assessment_runs | started_at | timestamptz | no | — | yes | — | — | Nilai started at pada assessment_runs | 2026-01-01T00:00:00Z | internal |
| assessment_runs | finished_at | timestamptz | no | — | yes | — | — | Nilai finished at pada assessment_runs | 2026-01-01T00:00:00Z | internal |
| assessment_results | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| assessment_results | organization_id | uuid | no | assessment_runs | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| assessment_results | run_id | uuid | no | assessment_runs | no | — | unique atau composite unique | Nilai run id pada assessment_results | UUID | internal |
| assessment_results | target_id | uuid | no | assessment_runs | no | — | unique atau composite unique | Nilai target id pada assessment_results | UUID | internal |
| assessment_results | artifact_ref | text | no | — | no | — | — | Referensi objek privat | contoh | restricted |
| assessment_results | content_digest | text | no | — | no | — | unique atau composite unique | Digest konten untuk integritas/idempotensi | contoh | internal |
| assessment_results | parser_version | text | no | — | no | — | — | Nilai parser version pada assessment_results | contoh | internal |
| assessment_results | received_at | timestamptz | no | — | no | now() | — | Nilai received at pada assessment_results | 2026-01-01T00:00:00Z | internal |
| findings | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| findings | organization_id | uuid | no | targets | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| findings | target_id | uuid | no | targets | no | — | unique atau composite unique | Nilai target id pada findings | UUID | internal |
| findings | title | text | no | — | no | — | — | Nilai title pada findings | contoh | internal |
| findings | affected_endpoint | text | no | — | no | — | — | Nilai affected endpoint pada findings | contoh | restricted |
| findings | fingerprint_version | text | no | — | no | — | unique atau composite unique | Nilai fingerprint version pada findings | contoh | internal |
| findings | fingerprint | text | no | — | no | — | unique atau composite unique | Nilai fingerprint pada findings | contoh | internal |
| findings | status | text | no | — | no | — | CHECK status IN ('open','prioritized','assigned','in_remediation','pending_verification','verified','closed','reopened') | Status lifecycle | contoh | internal |
| findings | severity | text | no | — | yes | — | CHECK severity IN ('critical','high','medium','low','informational','unknown') | Nilai severity pada findings | contoh | internal |
| findings | first_seen_at | timestamptz | no | — | no | — | — | Nilai first seen at pada findings | 2026-01-01T00:00:00Z | internal |
| findings | last_seen_at | timestamptz | no | — | no | — | CHECK last_seen_at >= first_seen_at | Nilai last seen at pada findings | 2026-01-01T00:00:00Z | internal |
| findings | version | integer | no | — | no | 1 | CHECK version > 0 | Nilai version pada findings | 1 | internal |
| finding_occurrences | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| finding_occurrences | organization_id | uuid | no | findings,assessment_results | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| finding_occurrences | finding_id | uuid | no | findings | no | — | — | Nilai finding id pada finding_occurrences | UUID | internal |
| finding_occurrences | target_id | uuid | no | findings,assessment_results | no | — | — | Nilai target id pada finding_occurrences | UUID | internal |
| finding_occurrences | result_id | uuid | no | assessment_results | no | — | unique atau composite unique | Nilai result id pada finding_occurrences | UUID | internal |
| finding_occurrences | source_record_key | text | no | — | no | — | unique atau composite unique | Nilai source record key pada finding_occurrences | contoh | internal |
| finding_occurrences | observed_at | timestamptz | no | — | no | — | — | Nilai observed at pada finding_occurrences | 2026-01-01T00:00:00Z | internal |
| finding_occurrences | evidence_ref | text | no | — | yes | — | — | Nilai evidence ref pada finding_occurrences | contoh | restricted |
| vulnerability_references | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| vulnerability_references | organization_id | uuid | no | findings | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| vulnerability_references | finding_id | uuid | no | findings | no | — | unique atau composite unique | Nilai finding id pada vulnerability_references | UUID | internal |
| vulnerability_references | reference_type | text | no | — | no | — | unique atau composite unique | Nilai reference type pada vulnerability_references | contoh | internal |
| vulnerability_references | reference_value | text | no | — | no | — | unique atau composite unique | Nilai reference value pada vulnerability_references | contoh | internal |
| risk_assessments | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| risk_assessments | organization_id | uuid | no | findings,organization_members | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| risk_assessments | finding_id | uuid | no | findings | no | — | unique atau composite unique | Nilai finding id pada risk_assessments | UUID | internal |
| risk_assessments | assessed_by | uuid | no | organization_members | no | — | — | Nilai assessed by pada risk_assessments | UUID | internal |
| risk_assessments | cvss_version | text | no | — | yes | — | — | Nilai cvss version pada risk_assessments | contoh | internal |
| risk_assessments | cvss_vector | text | no | — | yes | — | — | Nilai cvss vector pada risk_assessments | contoh | internal |
| risk_assessments | cvss_score | numeric(3,1) | no | — | yes | — | CHECK cvss_score BETWEEN 0 AND 10 | Nilai cvss score pada risk_assessments | 0.5 | internal |
| risk_assessments | methodology_version | text | no | — | no | — | — | Nilai methodology version pada risk_assessments | contoh | internal |
| risk_assessments | assessed_at | timestamptz | no | — | no | now() | — | Nilai assessed at pada risk_assessments | 2026-01-01T00:00:00Z | internal |
| risk_factor_values | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| risk_factor_values | organization_id | uuid | no | risk_assessments | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| risk_factor_values | risk_assessment_id | uuid | no | risk_assessments | no | — | unique atau composite unique | Nilai risk assessment id pada risk_factor_values | UUID | internal |
| risk_factor_values | factor_key | text | no | — | no | — | unique atau composite unique | Nilai factor key pada risk_factor_values | contoh | internal |
| risk_factor_values | value_text | text | no | — | yes | — | — | Nilai value text pada risk_factor_values | contoh | internal |
| risk_factor_values | source | text | no | — | no | — | — | Nilai source pada risk_factor_values | contoh | internal |
| risk_factor_values | observed_at | timestamptz | no | — | yes | — | — | Nilai observed at pada risk_factor_values | 2026-01-01T00:00:00Z | internal |
| ml_models | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| ml_models | model_name | text | no | — | no | — | unique atau composite unique | Nilai model name pada ml_models | contoh | internal |
| ml_models | model_version | text | no | — | no | — | unique atau composite unique | Nilai model version pada ml_models | contoh | internal |
| ml_models | feature_schema_version | text | no | — | no | — | — | Nilai feature schema version pada ml_models | contoh | restricted |
| ml_models | artifact_digest | text | no | — | no | — | — | Nilai artifact digest pada ml_models | contoh | restricted |
| ml_predictions | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| ml_predictions | organization_id | uuid | no | risk_assessments | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| ml_predictions | risk_assessment_id | uuid | no | risk_assessments | no | — | — | Nilai risk assessment id pada ml_predictions | UUID | internal |
| ml_predictions | finding_id | uuid | no | risk_assessments | no | — | unique atau composite unique | Nilai finding id pada ml_predictions | UUID | internal |
| ml_predictions | model_id | uuid | no | ml_models | no | — | — | Nilai model id pada ml_predictions | UUID | internal |
| ml_predictions | request_id | uuid | no | — | no | — | unique atau composite unique | Nilai request id pada ml_predictions | UUID | internal |
| ml_predictions | feature_snapshot | jsonb | no | — | no | — | — | Nilai feature snapshot pada ml_predictions | {} | restricted |
| ml_predictions | predicted_priority | text | no | — | no | — | CHECK predicted_priority IN ('P1','P2','P3','P4') | Nilai predicted priority pada ml_predictions | contoh | internal |
| ml_predictions | confidence | numeric(6,5) | no | — | yes | — | CHECK confidence BETWEEN 0 AND 1 | Nilai confidence pada ml_predictions | 0.5 | internal |
| ml_predictions | class_probabilities | jsonb | no | — | yes | — | — | Nilai class probabilities pada ml_predictions | {} | internal |
| ml_predictions | predicted_at | timestamptz | no | — | no | — | — | Nilai predicted at pada ml_predictions | 2026-01-01T00:00:00Z | internal |
| priority_decisions | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| priority_decisions | organization_id | uuid | no | findings,ml_predictions,organization_members | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| priority_decisions | finding_id | uuid | no | findings,ml_predictions | no | — | — | Nilai finding id pada priority_decisions | UUID | internal |
| priority_decisions | prediction_id | uuid | no | ml_predictions | yes | — | — | Nilai prediction id pada priority_decisions | UUID | internal |
| priority_decisions | decided_by | uuid | no | organization_members | no | — | — | Nilai decided by pada priority_decisions | UUID | internal |
| priority_decisions | priority | text | no | — | no | — | CHECK priority IN ('P1','P2','P3','P4') | Nilai priority pada priority_decisions | contoh | internal |
| priority_decisions | reason | text | no | — | yes | — | — | Nilai reason pada priority_decisions | contoh | restricted |
| priority_decisions | decided_at | timestamptz | no | — | no | now() | — | Nilai decided at pada priority_decisions | 2026-01-01T00:00:00Z | internal |
| remediation_tasks | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| remediation_tasks | organization_id | uuid | no | findings,organization_members | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| remediation_tasks | finding_id | uuid | no | findings | no | — | unique atau composite unique | Nilai finding id pada remediation_tasks | UUID | internal |
| remediation_tasks | assignee_id | uuid | no | organization_members | no | — | — | Nilai assignee id pada remediation_tasks | UUID | internal |
| remediation_tasks | status | text | no | — | no | — | CHECK status IN ('open','in_progress','submitted','done','reopened') | Status lifecycle | contoh | internal |
| remediation_tasks | due_at | timestamptz | no | — | yes | — | — | Nilai due at pada remediation_tasks | 2026-01-01T00:00:00Z | internal |
| remediation_tasks | version | integer | no | — | no | 1 | CHECK version > 0 | Nilai version pada remediation_tasks | 1 | internal |
| remediation_tasks | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| remediation_task_assessment_runs | organization_id | uuid | yes | remediation_tasks,findings,assessment_runs | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| remediation_task_assessment_runs | task_id | uuid | yes | remediation_tasks | no | — | unique atau composite unique | Nilai task id pada remediation_task_assessment_runs | UUID | internal |
| remediation_task_assessment_runs | run_id | uuid | yes | assessment_runs | no | — | unique atau composite unique | Nilai run id pada remediation_task_assessment_runs | UUID | internal |
| remediation_task_assessment_runs | finding_id | uuid | no | remediation_tasks,findings | no | — | unique atau composite unique | Nilai finding id pada remediation_task_assessment_runs | UUID | internal |
| remediation_task_assessment_runs | target_id | uuid | no | findings,assessment_runs | no | — | unique atau composite unique | Nilai target id pada remediation_task_assessment_runs | UUID | internal |
| remediation_task_assessment_runs | coverage_note | text | no | — | no | — | — | Nilai coverage note pada remediation_task_assessment_runs | contoh | restricted |
| remediation_task_assessment_runs | linked_at | timestamptz | no | — | no | now() | — | Nilai linked at pada remediation_task_assessment_runs | 2026-01-01T00:00:00Z | internal |
| remediation_updates | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| remediation_updates | organization_id | uuid | no | remediation_tasks,organization_members | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| remediation_updates | task_id | uuid | no | remediation_tasks | no | — | — | Nilai task id pada remediation_updates | UUID | internal |
| remediation_updates | author_id | uuid | no | organization_members | no | — | — | Nilai author id pada remediation_updates | UUID | internal |
| remediation_updates | note | text | no | — | no | — | — | Nilai note pada remediation_updates | contoh | restricted |
| remediation_updates | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| remediation_evidence | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| remediation_evidence | organization_id | uuid | no | remediation_updates | no | — | — | Tenant pemilik | UUID | internal |
| remediation_evidence | update_id | uuid | no | remediation_updates | no | — | — | Nilai update id pada remediation_evidence | UUID | internal |
| remediation_evidence | artifact_ref | text | no | — | no | — | — | Referensi objek privat | contoh | restricted |
| remediation_evidence | content_digest | text | no | — | no | — | — | Digest konten untuk integritas/idempotensi | contoh | internal |
| remediation_evidence | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| verifications | id | uuid | yes | — | no | — | unique atau composite unique | Identitas record | UUID | internal |
| verifications | organization_id | uuid | no | findings,assessment_runs,remediation_tasks,remediation_task_assessment_runs,organization_members | no | — | unique atau composite unique | Tenant pemilik | UUID | internal |
| verifications | finding_id | uuid | no | findings,remediation_tasks,remediation_task_assessment_runs | no | — | — | Nilai finding id pada verifications | UUID | internal |
| verifications | target_id | uuid | no | findings,assessment_runs,remediation_task_assessment_runs | no | — | — | Nilai target id pada verifications | UUID | internal |
| verifications | task_id | uuid | no | remediation_tasks,remediation_task_assessment_runs | no | — | — | Nilai task id pada verifications | UUID | internal |
| verifications | run_id | uuid | no | assessment_runs,remediation_task_assessment_runs | no | — | — | Nilai run id pada verifications | UUID | internal |
| verifications | verified_by | uuid | no | organization_members | no | — | — | Nilai verified by pada verifications | UUID | internal |
| verifications | outcome | text | no | — | no | — | CHECK outcome IN ('passed','failed','inconclusive') | Nilai outcome pada verifications | contoh | internal |
| verifications | rationale | text | no | — | no | — | — | Nilai rationale pada verifications | contoh | restricted |
| verifications | verified_at | timestamptz | no | — | no | now() | — | Nilai verified at pada verifications | 2026-01-01T00:00:00Z | internal |
| finding_status_history | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| finding_status_history | organization_id | uuid | no | findings,organization_members | no | — | — | Tenant pemilik | UUID | internal |
| finding_status_history | finding_id | uuid | no | findings | no | — | — | Nilai finding id pada finding_status_history | UUID | internal |
| finding_status_history | actor_id | uuid | no | organization_members | no | — | — | Nilai actor id pada finding_status_history | UUID | internal |
| finding_status_history | from_status | text | no | — | yes | — | — | Nilai from status pada finding_status_history | contoh | internal |
| finding_status_history | to_status | text | no | — | no | — | — | Nilai to status pada finding_status_history | contoh | internal |
| finding_status_history | reason | text | no | — | yes | — | — | Nilai reason pada finding_status_history | contoh | restricted |
| finding_status_history | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| audit_logs | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| audit_logs | organization_id | uuid | no | organizations,organization_members | no | — | — | Tenant pemilik | UUID | internal |
| audit_logs | actor_id | uuid | no | organization_members | yes | — | — | Nilai actor id pada audit_logs | UUID | internal |
| audit_logs | action | text | no | — | no | — | — | Nilai action pada audit_logs | contoh | internal |
| audit_logs | object_type | text | no | — | no | — | — | Nilai object type pada audit_logs | contoh | internal |
| audit_logs | object_id | uuid | no | — | yes | — | — | Nilai object id pada audit_logs | UUID | internal |
| audit_logs | request_id | uuid | no | — | yes | — | — | Nilai request id pada audit_logs | UUID | internal |
| audit_logs | outcome | text | no | — | no | — | CHECK outcome IN ('success','denied','failure') | Nilai outcome pada audit_logs | contoh | internal |
| audit_logs | occurred_at | timestamptz | no | — | no | now() | — | Nilai occurred at pada audit_logs | 2026-01-01T00:00:00Z | internal |
| outbox_events | id | uuid | yes | — | no | — | — | Identitas record | UUID | internal |
| outbox_events | organization_id | uuid | no | organizations | no | — | — | Tenant pemilik | UUID | internal |
| outbox_events | event_type | text | no | — | no | — | — | Nilai event type pada outbox_events | contoh | internal |
| outbox_events | aggregate_id | uuid | no | — | no | — | — | Nilai aggregate id pada outbox_events | UUID | internal |
| outbox_events | payload | jsonb | no | — | no | — | — | Nilai payload pada outbox_events | {} | restricted |
| outbox_events | created_at | timestamptz | no | — | no | now() | — | Waktu pembuatan | 2026-01-01T00:00:00Z | internal |
| outbox_events | delivered_at | timestamptz | no | — | yes | — | — | Nilai delivered at pada outbox_events | 2026-01-01T00:00:00Z | internal |

**Business/security:** FK composite tenant dan RESTRICT pada SQL; CHECK tidak menggantikan validasi semantik. Contoh bukan nilai yang memenuhi semua enum. **Risiko:** deskripsi teknis disimpulkan dari nama kolom; definisi faktor dan aturan legal belum disetujui.
