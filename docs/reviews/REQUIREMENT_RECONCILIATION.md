# Requirement reconciliation

**Status:** PROPOSED; **Official traceability:** TRACEABILITY_PENDING. **Tujuan:** merangkum kebutuhan sementara dari Project Overview yang diberikan di percakapan; **scope:** semua domain Phase 2. Register resmi tidak ditemukan melalui pencarian repository; contoh FR-001, FR-002, FR-007, FR-013 dan FR-016 pada overview dinyatakan contoh, tidak ditetapkan sebagai ID resmi. NEED-01–08 dan PROB-01–04 hanya direproduksi sebagai rujukan overview yang belum diverifikasi. **Assumsi:** tidak ada perubahan requirement resmi. **Owner decisions:** ADR-P01; prioritas MoSCoW, test dan acceptance perlu konfirmasi. **Acceptance:** cocokkan setiap baris dengan register resmi dan simpan link versi/evidence sebelum menyatakan coverage.

| Kebutuhan sementara (bukan ID resmi) | Rujukan overview | Celah / konfirmasi |
|---|---|---|
| Account, password recovery, authentication | NEED-05 | TTL, reset, delivery, session revocation dan roles |
| Organization membership, role, permission dan tenant isolation | NEED-06 | tenant lifecycle, role scopes dan administrator boundaries |
| Target dan izin, assessment import/execution | NEED-01/04 | approval scope, durasi, rate, target yang diperbolehkan |
| Finding normalization, dedupe, history dan recurrence | NEED-01 | identitas antar tools, reviewer merge |
| Contextual risk serta model recommendation | NEED-02/03 | definisi feature, missingness dan persetujuan metodologi |
| Analyst approval/override, remediation, evidence, verification, closure | NEED-03/04 | alasan, separation of duties, acceptance dan coverage |
| Dashboard, reporting dan audit | NEED-07/08 | atribut dan permissions report, query/export, retention |
| Nonfunctional provisional: reliability, isolation, recovery, observability, privacy, performance | supporting | measurable RPO/RTO, SLO, limits, retention, evidence storage belum tersedia |
| Nonfunctional provisional: ML quality dan dataset governance | supporting | class recall floor, provenance, split, approvals, drift policy |

**Security/business:** tidak menyatakan fitur sudah diimplementasikan; contoh usulan tidak menjadi kewajiban resmi sampai disetujui. Official evidence→problem→stakeholder→need→FR→DES→implementation→TC→acceptance tetap belum lengkap.

## Phase 3 provisional register (owner review)

Pencarian repository kembali tidak menemukan master resmi. Tabel kebutuhan di atas adalah provisional register berbasis overview, tanpa ID FR baru; tambahkan approval/priority/acceptance dari owner setelah sumber resmi tersedia. Cakupan tambahan yang perlu diputuskan: junction dan granularitas coverage reassessment; limit 30 menit/2 run; RLS dan tenant privilege; audit retention/hold; provenance dan waktu sumber dataset. Semua tetap PROPOSED / TRACEABILITY_PENDING, bukan requirement resmi yang disetujui.
