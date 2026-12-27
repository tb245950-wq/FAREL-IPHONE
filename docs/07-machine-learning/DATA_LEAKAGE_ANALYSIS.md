# Data leakage analysis

**Status:** PROPOSED; **requirement:** TRACEABILITY_PENDING; **sumber:** REFERENCE_DATASET_AUDIT dan dua CSV. **Tujuan:** fitur pada waktu keputusan prioritas awal; **asumsi:** assessment timestamp dan availability belum ada sehingga tidak dapat membuktikan temporal validity. **Keputusan terbuka:** event-time definitions, akses data dan split; **acceptance:** review expert, as-of joins, group split dan leakage tests sebelum training.

| Kolom/kelompok | Penilaian awal pada prioritas awal |
|---|---|
| `time_to_remediate_days`, `remediation_success_flag`, `sla_compliance_flag` | EXCLUDE — outcome setelah remediation/penilaian SLA. |
| `time_to_exploit_days`, `exploitation_occurred_flag` | EXCLUDE — outcome dapat terjadi setelah keputusan; -1 tampak sentinel, makna belum diverifikasi. |
| `epss_score_final`, `exploit_maturity_final`, `cvss_temporal_score_final` | EXCLUDE — final + tidak ada tanggal snapshot; tidak dapat dibuktikan tersedia pada assessment. |
| `risk_score_composite` | EXCLUDE — komponen dan waktu tidak diketahui, dapat mengandung label/outcome. |
| `mean_time_to_remediate_days`, `patch_lag_days` | EXCLUDE sampai definisi dan rolling historical cutoff dibuktikan; agregat masa depan dapat bocor. |
| `false_positive_flag`, `supply_chain_propagation_flag`, `zero_day_flag` | EXCLUDE default; provenance dan waktu penentuan belum terbukti. |
| `cisa_kev_flag`, `compensating_control_flag` | kandidat hanya jika source as-of dan availability/diverifikasi; sampai itu EXCLUDE. |
| `cvss_base_score`, `severity_class`, `vulnerability_class`, asset characteristics, SLA policy | kandidat setelah definisi, version/source dan point-in-time availability dibuktikan; jangan campurkan severity dan priority. |
| `org_id`, `asset_id`, `vuln_id` | keys untuk joins/group split, bukan prediktor default; risiko memorization tenant/asset. |

Bagi referensi sebelum fit apa pun berdasarkan organisasi/aset serta grup vulnerability yang diketahui dan waktu ketika tersedia. Pastikan asset dan semua child masuk satu split; jika official vulnerability identity tak ada, tidak dapat menjamin related scenarios benar-benar terpisah: validasi generalization lintas CVE BLOCKED. Synthetic siblings dari parent/snapshot yang sama tidak boleh lintas split. Simpan split manifest terpisah, test independen tidak digunakan untuk fit/tuning/SDV fit; perhitungan scaler/imputation hanya train. Tidak ada assessment timestamp pada referensi, sehingga temporal holdout yang sah tidak dapat dinyatakan. Hindari join EPSS/KEV terbaru ke observasi historis; sumber butuh waktu availability. Train label hanya rule dari fitur eligible, expert evaluation dibutakan; outcome/label tidak masuk fitur. Tidak ada data dibagi, model dilatih atau generalisasi diuji dalam fase ini.
