# AI/ML agent guidance

Baca `README.md`, `governance/AI_ML_CHARTER.md`, `governance/APPROVAL_GATES.md`, dan kebijakan yang relevan dengan tugas sebelum melakukan pekerjaan AI/ML. Periksa `../docs/reviews/DESIGN_DECISION_REGISTER.md`, requirement reconciliation dan desain ML sebelum mengusulkan perubahan; requirement resmi tetap TRACEABILITY_PENDING.

Kebijakan adalah PROPOSED, bukan bukti implementasi atau persetujuan. Jangan melewati gate secara diam-diam; catat keputusan dan tunggu otorisasi user/owner yang sesuai untuk aktivitas yang bergantung pada approval. Lingkup tugas governance saat ini tidak mengizinkan data generation, training atau deployment.

Simpan riset/pelatihan di `ai-ml/` bila implementasi disetujui; inference runtime tetap `../apps/ml-service/`. Jangan memindahkan atau mengubah data/kode lama diam-diam. Referensi `../ML-Service/` read-only kecuali user mengotorisasi perubahan.

Prioritas P1–P4 adalah rekomendasi; analyst memutuskan, override beralasan, prediksi tetap immutable, manual fallback wajib tersedia, feedback direview sebelum training, dan AI tidak boleh menutup finding otomatis. Jangan memalsukan CVE/CWE atau pasangan CVSS. Jangan klaim hasil, model, data provenance atau approval tanpa bukti.
