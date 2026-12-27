# Data architecture

**Tujuan:** batas kepemilikan dan alur data finding-centric. **Scope:** identity, target, assessment, finding, risk, ML, remediation, governance. **Status:** PROPOSED. **Sumber:** overview dan repository discovery. **Requirement:** TRACEABILITY_PENDING. **Asumsi:** PostgreSQL otoritatif, API orchestrator. **Open decisions:** ADR-P01–P14. **Acceptance:** validasi setiap akses tenant, integritas FK, retensi dan recovery; belum diuji.

| Domain / owner | Source → consumer | Boundary dan access pattern |
|---|---|---|
| Identity dan tenant / API | user/admin → authorization | user global, membership dan roles scoped; tidak mempercayai tenant dari client. |
| Target/assessment / API | analyst/tool → finding | scope yang dapat diaudit; list target dan history run per tenant. |
| Finding / API | report/manual → risk dan remediation | finding pusat; occurrence many per finding; query tenant/status/severity. |
| Risk dan ML / API | analyst/features → analyst | snapshot immutability dan model metadata; ML tidak menulis DB. |
| Remediation/verification / API | developer/analyst → dashboard | task, update, evidence dan verification histori; query due date per tenant. |
| Governance / API | seluruh aksi → authorized auditor | audit minimal, append-only, akses terbatas, logging tanpa secret. |

PostgreSQL menyimpan data relasional dan status otoritatif. Redis hanya queue/cache/temporary, kehilangan queue dipulihkan dari transactional outbox; at-least-once berarti consumer idempotent, bukan exactly-once. Penyimpanan object privat PROPOSED untuk raw report/evidence; DB menyimpan reference dan digest, bukan public URL. Keputusan media, encryption key, retention dan lifecycle masih terbuka. Client hanya mengakses API; API memanggil ML dan menyimpan output; ML tidak mengubah record. Worker memiliki akses paling sedikit, network terisolasi, dan hanya memproses perintah assessment yang telah diotorisasi.

**Data lifecycle:** collect berdasarkan izin → validate → normalize → persist → classify/access control → review/retain → legal-hold-aware deletion sesuai policy yang belum disetujui. Histori prediksi, keputusan, updates dan verifikasi append-only; jangan menyimpan credential atau payload sensitif dalam audit/outbox. Backup terenkripsi, restore dan deletion mencakup object store dan replica; target RPO/RTO serta retention perlu keputusan. Transaction: persist keputusan + state + history + audit; task + outbox + audit dalam satu transaksi SQL. Concurrency: version untuk finding/task/target, conflict jika stale; referential integrity dan tenant composite FK ditambah validasi konteks pada service.

**Security:** encrypt transit/storage, classify data menurut `DATA_CLASSIFICATION.md`; enforce authorization dan tenant pada semua queries; validasi hubungan semantik yang tidak bisa dijamin composite FK; lihat SEMANTIC_INTEGRITY_MATRIX. **Business rules:** tidak ada formula risiko final atau training otomatis dari feedback. Retensi prototipe yang diusulkan tidak berjalan otomatis dan diatur pada DATA_RETENTION_POLICY.
