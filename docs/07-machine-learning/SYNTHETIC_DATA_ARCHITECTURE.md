# Hybrid synthetic vulnerability dataset architecture

**Status:** PROPOSED; **requirement:** TRACEABILITY_PENDING. **Tujuan:** rencana eksperimen hingga 100.000 observasi, bukan dataset final atau model production. **Scope:** referensi autentik + konteks sintetis untuk prioritisasi. **Sumber:** Project Overview dan referensi resmi di bawah. **Asumsi:** izin penggunaan sumber, kelayakan distribusi dan snapshot point-in-time harus diverifikasi sebelum acquisition. **Open decisions:** ADR-P11, P14 dan sampling/label budget. **Acceptance:** manifest, point-in-time provenance, validasi constraint dan evaluasi independen lulus setelah owner setujui; belum ada data yang dihasilkan.

Observasi = (vulnerability reference, synthetic asset context, assessment timestamp). `observation_id` bukan CVE baru; banyak konteks untuk satu CVE diizinkan namun tidak dianggap observasi independen. 100.000 adalah target eksperimen, bukan klaim cakupan, prevalensi, representativitas atau kualitas; biaya data/label dan jumlah final tergantung izin dan review. Tidak semua finding web memiliki CVE; analisis external validity wajib.

## Sumber referensi dan akuisisi

| Sumber autentik | Data dan pembatasan |
|---|---|
| [NVD CVE API](https://nvd.nist.gov/developers/vulnerabilities) | CVE enrichment dan CVSS yang tersedia; pagination, quota, modified time, version/source; simpan snapshot/hash dan ketentuan. Missing enrichment ≠ nol. |
| [CVE Program](https://www.cve.org/Downloads) | Rekaman CVE resmi dan snapshot rilis; CVE record tidak dimodifikasi lalu diklaim resmi. |
| [MITRE CWE](https://cwe.mitre.org/data/downloads.html) | Taksonomi dan versi; CVE↔CWE hanya bila sumber mendukung, multiple/unknown tetap ditandai. |
| [FIRST CVSS](https://www.first.org/cvss/specification-document) | Spesifikasi vector/score per versi; gunakan pasangan source yang autentik atau kalkulasi tervalidasi terhadap vector resmi, jangan random secara independen. |
| [FIRST EPSS](https://www.first.org/epss/data.html) | Nilai harian point-in-time; bulk memakai data CSV yang disediakan, bukan API lookup; pastikan tanggal/model release dan availability. |
| [CISA KEV](https://www.cisa.gov/known-exploited-vulnerabilities-catalog) | Snapshot katalog dan tanggal masuk; setelah tanggal assessment tidak boleh bocor ke fitur historis; tidak ada dalam snapshot bukan bukti tidak dieksploitasi. |

Simpan source URL, source name, license/terms, timestamp tersedia dan diambil, release/version, digest, schema, as-of policy dan input manifest. Apabila snapshot point-in-time tidak tersedia, jangan gunakan current enrichment sebagai nilai historis; tandai unknown atau keluarkan sampel. Audit perubahan CVE dan skor sejak tanggal keputusan; API versi dokumentasi bukan versi EPSS model. Tidak menambah CVE palsu. Referensi eksternal mungkin berubah; cek terms/keamanan saat acquisition yang disetujui.

## Pipeline baseline

1. Ingest versi referensi yang diizinkan ke staging private; validasi schema, identity dan available_at ≤ assessment_at serta sumber/kredibilitas. Reconcile conflict NVD vs CVE dengan aturan provenance, jangan menimpa diam-diam.
2. `constraint-based` generator sederhana menghasilkan organisasi fiktif, aset, exposure, criticality, business impact, data sensitivity, controls dan remediation scenario dengan seed, parameter dan distribusi yang dinyatakan. Hubungan tak masuk akal ditolak (contoh criticality di luar 1–5, timestamp di masa depan, asset tidak milik org, evidence outcome setelah assessment). Belum mengklaim distribusi menyerupai dunia nyata.
3. Join snapshot CVE/CWE/CVSS/EPSS/KEV berdasarkan as-of; simpan authentic vs synthetic per field, unknown eksplisit; satu CVE dipadukan dengan banyak konteks hanya sesuai constraint dan sampling manifest. Tidak membuat hubungan produk/asset yang tidak didukung tanpa label `synthetic_assumption`.
4. Rule label dipisahkan dan berversi; review independen menghasilkan label lain. Simpan manifest generator version, seed, target, actual count, source snapshots, constraints, label rubric, split assignments, git revision, access policy dan checksums. Parquet via PyArrow opsional bila disetujui; CSV/manifest cukup untuk prototipe.
5. Quality gate: referential/provenance validity, vector/score consistency, time leakage, range, missingness, duplicates, distribution by subgroup, rare P1 coverage, contradictory context, actual vs target count, review sampling dan reproducibility. Quality gates dan failure thresholds perlu disepakati sebelum produksi.

## Split dan leakage

Tetapkan temporal cutoff sebelum generate/sampling; pemilihan CVE/asset group disjoint antarsplit dengan purge group berulang, dan tunjukkan berapa yang dikeluarkan. Data dari CVE sama, duplikasi occurrence dan synthetic sibling tidak boleh berpindah ke split lain. Evaluasi tambahan holdout keluarga CWE/asset/org dan waktu untuk generalization; hasil per split dilaporkan. Features harus tersedia pada `assessment_at`: tidak boleh hasil remediation, time-to-fix, label reviewer yang dibuat kemudian, atau KEV/EPSS/CVSS enrichment masa depan. Synthesizer hanya fit pada data training yang representative dan izin; tidak fit pada validation/test. Independently labeled holdout dari ahli tanpa mengetahui rule/model predictions tidak boleh disintesis semata dari rule outputs.

**Security/privacy:** fictitious context, tidak memasukkan informasi target nyata atau secret; cek risiko disclosure jika memfit data nyata. **Business:** synthetic association bukan klaim CVE berlaku pada aset tertentu, dan tidak menjadi bukti model siap production.
