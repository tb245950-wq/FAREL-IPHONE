# Approval gates G0–G9

**Status:** PROPOSED. Gate ini belum disetujui dan bukan bukti bahwa kontrol atau fitur sudah ada.

## Purpose

Menyediakan titik keputusan dan bukti yang dapat diaudit untuk engineering ML dari akuisisi data hingga deployment.

## Scope

Dataset referensi/sintetis, eksperimen, release model, runtime dan perubahan material setelah release. Tiap gate mengizinkan hanya scope yang dinyatakan pada keputusan tersebut, bukan gate selanjutnya.

## Mandatory rules

- Tidak ada gate yang dapat dilewati diam-diam. Catat status `NOT_STARTED`, `BLOCKED`, `UNDER_REVIEW`, `APPROVED` atau `REJECTED`; catat lingkup, artefak versi/hash, reviewer, keputusan, waktu dan exception. Status kebijakan tetap PROPOSED hingga owner menyetujuinya.
- Kebutuhan resmi `TRACEABILITY_PENDING`; gate dan ID G0–G9 ini adalah identitas proses usulan, bukan ID requirement resmi.
- Jika bukti, approval, asal data atau akses yang diperlukan belum ada, tandai BLOCKED dan jangan lanjutkan pekerjaan yang bergantung padanya. Aktivitas dokumentasi dan review read-only tetap boleh dilakukan dalam otorisasi user yang berlaku.
- Approval perlu eksplisit dari role yang disebut; jika satu orang memegang beberapa role, catat setiap perannya. Owner dapat menunjuk delegasi secara eksplisit; identitas pemberi dan scope wajib tercatat.

| Gate | Aktivitas setelah approval | Artefak wajib dan bukti | Penanggung jawab / pemberi approval | Kriteria approval |
|---|---|---|---|---|
| G0 Data Acquisition | Akuisisi akses dan snapshot referensi | source inventory, izin/lisensi, classification, batas penggunaan, checksum | Data Engineer; Data Owner + Security Engineer | asal, hak, akses dan pembatasan dapat dibuktikan |
| G1 Data Audit | Audit dan pencatatan kualitas | schema, data card, PK/FK, missing, provenance dan temporal audit | Data Engineer; Data Owner + Security Analyst | gap material, scope web, representativitas dan tindakan disetujui |
| G2 Data Preparation and Split | Build dataset/split candidate | group/temporal split plan, as-of rules, transformations dan split manifest | AI Engineer; Data Owner + Security Analyst | isolation parent-child dan ketersediaan point-in-time dapat diverifikasi |
| G3 Synthetic Generation | Fit/generate experiment dalam lingkup yang disetujui | relational metadata, constraints, baseline plan, privacy dan reproducibility plan | Data Engineer; Data Owner + Security Engineer | metadata, referential integrity dan source use approved; holdout tidak di-fit |
| G4 Labeling | Membuat label eksperimen dan review | rubric version, rule baseline, sampling, reviewer blind/adjudication plan | AI Engineer + Security Analyst; Security Analyst + Owner | rule/expert/evaluation labels terpisah dan acceptance disetujui |
| G5 Feature Engineering | Membuat feature pipeline | feature contract, as-of/lineage, exclusions dan leakage tests | AI Engineer; Security Analyst + Data Owner | fitur hanya tersedia pada waktu keputusan dan transform fit train-only |
| G6 Model Training | Menjalankan eksperimen candidate, bukan production training otomatis | experiment plan, baselines, seed, split, environment, resources dan test plan | AI Engineer; Owner + Security Engineer | scope/compute/dependency dan leakage controls disetujui |
| G7 Evaluation | Menjalankan independent evaluation sesuai protocol | independent label/split, metrics, P1 recall threshold, calibration dan uncertainty plan | AI Engineer; independent reviewer + Security Analyst | holdout tidak dikompromikan dan reviewer/threshold disetujui |
| G8 Model Selection | Merekomendasikan artifact candidate | comparison, model/dataset cards, explainability, security review dan risk register | AI Engineer; Security Analyst + Owner | bukti per kelas dan tradeoff cukup; no-deploy bila tidak |
| G9 Deployment | Mempromosikan versi tertentu ke lingkungan yang disetujui | model/version/digest, provenance, contract tests, approvals, fallback, monitoring dan rollback | MLOps + Security Engineer; Owner + Security Analyst + Security Engineer | evaluasi, security, manual fallback dan rollback disetujui untuk environment spesifik |

## Prohibited practices

Jangan menafsirkan kesiapan review sebagai izin untuk generation, training atau deployment. Jangan menggunakan label rule sebagai independent ground truth, menggunakan test data untuk fit, atau menutup finding secara otomatis.

## Responsibilities

Owner memberi keputusan scope akhir; Data Owner mengesahkan hak data; AI/Data/MLOps Engineer menyusun dan menjalankan aktivitas yang diizinkan; Security Analyst mempertanggungjawabkan keputusan prioritas; Security Engineer menilai kontrol; reviewer independen memeriksa evaluation.

## Validation requirements

Audit keputusan dan artefak setiap gate, integritas version/hash, dependency antar-gate serta bukti approval. Uji fallback manual, tenant isolation dan model immutability sebelum deploy.

## Acceptance criteria

Setiap gate yang dijalankan memiliki bukti dan approval lengkap; keputusan yang belum ada tetap BLOCKED. Model production tidak dipilih tanpa independent evaluation yang memadai.

## Approval requirements

Owner dan role approver yang tertera meninjau dan menyetujui policy ini terlebih dahulu. Approval tugas saat ini hanya mencakup pembuatan dokumentasi, bukan gate G0–G9.

## Related requirements

TRACEABILITY_PENDING; Project Overview dan [requirement reconciliation](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Identitas owner dan delegasi, lokasi penyimpanan keputusan, threshold kualitas, approval eksperimen, serta treatment exception dan expiry.
