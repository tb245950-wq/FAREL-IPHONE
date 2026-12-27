# SDV integration design

**Status:** PROPOSED; **requirement:** TRACEABILITY_PENDING; **sumber:** synthetic architecture dan [SDV documentation](https://docs.sdv.dev/sdv/single-table-data/modeling/synthesizers). **Tujuan/scope:** menilai tools, belum instalasi atau training. **Asumsi:** baseline constraint-based didahulukan, data representative berizin dibutuhkan sebelum fit SDV. **Open decisions:** lisensi, dependensi, representativitas, privacy gates dan compute. **Acceptance:** owner menyetujui sumber, constraint dan quality metrics sebelum eksperimen.

| Tool | Evaluasi |
|---|---|
| Python/Pandas/NumPy | baseline generation, joins, constraints dan metrics; reproducible seed dan pinned versions saat implementasi disetujui. |
| Faker | opsional nama/nilai organisasi dan aset fiktif; tidak menghasilkan CVE resmi, pertimbangkan accidental match dan seed. |
| SDV Gaussian Copula | kandidat untuk tabel konteks representatif dengan pola dependensi yang dapat dipelajari; fitur kategoris/constraints dan kegagalan distribusi perlu diuji. |
| SDV CTGAN | kandidat untuk distribusi kompleks dan kategori, compute/tuning dan risiko memorization lebih besar; tidak diasumsikan unggul. |
| scikit-learn | preprocessing dan baseline evaluation setelah review; bukan bukti label benar. |
| PyArrow | kandidat penyimpanan Parquet dan schema/partition; bukan syarat baseline. |

Fit hanya data training representative dan berizin, tidak gunakan holdout; simpan metadata, configuration, seed, version, fitted artifact digest dan provenance. Bandingkan fidelity/joint distributions, constraint violations, coverage subgroup, utility dan privacy/memorization terhadap baseline; laporan harus menyatakan generalization tidak terjamin. Source CVE/CVSS autentik dijoin setelah sampling konteks dan tidak diproduksi sebagai official record oleh SDV. Jika data referensi konteks representatif tidak ada, SDV tidak digunakan; jangan fit pada 100.000 baris buatan baseline dan menyebut hasil representatif. Security: dataset synthetic masih bisa mengungkap data asli ketika model fit; evaluasi risiko sebelum sharing.

## Phase 3 relational plan

Referensi sample yang telah diaudit belum memiliki provenance/representativitas terverifikasi: penggunaan SDV untuk fit tetap menunggu owner approval. Bila bukti tersedia, evaluasi `HMASynthesizer` pada metadata relational `organizations.org_id → asset_inventory.org_id → vuln_summary.asset_id` sebagai kandidat utama. `organizations` adalah tabel unik dari ID organisasi referensi tanpa mengarang atribut. Hilangkan redundant `vuln_summary.org_id` dari data fit; sesudah generate turunkan dari parent asset, lalu validasi tenant ownership. IDs baru diberi namespace synthetic, tidak pernah official CVE/CWE. Gunakan GaussianCopulaSynthesizer sebagai baseline single-table yang dievaluasi pada kondisi sama; hubungan parent/child di baseline dibuat eksplisit dan diverifikasi, bukan random foreign key. CTGAN opsional untuk cukup data; constraint generator tetap baseline yang dapat dijelaskan.

Split reference sebelum fit dan keep seluruh keturunan org/asset pada split yang sama; data reference kecil (8 organisasi) memerlukan skema holdout dan confidence interval yang disetujui, bukan klaim generalisasi. Nilai target skala 1x,5x,10x,25x,50x berarti nominal vulnerability 2.638, 13.190, 26.380, 65.950, 131.900 jika dijalankan pada semua 2.638 record; target 100.000 bukan persis salah satu faktor dan memerlukan explicit row target, penjagaan cardinality dan actual count yang dilaporkan. SDV scaling tidak dijamin menghasilkan jumlah anak eksak. Perbandingan held-out memakai ukuran train subset yang sebenarnya, bukan total ini.

Validasi constraints CVSS/EPSS range, flag values, SLA ordering, tenant, duplicate IDs, source version/time serta hasil *conditional* severity band (versi dan rounding belum tersedia: warning, bukan koreksi diam-diam). `time_to_exploit_days=-1` perlu disepakati sentinel, bukan diperlakukan waktu negatif valid. Quality report: SDMetrics column shape/trend dan relationship cardinality per parent, missingness, range, sentinel, duplicates, group/conditional stats dan privacy/memorization; peringatan distribusi tidak mengukur validitas ilmiah. Tulis CSV dan Parquet dengan schema/manifest, seed, package version dan counts setelah approval. Tidak ada pipeline, dataset atau model yang dibuat pada phase ini.
