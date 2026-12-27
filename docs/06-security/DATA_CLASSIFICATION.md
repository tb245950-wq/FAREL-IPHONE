# Data classification

**Tujuan:** klasifikasi dan minimum perlindungan; **Scope:** data operasional; **Status:** PROPOSED. **Sumber:** overview, security design; **Requirement:** TRACEABILITY_PENDING. **Asumsi:** kebijakan institusi belum tersedia; **open decisions:** ADR-P07–P08. **Acceptance:** owner menyetujui kelas, akses, masa simpan dan prosedur hapus.

| Kelas | Contoh | Akses / penyimpanan |
|---|---|---|
| Public | dokumentasi yang disetujui | publikasi hanya setelah review |
| Internal | model version, konfigurasi non-secret | member berwenang, log minimal |
| Restricted | endpoint, scope, finding, risk, laporan, evidence, email | tenant/object authorization, encrypted storage/transit, private artifacts |
| Secret | credential, session token, password hash, key | secrets manager/limited service role; password hash bukan plaintext; jangan dicatat di log |

**Business/security:** dataset ekspor hanya data minimal dan telah diotorisasi; anonymization bukan jaminan. Retensi, legal hold dan backup belum diputuskan, sehingga tidak ada automatic deletion yang dijanjikan.
