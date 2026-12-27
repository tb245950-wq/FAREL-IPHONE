# Sdv Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mengatur evaluasi generator relational.

## Scope

Metadata SDV dan generator kandidat.

## Mandatory rules

- Metadata usulan organizations.org_id → asset_inventory.org_id → vuln_summary.asset_id harus diuji sebelum fit.
- Turunkan org_id vulnerability dari parent asset; uji FK dan ownership, jangan fit redundant org_id.
- Evaluasi HMASynthesizer, constraint-based baseline dan Gaussian Copula; CTGAN hanya eksperimen yang dibenarkan.
- Fit hanya training split yang hak penggunaan dan representativitasnya disetujui; simpan seed, versi, config dan constraints.

## Prohibited practices

- Jangan fit SDV pada holdout atau pada referensi yang belum disetujui.
- Jangan menjanjikan exact cardinality dari scaling tanpa mengukur hasil.

## Responsibilities

Data Engineer mengimplementasi setelah approval; AI Engineer menilai kegunaan; Security Analyst menilai semantik.

## Validation requirements

Laporkan integrity, distribusi per-kolom dan gabungan, cardinality, class langka serta privacy/memorization bila relevan.

## Acceptance criteria

Generator dan baseline dibandingkan pada split setara dengan threshold yang telah disetujui.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Versi SDV, representative context dan acceptance thresholds.
