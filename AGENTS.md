# Repository agent guidance

VulnSight adalah finding-centric vulnerability management. Pertahankan perubahan pengguna dan ikuti instruksi yang lebih spesifik di subdirektori. Baca dokumen terkait sebelum mengubah desain atau implementasi.

Untuk pekerjaan AI/ML, baca `ai-ml/AGENTS.md`, kebijakan di `ai-ml/governance/` yang relevan, dan keputusan/traceability di `docs/reviews/`. Kebijakan AI/ML tersebut berstatus PROPOSED dan belum membuktikan kontrol telah diterapkan; aturan gate di sana tidak memberikan otorisasi implisit untuk generation, training, deployment atau perubahan data. Ikuti scope dan approval user yang berlaku.

Jaga pemisahan rekomendasi ML dan keputusan Security Analyst; jangan klaim requirement, hasil test atau persetujuan tanpa bukti. Jangan akses atau membocorkan secret. Jangan merusak data, histori atau perubahan yang sudah ada.
