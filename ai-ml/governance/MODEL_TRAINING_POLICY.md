# Model Training Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mendefinisikan eksperimen training yang dapat direproduksi.

## Scope

Eksperimen pasca approval gate saja.

## Mandatory rules

- Bandingkan rule baseline dan classifier kandidat Logistic Regression, Decision Tree, Random Forest dan XGBoost bila disetujui.
- Catat data/split hashes, kode, versi dependency, seed, hardware, hyperparameter dan trial; kendalikan imbalance hanya di train.
- Pisahkan preprocessing, tuning dan evaluation holdout.

## Prohibited practices

- Jangan pilih model karena asumsi atau accuracy saja.
- Jangan gunakan artefak tidak tepercaya atau melatih model final tanpa gate.

## Responsibilities

AI Engineer menjalankan eksperimen yang disetujui; Data Owner dan Security Analyst memeriksa penggunaan.

## Validation requirements

Reproduksi run dan verifikasi split, pipeline serta konfigurasi.

## Acceptance criteria

Experiment log dan data/model cards tersedia.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Batas compute, search space, package XGBoost dan approval eksperimen.
