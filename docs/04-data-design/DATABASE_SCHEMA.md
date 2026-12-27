> Phase 3 update: explicit reassessment junction sekarang diusulkan dalam SQL. Pernyataan lama yang menyebut link belum ada merupakan temuan historis; lihat REASSESSMENT_VERIFICATION_DESIGN dan SEMANTIC_INTEGRITY_MATRIX.

# Database schema review

**Status:** PROPOSED / TRACEABILITY_PENDING. Dokumen ini diperbarui pada Phase 2; SQL adalah review-only, bukan migrasi. **Tujuan/scope:** tabel dan constraints PostgreSQL. **Sumber:** PROPOSED_SCHEMA.sql, SEMANTIC_INTEGRITY_MATRIX, DATABASE_SCHEMA_REVIEW. **Asumsi:** API mengisi tenant/target/finding redundan; **open decisions:** ADR-P01–P14. **Acceptance:** test aplikasi, RLS, owner approval dan policy selesai sebelum implementasi.

| Area | Tabel | Hubungan utama / sensitivitas |
|---|---|---|
| Identity | organizations, users, organization_members, roles, permissions, role_permissions, member_roles, sessions | user global; membership/roles tenant; credential hash secret |
| Assessment | targets, target_scopes, assessments, assessment_runs, assessment_results | tenant/target scope yang sama; artifact restricted |
| Finding | findings, finding_occurrences, vulnerability_references | target 1:N finding; report dan finding occurrence target sama |
| Risk/ML | risk_assessments, risk_factor_values, ml_models, ml_predictions, priority_decisions | prediction→risk→finding; optional prediction→decision pada finding sama |
| Work | remediation_tasks, remediation_updates, remediation_evidence, verifications | task→finding; verification→task/finding dan run/target |
| Governance | finding_status_history, audit_logs, outbox_events | histori tenant; append-only melalui kontrol yang masih harus diimplementasi |

Detail tipe/nullable/constraints ada di DATA_DICTIONARY dan SQL; cardinality ada pada ERD. Index kandidat untuk tenant/status/severity, assessment, decision, task due, audit dan outbox perlu benchmark. UUID bukan kontrol akses; JSONB hanya versioned feature snapshot/probabilities/event minimal. Semua FK default RESTRICT. Retensi di DATA_RETENTION_POLICY masih usulan.

**Perubahan Phase 2:** composite FK mengikat scope→assessment→run→result dan occurrence ke target yang sama; risk→prediction→decision ke finding yang sama; verification ke task/finding dan run/target. Uji PostgreSQL dan keterbatasannya di DESIGN_VALIDATION_REPORT. SQL belum menjamin bahwa run verification benar-benar reassessment untuk task tersebut ketika target sama, membership aktif/permission, status, evidence atau historian append-only. RLS belum ada di DDL. Lihat SEMANTIC_INTEGRITY_MATRIX dan DATABASE_SCHEMA_REVIEW untuk semua pengawasan aplikasi dan gap.

**Security/business:** SQL tidak membuktikan authorized assessment, user permission atau data valid secara kontekstual; keputusan manual/override membutuhkan alasan. Tidak ada SQL ini yang boleh diterapkan ke DB aplikasi tanpa approval.
