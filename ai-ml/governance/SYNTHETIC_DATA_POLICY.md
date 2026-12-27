# Synthetic Data Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Menetapkan batas data sintetis vulnerability.

## Scope

Synthetic context, identifiers dan enrichment resmi.

## Mandatory rules

- Gunakan synthetic IDs ber-namespace jelas dan identifikasi seluruh field sintetis.
- Pertahankan pasangan resmi CVSS version/vector/score dan sumber autentik; rekonsiliasi dengan waktu tersedia.
- Kaji integritas tenant, skenario web, distribution, cardinality, privacy dan leakage.

## Prohibited practices

- Jangan fabrikasi identifier atau mapping CVE/CWE resmi; jangan mengisi hubungan arbitrer.
- Jangan independen menghasilkan vector dan score yang tidak kompatibel.

## Responsibilities

Data Engineer menjaga metadata; Security Analyst meninjau semantik.

## Validation requirements

Validasi range CVSS/EPSS, SLA, relasi, missingness, provenance dan quality.

## Acceptance criteria

Card membedakan observasi simulasi dari referensi autentik.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Parameter sampling, perlakuan -1 dan definisi severity.
