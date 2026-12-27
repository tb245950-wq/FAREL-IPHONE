# Security data design

**Tujuan:** threat dan kontrol untuk data dan assessment; **Scope:** API, worker, data store dan artifact; **Status:** PROPOSED. **Sumber:** overview, decision register, DATA_ARCHITECTURE. **Requirement:** TRACEABILITY_PENDING; NEED-05–06 provisional. **Asumsi:** semua akses melewati API dan identitas terverifikasi. **Open decisions:** ADR-P07–P12. **Acceptance:** threat model, penetration test terotorisasi, tenant isolation dan restore test sebelum rilis; belum dilakukan.

| Threat | Mitigasi yang diusulkan | Verifikasi usulan |
|---|---|---|
| Credential compromise | Argon2id atau password hash yang disetujui, unique salt, rate limit; jangan log password; reset token single-use pendek | auth abuse dan reset tests |
| Session theft/fixation | random session token; server simpan hash; Secure/HttpOnly/SameSite cookie, CSRF protection, expiry, rotation/revoke | session/CSRF tests |
| Cross-tenant/IDOR | membership aktif, permission dan object check pada setiap request; tenant composite FK; evaluate RLS defense-in-depth dengan koneksi pool | cross-tenant read/write/FK tests |
| SQL injection | GORM/parameterized query, allowlist sort/filter, least-privileged DB roles | input testing dan review query |
| Report dan evidence berbahaya | ukuran/tipe dibatasi, parsing isolated, private storage, akses terotorisasi, malware scanning bila tersedia | malicious fixture dan access tests |
| SSRF dan assessment tidak sah | bukti otorisasi serta scope/window, deny-by-default egress, cek DNS/IP termasuk rebinding dan redirect di setiap hop, blok metadata/loopback/private kecuali sandbox khusus, waktu dan limit resource | isolation dan scope tests di lab terotorisasi |
| Model artifact berbahaya | artifact trusted, provenance dan integrity pin; no untrusted pickle/joblib; model service least privilege | artifact provenance review |
| Audit tampering/leak | append-only privileges, minimal metadata, restricted viewer, no tokens/raw evidence; centralized immutable backup jika tersedia | audit tests dan log review |
| Queue replay/partial failure | transactional outbox, event id, idempotent consumer dan retry bounded | duplicate/recovery tests |
| Data loss | encrypted backups, isolated access, recovery rehearsal, lifecycle/legal hold sebelum deletion | restore test, RPO/RTO disepakati |

Application-level tenant checks wajib; RLS bukan pengganti. Dengan RLS, set tenant menggunakan transaction-local context yang aman setelah autentikasi, role non-owner tanpa BYPASSRLS, `FORCE ROW LEVEL SECURITY` bila sesuai, reset pool dan policy eksplisit worker/admin; uji koneksi reused dan query semua tabel. Composite tenant FK tidak membuktikan bahwa entitas berbeda milik target/finding yang sama; gap DATABASE_SCHEMA harus ditutup. Desain egress mengizinkan target private hanya melalui allowlist eksplisit di sandbox terisolasi. Nuclei/ZAP tidak mendapat akses bebas ke internet.

**Business rules:** ML tidak menentukan keputusan; verification dan history tidak boleh diam-diam diubah. **Retention/deletion:** pending legal policy, termasuk backup/object store; credential dan log dibatasi. Tiada kontrol ini diklaim sudah diimplementasikan.
