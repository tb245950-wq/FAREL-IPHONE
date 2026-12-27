# Model Versioning Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Menjamin lineage dan reproducibility model.

## Scope

Dataset, preprocessing, model artifacts dan schema.

## Mandatory rules

- Version dataset, feature schema, training config, code dan artifact; catat digest dan model card.
- Simpan provenance, label strategy, evaluation, approval dan kompatibilitas contract di manifest.
- Version change memicu review sesuai gate dan retain rollback artifact sesuai policy.

## Prohibited practices

- Jangan overwrite immutable prediction atau artifact release tanpa jejak.
- Jangan simpan secrets atau untrusted artifacts dalam registry.

## Responsibilities

AI Engineer memelihara manifest; platform owner mengelola storage; Security Engineer meninjau provenance.

## Validation requirements

Verifikasi hash, lineage, reproducibility dan rollback artifact.

## Acceptance criteria

Model card dan version manifest ditinjau dan dapat ditelusuri.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Registry, versioning convention dan retention.
