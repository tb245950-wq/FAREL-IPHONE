# Design finalization report — Phase 3

**Status:** PROPOSED / approval pending; **requirement:** TRACEABILITY_PENDING. **Sumber:** Phase 2, decision register, audit CSV, PostgreSQL/Mermaid reports. **Tujuan/scope:** mengkonsolidasikan system dan data design untuk review; **asumsi:** Git commit dataset menyatakan synthetic namun provenance lengkap belum tersedia. **Open decisions:** ADR-P01–P14 dan usulan Phase 3. **Acceptance:** owner approval setelah review dan bukti pengujian tersisa.

System: explicit junction menyatakan hubungan banyak task ke satu reassessment run, tenant/target/finding consistency dan verified link pada FK; relevansi, coverage, waktu, role dan analyst approval tetap tanggung jawab API. Scanner silence tidak cukup untuk close. Authorization matrix dan RLS design memisahkan defense database dari aplikasi. Timeout 30 menit, concurrency dua per tenant dan retention 90/365/365 masih PROPOSED, tanpa otomatisasi.

Database: DDL Phase 3 membuat 29 tabel pada PostgreSQL 18.7 disposable; test positive multi-task dan 5 negative junction berjalan, transaksi rollback; test sebelumnya juga berjalan. PostgreSQL 17 tidak tersedia lokal dan belum diuji. Mermaid renderer tidak tersedia dan syntax belum tervalidasi. Coverage, prediction history, concurrency dan RLS belum diuji.

Data: dua CSV dibaca tanpa modifikasi; 1.280 asset, 2.638 vulnerability, 8 organisasi, tidak ada orphan/tenant mismatch; official CVE/CWE/version/vector/timestamp tidak tersedia. Asal dan representativitas belum terbukti. Audit, leakage analysis, relational SDV design dan rule-v0 tersedia, bukan hasil pembuatan synthetic dataset/model. HMASynthesizer hanya kandidat setelah referensi/izin/representativitas dan approval memenuhi syarat; single-table baseline dan constraint baseline tetap perlu evaluasi.

Readiness terpisah: system READY_FOR_REVIEW; database REQUIRES_REVISION; authorization REQUIRES_REVISION; synthetic dataset design READY_FOR_REVIEW; labeling REQUIRES_REVISION; official traceability BLOCKED. Lihat IMPLEMENTATION_READINESS untuk alasan dan next step. **Security:** semua usulan PROPOSED; tidak ada app source/migration/DB/container yang diubah; tidak ada model atau dataset final dibuat.

Static check on Phase 3 SQL: 29 tabel, 189 kolom; seluruh kolom tercantum di dictionary dan seluruh target FK/entitas physical ERD ditemukan secara tekstual. Ini bukan validasi semantik, render Mermaid atau approval. Hash CSV setelah audit sama dengan sebelum audit.
