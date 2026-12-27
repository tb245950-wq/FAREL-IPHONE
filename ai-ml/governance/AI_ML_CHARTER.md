# Ai Ml Charter

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mengatur tujuan dan batas keputusan ML.

## Scope

Seluruh siklus data, eksperimen, inference dan review.

## Mandatory rules

- Prioritas P1–P4 hanya rekomendasi; Security Analyst membuat keputusan akhir.
- Pisahkan severity, CVSS, contextual risk, recommendation dan approved priority.
- Lacak provenance, model version, keputusan dan batasan; API Go menjadi orchestrator.

## Prohibited practices

- Jangan otomatis menutup finding atau melakukan remediation.
- Jangan menganggap status usulan sebagai persetujuan.

## Responsibilities

Owner menyetujui scope; AI Engineer menyusun artefak; Security Analyst memvalidasi hasil.

## Validation requirements

Review rancangan terhadap workflow dan traceability yang tersedia.

## Acceptance criteria

Objective, boundaries, stakeholders dan sign-off tercatat.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Makna priority dan requirement resmi.
