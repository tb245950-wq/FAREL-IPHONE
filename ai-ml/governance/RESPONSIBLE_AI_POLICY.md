# Responsible Ai Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mengurangi risiko ketergantungan dan ketidakadilan model.

## Scope

Data, model, manusia dan dampak operasional.

## Mandatory rules

- Kaji coverage subgroup, representativitas dan dampak false negative P1.
- Jelaskan model limitations, ketidakpastian dan jalur penolakan/review.
- Definisikan escalation dan monitoring ketika drift atau kualitas memburuk.

## Prohibited practices

- Jangan menyimpulkan synthetic data mencerminkan populasi nyata.
- Jangan menyajikan rekomendasi sebagai keputusan pasti.

## Responsibilities

Owner menetapkan risk appetite; AI Engineer melakukan analisis; Security Analyst dan Security Engineer meninjau.

## Validation requirements

Uji error per subgroup, disclosure dan failure scenarios sesuai data yang tersedia.

## Acceptance criteria

Risk assessment dan mitigasi disetujui; masalah material terbuka memblokir release.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Population/subgroups, impact thresholds dan monitoring cadence.
