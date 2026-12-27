# Explainable Ai Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Menjelaskan rekomendasi dan batas interpretasi.

## Scope

Fitur, penjelasan lokal/global dan validasi analyst.

## Mandatory rules

- Pertimbangkan SHAP setelah model dan dependencies disetujui, validasi terhadap pipeline dan background data representatif.
- Sampaikan feature contribution, data missing, uncertainty, versi dan batasan kepada analyst sesuai akses.
- Bandingkan interpretasi dengan domain expert dan dokumentasikan ketidakstabilan.

## Prohibited practices

- Jangan mengklaim SHAP membuktikan causal relationship atau model benar.
- Jangan membocorkan detail tenant lain, rahasia atau informasi sensitif melalui explanation.

## Responsibilities

AI Engineer menyiapkan penjelasan; Security Analyst memeriksa kegunaan; Security Engineer memeriksa privasi.

## Validation requirements

Uji kesesuaian feature ordering, stability dan batas akses.

## Acceptance criteria

Explanation card dan batasan disetujui jika fitur explanation digunakan.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Metode SHAP, biaya komputasi dan format UI.
