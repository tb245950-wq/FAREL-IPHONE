# Phase 2 design refinement report

**Status:** PROPOSED; **verdict:** DESIGN_REQUIRES_REVISION. **Requirement:** TRACEABILITY_PENDING. **Tujuan:** daftar tindak lanjut seluruh gap review Phase 1; **scope:** existing design artifacts dan Phase 2 requests. **Sumber:** discovery, prior DATABASE_SCHEMA, DESIGN_VALIDATION_REPORT dan ADR-P01–P14. **Asumsi:** pengujian isolated DB bukan bukti implementasi. **Open decisions:** lihat decision register. **Acceptance:** status terbuka ditutup dengan bukti dan owner approval.

| Temuan sebelumnya | Tindakan Phase 2 | Status |
|---|---|---|
| Requirement register/official overview tidak tersedia | cari ulang; REQUIREMENT_RECONCILIATION memuat kebutuhan provisional | OPEN — official traceability pending |
| API Go stdlib, tidak Gin/GORM; services belum terintegrasi | discovery dipertahankan; stack target tidak diubah | OPEN — implementasi bukan scope |
| ML contract saat ini severity vs priority dan metadata kurang | usulan contract tetap terpisah, incompatibility dicatat | OPEN — belum ada contract implementation |
| Scope target beda dalam tenant | composite scope-target FK | RESOLVED IN PROPOSAL; negative DBT-02 pass |
| Finding/report lintas target, verification run beda target | shared target composite FK | RESOLVED IN PROPOSAL; DBT-03–05,09 pass |
| Decision/prediction berasal finding berbeda | composite risk/finding dan prediction/finding FK | RESOLVED IN PROPOSAL; DBT-06–07 pass |
| Verification/task bukan finding sama | composite task/finding FK | RESOLVED IN PROPOSAL; DBT-08 pass; hubungan run terhadap task masih OPEN |
| Active membership, RBAC, object-level policy dan RLS | matrix/service checks/RLS design | OPEN — belum diimplementasi/diuji |
| State transition, lock dan append-only history | state/biz rules dan transaction policy dipertegas | OPEN — app enforcement belum diuji |
| CVSS/vector, probabilities, invalid response | source/contract validation ditegaskan | OPEN — parser/contract test belum ada |
| Missing context dan override/manual reason | unknown/abstain, manual fallback dan reason dijelaskan | OPEN — service check belum diuji |
| Coverage/evidence dan close | policy scanner omission tidak cukup; analyst approval | OPEN — acceptance policy dan implementasi |
| Observation chronology, ambiguity/collision dan fingerprint migration | tidak auto-merge; review dan versioning dinyatakan | OPEN — mekanisme adjudication/migration perlu desain detail |
| Quarantine dan retry/dead-letter | policy karantina, timeout dan idempotency; tabel khusus belum dipilih | OPEN — implementasi storage/recovery |
| Password reset dan session scope | kebutuhan direkonsiliasi | OPEN — token expiry/delivery design |
| Factor registry dan methodology version | dataset schema/aturan unknown | OPEN — katalog/versions belum disetujui |
| Evidence object store, validation, malware scanning, chain of custody | policy akses dan retensi | OPEN — storage/limits, scan dan bukti wajib |
| DDL dan FK belum dieksekusi | PostgreSQL 18.7 temporary, DDL + tests dengan rollback | RESOLVED SEBAGAI VALIDASI TERBATAS; PostgreSQL 17 production target belum diuji |
| Diagram Mermaid belum dirender/formal DFD balance | static review; tooling unavailable | OPEN — syntax/render/balancing not tested |
| Data dictionary nama terhitung, semantik tak diperiksa | regenerasi dari SQL; definisi rinci belum semua disahkan | OPEN — stakeholder review diperlukan |
| Risk formula, label, dataset provenance dan model | synthetic architecture/rule-v0, sources & leakage | OPEN — sumber, ground truth dan evaluasi independen belum tervalidasi |
| Retention, legal hold, backup, restore | proposed 90/365/365 dan policy terpisah; no automatic deletion | OPEN — approval dan restore/deletion tests |
| Performance indexes/dashboard | kandidat index ditahan | OPEN — workload/EXPLAIN/SLO |
| History/event retention dan queue consistency | outbox/idempotency design tetap | OPEN — recovery, duplicate dan event integrity tests |
| Existing changes dan baseline | tidak menyentuh source, credentials atau container | PRESERVED |

**Business/security:** seluruh status resolved hanya untuk desain atau DB uji yang disebut, bukan acceptance requirement. Kebijakan dan role actor tetap PROPOSED. Design changes tidak mengimplikasikan aplikasi sudah berfungsi.
