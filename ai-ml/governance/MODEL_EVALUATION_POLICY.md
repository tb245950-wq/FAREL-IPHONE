# Model Evaluation Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Menilai performa dan keterbatasan model.

## Scope

Validation, independent holdout, calibration dan subgroup.

## Mandatory rules

- Laporkan precision, recall, F1 dan confusion matrix per kelas, support, P1 recall dan accuracy tambahan.
- Evaluasi class imbalance, uncertainty, subgroup dan temporal/group generalization bila data memungkinkan.
- Ukur probabilitas/calibration terpisah pada data yang sesuai; jelaskan bila probability bukan terkalibrasi.

## Prohibited practices

- Jangan mengklaim evaluasi independen dari labels yang sekadar mengikuti rule.
- Jangan menyembunyikan kelas tanpa support atau kebocoran.

## Responsibilities

AI Engineer menghasilkan laporan; reviewer independen dan Security Analyst menilai risiko.

## Validation requirements

Periksa split, interval ketidakpastian, thresholds dan error P1.

## Acceptance criteria

Metrik dan ambang yang disetujui terpenuhi atau deployment diblokir.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Target P1 recall, calibration, subgroup dan statistical uncertainty.
