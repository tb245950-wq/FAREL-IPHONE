# Model Deployment Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mengatur promosi inference yang aman.

## Scope

Artifact release, API/ML contract, monitoring dan rollback.

## Mandatory rules

- Deployment memerlukan approval G9, evaluasi, signed-off model card, compatibility dan rollback plan.
- Hanya trusted artifact dengan provenance dan checksum tervalidasi; service least privilege.
- Go API memanggil ML; failure/invalid response menjaga manual prioritization.

## Prohibited practices

- Jangan deserialize pickle/joblib dari sumber tak tepercaya; checksum saja tidak membuktikan asal terpercaya.
- Jangan deploy model tanpa approval atau mengizinkan frontend langsung ke ML.

## Responsibilities

MLOps Engineer merencanakan release; Security Engineer memeriksa artifact; Owner menyetujui deployment.

## Validation requirements

Uji contract, readiness, timeout, fallback, authorization, monitoring dan rollback.

## Acceptance criteria

Change record, security sign-off dan rencana rollback disetujui.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Registry, provenance signing, monitoring dan SLO.
