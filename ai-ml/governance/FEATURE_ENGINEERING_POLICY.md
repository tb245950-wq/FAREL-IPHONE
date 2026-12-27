# Feature Engineering Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mendefinisikan fitur yang tersedia ketika prioritas ditetapkan.

## Scope

Source feature, transforms dan inference schema.

## Mandatory rules

- Dokumentasikan source, tipe, as-of time, availability, missingness dan transformasi masing-masing fitur.
- Fit imputer, scaler, encoder dan selector hanya pada training; reuse pipeline yang sama untuk inference.
- Fitur CVSS, EPSS dan KEV memerlukan snapshot yang tersedia pada waktu keputusan.

## Prohibited practices

- Jangan masukkan waktu remediation, hasil remediation atau data pasca-keputusan.
- Jangan mengasumsikan missing sebagai aman atau 0.

## Responsibilities

AI Engineer menjaga feature registry; Security Analyst memverifikasi makna; Data Engineer menyediakan provenance.

## Validation requirements

Periksa availability dan training-serving consistency dengan data as-of.

## Acceptance criteria

Feature contract versioned dan pemeriksaan leakage disetujui.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Definisi dan sumber feature tertentu.
