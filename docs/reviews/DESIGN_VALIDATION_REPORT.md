> Phase 2 snapshot. For the revised Phase 3 schema and tests see [POSTGRESQL_17_VALIDATION_REPORT](POSTGRESQL_17_VALIDATION_REPORT.md), [MERMAID_VALIDATION_REPORT](MERMAID_VALIDATION_REPORT.md) and [DESIGN_FINALIZATION_REPORT](DESIGN_FINALIZATION_REPORT.md).

# Design validation report — Phase 2

**Tujuan/scope:** mencatat bukti validasi desain dan ketidakpastian. **Status:** PROPOSED, DESIGN_REQUIRES_REVISION. **Requirement:** TRACEABILITY_PENDING. **Sumber:** PostgreSQL 18.7 local disposable, source docs/SQL, tests dalam `evidence/POSTGRES_CONSTRAINT_TEST.sql`. **Asumsi:** PostgreSQL 18 bukan versi Compose PostgreSQL 17; data fixture sintetis saja. **Open decisions:** ADR-P01–P14. **Acceptance:** approval dan seluruh pengujian tersisa harus dilengkapi.

| Pemeriksaan | Evidence / hasil | Status |
|---|---|---|
| DDL syntax | `psql -X -v ON_ERROR_STOP=1` pada cluster baru di `/tmp`, Unix socket, network TCP disabled; 28 CREATE TABLE dan 8 CREATE INDEX berhasil pada PostgreSQL 18.7 | PASS terbatas — PostgreSQL 17 belum diuji |
| Cross-tenant dan cross-target | Test script fixture dalam BEGIN/ROLLBACK, DBT-01–09 semua menghasilkan foreign_key_violation yang diharapkan | PASS terbatas pada kasus yang diuji |
| Manual dan idempotency | DBT-11 NULL prediction diterima; DBT-13 duplikat source record ditolak dengan unique_violation | PASS terbatas |
| Transaksi test | output BEGIN, DO, ROLLBACK; cluster dihentikan setelah test | PASS; app DB/container tidak digunakan |
| Relasi logis target/run | composite FK sudah valid terhadap DDL; run untuk verification pada target sama tetapi task berbeda belum dijamin DB | OPEN — validasi API diperlukan, DBT-10 belum diuji |
| Role, active membership, RLS, session/IDOR | service/RLS belum diimplementasikan; hanya keanggotaan cross-tenant FK diuji secara tidak langsung | NOT TESTED |
| Optimistic locking, workflow, append-only, audit, policy close | belum ada implementasi API yang diuji | NOT TESTED |
| Data dictionary / ERD | digenerasi dari struktur DDL; 28 entitas, seluruh kolom DDL tercantum pada dictionary dan seluruh target FK ditemukan melalui static text check; semantik dan optionalitas butuh review | PARTIAL |
| Mermaid | `mmdc` tidak ditemukan; tidak ada parser/renderer yang disetujui tersedia | BLOCKED / NOT TESTED |
| Data-flow balancing | manual review boundary API/ML/data dan jalur assessment; verifikasi formal belum dilakukan | PARTIAL |
| Inference contract & dataset | conceptual review; tidak ada contract test atau dataset yang dibuat | NOT TESTED |
| Requirement traceability | register resmi tidak tersedia; semua ID resmi pending | BLOCKED |
| Version-specific/performance | postgres 17, concurrent load, EXPLAIN, backups dan recovery belum diuji | NOT TESTED |

**Rincian test:** DBT-01 tenant silang; 02 scope-target; 03 run-assessment; 04 result-run; 05 occurrence-result; 06 risk-prediction; 07 prediction-decision; 08 task-finding; 09 run-finding. Output test menunjukkan masing-masing `rejected`. Hanya SQLSTATE yang ditangkap (`foreign_key_violation`/`unique_violation`), belum diuji nama constraint spesifik. Contoh positif target yang sama berhasil memasukkan fixture. Isi evidence tidak memuat data produksi. DBT-10, 12, 14–16 belum dijalankan.

Hasil ini tidak berarti tenant isolation, security atau database design telah disetujui. Pengetesan dilakukan hanya pada cluster baru yang dihentikan; tidak menyentuh database atau container aplikasi. Business/security: approval kebijakan, schema retention dan control yang tidak dicover FK tetap wajib.
