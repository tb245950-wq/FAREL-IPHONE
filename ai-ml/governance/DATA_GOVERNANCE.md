# Data Governance

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Menetapkan kepemilikan dan kontrol siklus hidup data.

## Scope

Semua referensi, data turunan, snapshot, metadata dan backup.

## Mandatory rules

- Catat sumber, owner, lisensi, izin, klasifikasi, waktu, hash, retensi dan penggunaan.
- Terapkan least privilege, tenant isolation, enkripsi dan legal hold sesuai kebijakan yang disetujui.
- CSV referensi tetap read-only; perubahan menghasilkan dataset baru yang dilacak.

## Prohibited practices

- Jangan gunakan data tanpa izin atau memindahkan secret ke repo.
- Jangan menghapus histori dengan retensi yang belum disetujui.

## Responsibilities

Data Owner menyetujui penggunaan; Data Engineer menjaga lineage; Security Engineer meninjau akses.

## Validation requirements

Audit manifest, hak sumber, isolasi, data retention dan akses.

## Acceptance criteria

Dataset card dan kontrol akses disetujui, tanpa rahasia dalam artefak.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Kepemilikan data, izin, retensi dan legal hold.
