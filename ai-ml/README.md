# VulnSight AI/ML governance

**Status: PROPOSED — AI_ML_GOVERNANCE_READY_FOR_REVIEW tidak berarti approval atau izin implementasi.** Folder ini adalah struktur usulan riset dan pengelolaan model. Baca [policy index](governance/README.md), [approval gates](governance/APPROVAL_GATES.md), [responsibility matrix](governance/RESPONSIBILITY_MATRIX.md) dan [readiness](reports/IMPLEMENTATION_READINESS.md) sebelum pekerjaan AI/ML.

## Repository layout

| Path | Tujuan |
|---|---|
| `governance/` | Charter, policy, tanggung jawab dan gate yang masih PROPOSED. |
| `configs/` | YAML template nonaktif; bukan konfigurasi executable atau izin kerja. |
| `datasets/` | Cadangan manifest dan metadata data setelah izin; jangan menyalin raw data atau secret otomatis. |
| `pipelines/`, `src/` | Lokasi calon pipeline dan source riset setelah gate. |
| `experiments/`, `notebooks/` | Rencana dan hasil eksperimen yang telah diotorisasi. |
| `models/`, `evaluation/` | Metadata model card/version dan evaluation yang disetujui; artifact binary mengikuti kebijakan penyimpanan. |
| `tests/`, `reports/` | Rencana/test yang disetujui dan laporan governance. |

Sumber desain yang ada tetap otoritatif untuk konteks: [dokumen ML](../docs/07-machine-learning/ML_DATA_DESIGN.md), [audit referensi](../docs/07-machine-learning/REFERENCE_DATASET_AUDIT.md), [decision register](../docs/reviews/DESIGN_DECISION_REGISTER.md) dan [requirement reconciliation](../docs/reviews/REQUIREMENT_RECONCILIATION.md). Requirement register resmi belum ditemukan: `TRACEABILITY_PENDING`.

## Existing assets dan batas scope

`../ML-Service/asset_inventory.csv` dan `vuln_summary.csv` tetap berada pada lokasi lama dan diperlakukan read-only; tidak ada data yang disalin. `../apps/ml-service/train-model/` adalah skrip prototipe lama, bukan pipeline atau model yang divalidasi. Runtime inference tetap `../apps/ml-service/`; kontrak saat ini berbeda dari kontrak usulan dan tidak diubah oleh dokumen ini. Artifact `.pkl` yang sudah ada tidak di-load atau dipromosikan; pickle/joblib dapat mengeksekusi kode dan tidak aman dari sumber tak tepercaya.

Tidak ada dataset baru, model, pelatihan, instalasi atau deployment yang dijalankan. AI hanya memberi rekomendasi P1–P4; keputusan final berada pada Security Analyst dan manual fallback wajib tersedia dalam desain target.
