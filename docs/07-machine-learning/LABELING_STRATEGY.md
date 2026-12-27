# Labeling strategy dan rule baseline

**Status:** PROPOSED — eksperimen saja; **requirement:** TRACEABILITY_PENDING; **sumber:** [CISA SSVC Guide](https://www.cisa.gov/sites/default/files/publications/cisa-ssvc-guide%20508c.pdf), [NIST SP 800-40r4](https://csrc.nist.gov/pubs/sp/800/40/r4/final), overview dan ML_DATA_DESIGN. **Tujuan:** metodologi label yang dapat diperiksa tanpa menganggap CVSS=priority. **Scope:** P1–P4; **asumsi:** penilaian akhir analyst, reviewer butuh konteks dan kriteria. **Open decisions:** thresholds, taxonomy, disagreement/adjudication, ketersediaan expert dan evaluasi independen. **Acceptance:** rubrik disetujui dan label independen tervalidasi sebelum model dipilih.

CISA SSVC adalah decision tree yang disesuaikan stakeholder; gunakan sebagai inspirasi untuk eksploitasi dan dampak, bukan klaim bahwa P1–P4 di bawah merupakan output resmi SSVC. NIST SP 800-40r4 mendukung proses patch management dan prioritization, tidak menetapkan formula P1–P4 untuk proyek ini.

Baseline aturan eksperimen `rule-v0` (PROPOSED, bukan official ground truth; hanya untuk membandingkan model yang dilatih dari rule):
1. Bila exposure, asset criticality, business impact atau KEV unknown → abstain dan review; CVSS/EPSS tidak wajib untuk rule ini.
2. Bila KEV true dan exposure internet dan criticality ≥4 → P1.
3. Selain itu bila KEV true **atau** exposure internet dan business impact high → P2.
4. Selain itu bila criticality ≥3 **atau** business impact medium/high → P3.
5. Selain itu → P4. Jalur lebih awal menang; seluruh input harus point-in-time. Aturan eksplisit perlu review atas potensi P1 false negatives, kasus tepi dan ketidakpastian. Tidak ada klaim cutoff ini optimal atau kebijakan organisasi.

Simpan tiga label berbeda: `rule_label` + rule version/inputs; `expert_label` + reviewer, rubric, waktu, konflik/adjudikasi; `evaluation_label` dalam holdout independen, reviewer dibutakan terhadap output rule/model jika memungkinkan. Lakukan sampling stratified termasuk minority P1 dan kasus disagreement dengan bobot sampling dicatat; evaluasi antar-rater dan adjudication. Hindari reviewer melihat label rule untuk holdout independen; minta expert menilai asset context dan vulnerability evidence yang tersedia pada waktu keputusan. Tanpa ground truth independen, performa terhadap aturan hanya fidelity, bukan kualitas klinis atau operasional.

Rule baseline dan classifier dibandingkan pada holdout independen menggunakan per-class precision/recall/F1, confusion matrix, P1 recall dan dukungan kelas, interval ketidakpastian serta subgroup/time split; accuracy tambahan. Model yang dilatih hanya label rule dapat sekadar meniru rule, tidak terbukti menambah pengetahuan. Tidak ada final training atau model selection dalam fase ini. **Security:** hindari data pelanggan; kontrol akses label reviewer dan provenance. Analyst decision tidak otomatis menjadi training label.

## Phase 3 reference limitation

CSV referensi tidak memiliki business impact, exposure point-in-time terverifikasi, atau waktu KEV; rule-v0 tidak boleh diterapkan seolah lengkap. Simulated inputs harus diberi provenance dan rule harus abstain ketika unknown; output adalah label rule eksperimen, bukan validasi ahli. Expert review dan independent blinded evaluation memerlukan prosedur serta data yang disetujui. Tanpa bukti waktu dan ground truth independen, kesiapan model tetap BLOCKED.
