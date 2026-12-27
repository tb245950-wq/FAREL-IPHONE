# Ai Security Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Melindungi data dan artifact sepanjang ML lifecycle.

## Scope

Data ingestion, training, model artifact dan service.

## Mandatory rules

- Minimalkan data sensitif, terapkan least privilege, isolated storage, authenticated service calls dan tenant checks.
- Catat lineage trusted artifact dan verifikasi integritas; perlakukan pickle/joblib sebagai input executable.
- Kontrol akses training/registry, dependency provenance dan penanganan incident.

## Prohibited practices

- Jangan deserialize artifact untrusted; jangan memuat secret atau raw evidence ke log.
- Jangan beri ML service akses langsung untuk mengubah record vulnerability.

## Responsibilities

Security Engineer memimpin threat review; AI/MLOps Engineer menerapkan dan menguji.

## Validation requirements

Uji artifact provenance, access boundaries, tampering, timeout dan audit.

## Acceptance criteria

Threat model, mitigasi dan sign-off terpenuhi sebelum release.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Key management, artifact signing, roles dan incident response.
