# Design decision register

**Tujuan:** memuat keputusan dan celah; **Scope:** CYB-09; **Status:** PROPOSED; **Sumber:** overview percakapan dan discovery; **Requirement:** TRACEABILITY_PENDING. Semua keputusan memerlukan review owner; tidak mengubah requirement resmi.

| ID | Keputusan / gap | Usulan dan konsekuensi | Status |
|---|---|---|---|
| ADR-P01 | Register resmi tidak tersedia | Semua pemetaan FR/DES/TC pending; overview percakapan bukan register. | BLOCKED |
| ADR-P02 | Penilaian finding severity vs priority | Severity, CVSS, contextual risk, model recommendation dan analyst decision disimpan terpisah; terminologi ML saat ini perlu migrasi contract kemudian. | PROPOSED |
| ADR-P03 | Identitas lintas scanner | Merge hanya identitas ekuivalen yang dapat dibuktikan; lainnya review manusia. Risiko false merge dihindari. | PROPOSED |
| ADR-P04 | Granularitas finding | Satu target + vulnerability identity + endpoint canonical; setiap observasi pada run adalah occurrence. Parameter penting dan metode normalisasi butuh persetujuan. | PROPOSED |
| ADR-P05 | Reassessment/closure | Verified berdasarkan evidence dan ruang lingkup verifikasi memadai; otoritas dan kriteria terperinci perlu disetujui. | PROPOSED |
| ADR-P06 | Multi-tenant | Composite FK organization untuk seluruh hubungan tenant; RLS defense in depth setelah evaluasi hak koneksi dan pooling. | PROPOSED |
| ADR-P07 | Retensi, privasi, legal hold | 90 hari raw, 365 hari finding history dan audit log adalah usulan prototipe saja; default jangan hapus otomatis, retensi lain dan legal hold menunggu approval. | BLOCKED |
| ADR-P08 | Artefak evidence dan laporan mentah | Private object store diusulkan sebagai logical storage; pilihan implementasi dan batas ukuran belum disetujui; DDL hanya menyimpan referensi. | PROPOSED |
| ADR-P09 | Assessment aktif | Import dulu; eksekusi aktif tetap dinonaktifkan sampai batas scope, jaringan, DNS/redirect, identitas dan approval diverifikasi. | PROPOSED |
| ADR-P10 | Antrian dan delivery | Outbox dalam PostgreSQL untuk dispatch; Redis bukan sumber kebenaran; at-least-once dengan idempotency. Worker hanya melaksanakan setelah kontrol keamanan siap. | PROPOSED |
| ADR-P11 | Risiko dan ML | Tidak menetapkan formula risiko final, model final atau ambang confidence; rule-v0 adalah eksperimen dan dataset/label perlu expert review. | BLOCKED |
| ADR-P12 | Auth dan RBAC | Usulan role dan session server-side, TTL dan policy harus ditentukan; pengguna lintas organisasi harus memilih organisasi aktif. | PROPOSED |
| ADR-P13 | Status | Status finding menyatakan lifecycle saja; normalized, risk assessed dan prediction merupakan data/kejadian bukan status paralel. | PROPOSED |
| ADR-P14 | CSV dan scan output | Provenance, lisensi, izin, sensitivitas dan risiko leakage belum diketahui; belum layak diklaim dataset training. | BLOCKED |

**Business rules/security:** keputusan eksplisit dan bisa diaudit; jangan memulai assessment tanpa otorisasi. **Asumsi:** owner akan menetapkan owner, due date dan approval setiap ADR. **Open decisions:** seluruh baris di atas. **Acceptance:** requirement register dicocokkan dan keputusan disetujui sebelum implementasi.

## Phase 2 review notes

- ADR-P03/P04: composite FK mencegah persilangan target, tetapi equivalence fingerprint dan lintas scanner tetap perlu persetujuan.
- ADR-P05/P09: ASSESSMENT_POLICY dan VERIFICATION_POLICY memberi aturan usulan; numerical rate, timeout, scope dan separation of duties belum disetujui.
- ADR-P06: FK tenant/target diuji dalam PostgreSQL sementara; RLS, membership aktif, role dan object authorization belum diterapkan.
- ADR-P07: usulan retensi tidak boleh memicu penghapusan otomatis; legal hold dan dependency mengungguli jadwal.
- ADR-P11/P14: arsitektur synthetic dan rule baseline tersedia untuk review, bukan data atau model validasi.

## Phase 3 proposed decisions — owner approval pending

| Keputusan | Evaluasi / keterbatasan | Status |
|---|---|---|
| PostgreSQL 17 target | sesuai Compose postgres:17-alpine; DDL Phase 3 belum tervalidasi pada 17 | PROPOSED |
| Junction reassessment-task; satu run banyak task | FK tenant/target/finding dan verification-link; coverage tetap review per task | PROPOSED |
| Analyst approval closure; absence scanner tidak cukup | konsisten overview dan verification policy | PROPOSED |
| Authorized targets only | sesuai overview; active execution tetap disabled sampai kontrol terbukti | PROPOSED |
| Timeout default 30 menit configurable | batas wall-clock; scope dan resource lebih ketat tetap berlaku; perlu approval owner | PROPOSED |
| Maksimum dua assessment aktif/organisasi | batas concurrency usulan, bukan dua request/detik; perlu kontrol atomik lintas worker dan pengujian; rate terpisah | PROPOSED |
| Raw 90 hari; finding history/audit 365 hari | kandidat prototipe; legal hold, histori open, referential dependency dan owner approval; tidak ada automatic purge | PROPOSED |
| RLS defense in depth; API authorization mandatory | konsisten ADR-P06; belum diimplementasi atau diuji | PROPOSED |
