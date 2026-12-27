# Human In The Loop Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Menjaga kewenangan keputusan pada Security Analyst.

## Scope

Rekomendasi, override, manual priority dan feedback.

## Mandatory rules

- Security Analyst berwenang memutuskan P1–P4; override dan keputusan manual disertai alasan.
- Simpan prediction immutable terpisah dari keputusan, waktu, model version dan actor.
- Fallback manual tersedia saat ML unavailable/invalid; feedback ditinjau sebelum masuk dataset.

## Prohibited practices

- AI tidak boleh otomatis menutup finding, menetapkan keputusan final, atau menghapus prediksi.
- Jangan otomatis menganggap feedback analyst sebagai label tervalidasi.

## Responsibilities

Security Analyst memutuskan; API menyimpan audit; AI Engineer menganalisis feedback yang disetujui.

## Validation requirements

Uji model unavailable, override, immutability, audit dan cross-tenant access.

## Acceptance criteria

Proses manual dan riwayat keputusan terbukti serta disetujui.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Scope alasan wajib dan otoritas analyst per tenant.
