# Model Selection Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Memilih model hanya dari bukti perbandingan.

## Scope

Baseline, candidate dan tradeoff.

## Mandatory rules

- Bandingkan kandidat pada fitur/split/label dan metrik setara; sertakan rule baseline.
- Pertimbangkan recall P1, calibration, latency, interpretability, bias dan uncertainty.
- Rekam alasan pemilihan dan pilihan untuk tidak deploy jika bukti tidak cukup.

## Prohibited practices

- Jangan menentukan model final sebelum evaluasi independen.
- Jangan klaim model menambah nilai jika hanya meniru rule label.

## Responsibilities

AI Engineer merekomendasikan; Security Analyst dan Owner meninjau dampak.

## Validation requirements

Review experiment lineage dan potensi leakage oleh reviewer independen.

## Acceptance criteria

Selection record, model card dan persetujuan tercatat.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Bobot tradeoff dan minimum acceptable performance.
