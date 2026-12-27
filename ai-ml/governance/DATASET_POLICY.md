# Dataset Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mengatur dataset, manifest dan pemisahan penggunaan.

## Scope

Referensi, synthetic, training, validation dan independent evaluation.

## Mandatory rules

- Simpan referensi, turunan dan evaluasi independen secara terpisah dan tandai asal.
- Setiap versi memiliki dataset card, schema, provenance, split manifest, checksum, seed dan quality report.
- Kelompokkan seluruh turunan parent yang sama dalam satu split sebelum fit; evaluasi temporal hanya jika timestamps kredibel.

## Prohibited practices

- Jangan klaim data sintetis sebagai observasi autentik.
- Jangan menggunakan independent test untuk fitting atau tuning.

## Responsibilities

Data Engineer menyiapkan card; AI Engineer mengelola split; Security Analyst mereview konteks.

## Validation requirements

Periksa FK, orphan, duplikasi, point-in-time dan integritas manifest.

## Acceptance criteria

Tidak ada leakage yang diketahui dan peringatan terbuka dicatat.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Hak sumber, masa simpan dan representativitas.
