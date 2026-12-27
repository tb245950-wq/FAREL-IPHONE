# Data retention policy

**Status:** PROPOSED, tidak ada otomatisasi deletion yang diotorisasi. **Requirement:** TRACEABILITY_PENDING. **Sumber:** Phase 2 user proposal, overview dan ADR-P07. **Tujuan/scope:** prototipe dan dependensi histori; **asumsi:** retensi bukan izin untuk menghapus data yang wajib disimpan. **Open decisions:** owner/legal menentukan periode final, awal hitung, holds, backup dan tanggung jawab. **Acceptance:** approved policy, inventory, dry-run, legal hold dan restore/deletion tests sebelum enforcement.

| Data | Usulan default prototipe | Aturan khusus |
|---|---|---|
| Raw assessment reports | 90 hari sejak ingestion | Hanya candidate; jika dirujuk verification/evidence/legal hold, tahan atau simpan bukti minimum yang disetujui. |
| Finding/status/occurrence history | 365 hari sejak closure terakhir | Open/reopened tidak masuk timer; dependency/reopen/audit hold mencegah hilangnya trace. |
| Audit logs | 365 hari sejak event | Retensi legal/incident/traceability lebih panjang berlaku; no silent purge. |
| Remediation evidence | Belum ditentukan | setidaknya sesuai tuntutan validasi dan hold; immutable private reference sampai disposition disetujui. |
| ML predictions | Belum ditentukan | simpan dengan decision dan model lineage; jangan hapus sebelum referensi atau policy diselesaikan. |
| Analyst decisions | Belum ditentukan | independent history, pertahankan bersama finding/audit untuk traceability. |
| Model artifacts | Belum ditentukan | simpan provenance/digest dan kemampuan reproduksi sesuai policy; untrusted artifact jangan load. |
| Training datasets/manifests | Belum ditentukan | simpan hak sumber, manifest/splits dan label provenance; batas privacy dan license berlaku. |
| Backups | Belum ditentukan | tetapkan cycle, encrypted access, restore test dan mekanisme data expiry/hold dalam backup. |
| Archived organizations | Belum ditentukan | archive ≠ deletion; review legal hold, export terotorisasi, dependent records dan deletion request. |

Lifecycle usulan: klasifikasi dan waktu awal → inventory dependency/hold → dry run dan daftar owner → approval → hapus artifact private dan metadata sesuai urutan FK/keperluan → audit hasil tanpa isi sensitif → backup expiry dan review verifikasi. SQL `ON DELETE RESTRICT` melindungi relasi tetapi tidak merupakan kebijakan retensi; membuang data dapat menghilangkan bukti. Durasi 90/365/365 belum disetujui dan tidak boleh dijalankan otomatis.
