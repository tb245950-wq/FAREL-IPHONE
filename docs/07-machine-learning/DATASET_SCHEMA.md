# Dataset schema dan dictionary

**Status:** PROPOSED; **requirement:** TRACEABILITY_PENDING. **Sumber:** SYNTHETIC_DATA_ARCHITECTURE dan labeling strategy. **Tujuan/scope:** satu baris = CVE/reference + asset context + assessment timestamp. **Asumsi:** field reference bisa null karena sumber/time unavailable; **open decisions:** feature set/model policy dan enumerasi disetujui owner. **Acceptance:** every value obeys constraints, provenance/time and split gates; belum ada data.

| Field | Type / null | Origin | Constraints / arti |
|---|---|---|---|
| observation_id | UUID / no | synthetic | unik per observasi, bukan CVE |
| dataset_version, generator_version, seed | text, text, integer / no | metadata | manifest/reproducibility |
| cve_id | text / no untuk eksperimen CVE | authentic | ada pada snapshot source; jangan fabrikasi CVE |
| cve_source, source_snapshot_id, source_available_at | text, text, timestamp / no | authentic provenance | tersedia ≤ assessment_at; immutable digest di manifest |
| cwe_ids | array text / yes | authentic | hanya mapping didukung sumber; unknown null |
| cvss_version, cvss_vector, cvss_score | text, text, decimal / yes | authentic | score 0–10, vector/versi selaras; trio tidak di-random terpisah |
| epss_score, epss_date | decimal, date / yes | authentic | 0–1, date ≤ assessment date dan nilai tersedia saat keputusan |
| kev_status, kev_as_of | boolean, date / yes | authentic | true/false as-of snapshot atau null; absence bukan proof no exploitation |
| synthetic_org_id, synthetic_asset_id | UUID / no | synthetic | asset milik org, tidak berupa identitas customer |
| assessment_at | timestamp UTC / no | synthetic scenario | tidak sebelum availability data autentik yang digunakan |
| asset_criticality | integer / no | synthetic | 1–5; definisi kategori menunggu review |
| exposure | enum / no | synthetic | internet, internal, isolated, unknown |
| business_impact | enum / no | synthetic | low, medium, high, unknown; tidak disimpulkan dari CVSS |
| data_sensitivity | enum / no | synthetic | public, internal, restricted, unknown |
| security_controls | array enum / yes | synthetic | controlled catalog version dan actual simulated assumptions |
| remediation_scenario | enum / no | synthetic | planned context saja, tidak mencakup outcome masa depan |
| synthetic_assumption | boolean / no | synthetic | true untuk hubungan CVE–asset yang diasumsikan; bukan hasil scan |
| rule_label, rule_version | enum P1–P4, text / yes | generated | eksperimen, bukan ground truth; missing context → abstain/null |
| expert_label, reviewer_id, reviewed_at | enum, pseudonymous id, timestamp / yes | review | tidak digunakan sebagai input; decision blinded bila evaluasi |
| evaluation_label, adjudication_id | enum, id / yes | independently validated | set terpisah, blinded dan tidak dipakai fit/tune |
| split, group_key | enum, text / no | metadata | train/validation/test, disjoint group dan waktu; bukan fitur |

Metadata source distinct untuk tiap EPSS/KEV/CVSS source/snapshot/hash/available_at wajib dalam record terkait atau manifest keyed by snapshot; timestamps tidak boleh berasal dari current value saat historical decision. **Security:** data minimization, provenance dan pemeriksaan leakage; **business:** label rule bukan validasi risiko dunia nyata.

## Phase 3: reference-derived relational mode

Referensi `vuln_id` adalah synthetic local identifier, tidak identik dengan `cve_id`; mode reference-derived harus mengizinkan official CVE/CWE nullable, tidak mengisi lewat pemetaan arbitrer. Tabel organizations (org_id synthetic), asset_inventory (asset_id, org_id synthetic) dan vuln_summary (vuln_id, asset_id synthetic) adalah struktur dasar usulan. `vuln_summary.org_id` diekspor hanya setelah diturunkan dari asset, bukan fitur yang disintesis independen. Dataset skema observasi di atas mensyaratkan CVE hanya untuk eksperimen sumber CVE autentik; bukan syarat mode reference-derived. Assessment timestamp tidak ada pada CSV: synthetic timestamp harus diberi asal simulated dan tidak membuktikan historical point-in-time data.
