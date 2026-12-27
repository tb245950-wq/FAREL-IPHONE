# Reference dataset audit

**Status:** PROPOSED analysis; **requirement:** TRACEABILITY_PENDING. **Sumber:** workspace `ML-Service/asset_inventory.csv` dan `ML-Service/vuln_summary.csv`, baca-saja melalui Python standard library `csv`. **Tujuan:** memeriksa referensi tanpa menganggap representatif. **Asumsi:** data diperlakukan sebagai synthetic reference hingga provenance diverifikasi; **open decisions:** sumber, lisensi, izin, definisi field, scope asset dan penggunaan. **Acceptance:** owner membuktikan asal, lisensi dan definisi temporal sebelum fit/generation.

| Pemeriksaan | Asset inventory | Vulnerability summary |
|---|---:|---:|
| Record / kolom | 1.280 / 14 | 2.638 / 21 |
| SHA-256 | `67b7b7b28648b151db79b6cbbba081233c40ea9c17298a9f6c0e9f2edb22b350` | `06538cd5bc6e61e7a9b2ce8d3965a84f1bd875e7b8db7b2f8f23b34a2fbfdd22` |
| Missing (kosong, null, NA, NaN) | 0 per kolom | 0 per kolom |
| Primary key duplikat | asset_id 0 | vuln_id 0 |
| Organization unik | 8, masing-masing 160 asset | 8; count 303–363 per org |
| Foreign key / tenant | — | 0 asset_id orphan; 0 org_id berbeda dari parent asset |

Tipe diinfer dari representasi CSV, bukan schema resmi: asset_id/org_id/vuln_id adalah identifier teks; kategorikal adalah asset_type, criticality_tier, environment_type, os_family, vulnerability_class, severity_class dan exploit_maturity_final; flag bernilai 0/1; kolom score/days numerik. CSV tidak memuat metadata tipe atau null sentinel terdefinisi. Semua asset memiliki sedikitnya satu vulnerability; distribusi children per asset: 1:554, 2:345, 3:216, 4:110, 5:30, 6:21, 7:2, 8:2. Ini adalah properti sample, bukan populasi.

| Pemeriksaan numerik / semantics | Hasil aktual |
|---|---|
| cvss_base_score | 1,77–10,00; 0 di luar 0–10 |
| epss_score_final | 0,001–0,8208; 0 di luar 0–1; timestamp tidak tersedia |
| severity | critical 260, high 1.349, medium 991, low 38 |
| conventional band v3 sebagai heuristic | 5 mismatch; severity/CVSS version dan pembulatan tidak diketahui, bukan otomatis kesalahan |
| temporal score > base | 0; tidak cukup membuktikan perhitungan benar |
| CVSS base bukan satu desimal | 2.329; version/vector tak tersedia sehingga tidak dapat verifikasi score CVSS resmi |
| sla_critical ≤ sla_high ≤ sla_medium | 0 dari 1.280 melanggar; tidak memvalidasi compliance individual |
| time_to_exploit_days | −1 pada 2.435 record tepat saat exploitation_occurred_flag=0; 203 lainnya flag=1 dan nilai tidak −1. Artinya sebagai sentinel perlu konfirmasi. |
| integritas official reference | CVE, CWE, CVSS version/vector dan assessment timestamp tidak ada; `vuln_id` tidak boleh dianggap CVE. |

Asset types termasuk kategori non-web (misalnya OT/IoT), sedangkan scope project web; tanpa pemetaan asset yang dapat dipertanggungjawabkan, sample bukan representasi domain web. `mean_time_to_remediate_days`, `sla_compliance_flag`, `time_to_remediate_days`, `remediation_success_flag`, `exploitation_occurred_flag`, `time_to_exploit_days`, `_final` fields dan composite risk berisiko leakage; lihat DATA_LEAKAGE_ANALYSIS. Banyak nilai class/langka terutama `cisa_kev_flag=1` 14 dan supply-chain propagation 20; kualitas representasi dan asal indikator belum terbukti.

**Batas audit:** tidak memvalidasi distribusi terhadap dunia nyata, semua aturan SLA, source provenance, waktu observasi atau validitas CVSS resmi. Tidak ada perubahan pada CSV, tidak ada record baru dihasilkan. Hash sebagai bukti file yang diaudit; akses berdasarkan klasifikasi restricted sampai disetujui.

Git history menunjukkan commit `30e3100` bertanggal 2026-12-22 menambahkan file dengan pesan “Add synthetic vulnerability dataset”. Ini bukti klaim asal pada commit saja; source generator, lisensi, seed, aturan distribusi dan validitas data tetap belum terverifikasi.
