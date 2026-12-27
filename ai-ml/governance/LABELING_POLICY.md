# Labeling Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Menetapkan lineage label remediation priority.

## Scope

Rule labels, expert review dan independent evaluation.

## Mandatory rules

- Pisahkan rule-generated, expert-reviewed dan independent evaluation labels beserta rubric, reviewer dan waktu.
- Gunakan rule-v0 sebagai baseline eksperimental dan abstain ketika data wajib tidak tersedia.
- Rekam disagreement, adjudication dan sampling; evaluation reviewer dibutakan terhadap output bila memungkinkan.

## Prohibited practices

- Jangan menyamakan CVSS severity dan P1–P4.
- Jangan menyajikan label aturan sebagai ground truth tervalidasi independen.

## Responsibilities

Security Analyst memiliki keputusan risiko; AI Engineer memelihara rubrik dan versi.

## Validation requirements

Uji consensus, kelas jarang, provenance dan apakah rule menghasilkan abstain dengan benar.

## Acceptance criteria

Rubrik dan review ahli disetujui; keterbatasan label dicatat.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Rubrik akhir, reviewer, adjudication dan ukuran holdout.
