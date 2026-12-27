# Final engineering report

> Historical Phase 1 report. Phase 2 supersedes this snapshot; see [DESIGN_REFINEMENT_REPORT](DESIGN_REFINEMENT_REPORT.md), [DESIGN_VALIDATION_REPORT](DESIGN_VALIDATION_REPORT.md) and [IMPLEMENTATION_READINESS](IMPLEMENTATION_READINESS.md) for current results.

**Tujuan:** ringkasan review arsitektur CYB-09. **Scope:** desain core, data, security dan ML; **Status:** PROPOSED / DESIGN_REQUIRES_REVISION. **Sumber:** overview dalam percakapan, repository discovery dan semua artefak di docs. **Requirement:** TRACEABILITY_PENDING. **Asumsi:** dokumen overview percakapan merupakan masukan project; master register otoritatif belum tersedia. **Open decisions:** DESIGN_DECISION_REGISTER ADR-P01–P14. **Acceptance:** project owner dan pemangku kepentingan menyetujui desain revisi, traceability dan test evidence sebelum implementasi.

## Executive summary dan discovery

Desain finding-centric memusatkan observasi, risk snapshot, ML recommendation terpisah, keputusan analyst, remediation dan verification pada finding. API direncanakan sebagai orchestrator; PostgreSQL sumber kebenaran, Redis hanya queue/cache sementara. Review source menunjukkan API hanya health, worker idle, UI template dan ML contract awal; tidak ada evidence feature business sudah diimplementasikan. Register resmi, model database dan migrasi tidak ditemukan di repository. Detail serta batas audit ada pada REPOSITORY_DISCOVERY.

## Workflow, data dan relationships

Target berizin → assessment/run → raw result → normalized occurrence/finding → risk → opsional ML → keputusan analyst (manual jika ML unavailable) → assignment → evidence → reassessment → verification → closure atau reopening. SQL usulan meliputi 28 tabel identity/membership, target/scope, assessments/results, findings/occurrences/references, risk/factors, models/predictions/decisions, tasks/evidence/verifications dan audit/outbox. Cardinality dan kolom didokumentasikan pada LOGICAL_ERD, PHYSICAL_ERD dan DATA_DICTIONARY.

## Business rules dan security

Satu analyst berwenang menentukan priority, prediksi immutable, override/manual memerlukan alasan, scope harus valid dan closure membutuhkan verification; uncertain dedupe tidak auto-merge. Tenant checks, composite FK, RLS yang dievaluasi, restricted evidence, SSRF dan egress controls, audit, serta recovery dirancang sebagai usulan, belum ada bukti implementasi. Keputusan retention belum ada dan terdapat celah semantik FK penting.

## ML dan traceability

Label perlu provenance, rubrik dan expert validation; split menurut group/waktu serta hindari outcome leakage. Per-class precision/recall/F1, confusion matrix dan P1 recall diperlukan. Model final dan formula risk belum dipilih. Semua requirement ID `TRACEABILITY_PENDING`; NEED IDs hanya overview dan mapping belum dicocokkan. Tidak ada klaim verification atau acceptance.

## Validation, risks dan open decisions

Pemeriksaan terbatas berupa nama FK/kolom dan cakupan dictionary lulus secara statis; SQL tidak dieksekusi dan Mermaid tidak dirender. Risiko kritis: relasi satu tenant masih bisa menunjuk target/finding yang salah, kebijakan authorization/retention/ground truth belum final, traceability tidak dapat dipastikan. Lihat DESIGN_VALIDATION_REPORT dan DATABASE_SCHEMA untuk detail. Tidak ada persetujuan owner.

## Deliverables dan urutan lanjut

Dokumen di `docs/03-system-design`, `docs/04-data-design`, `docs/06-security`, `docs/07-machine-learning`, `docs/reviews`; SQL hanya review. Ikuti urutan pada IMPLEMENTATION_READINESS: dapatkan register, selesaikan keputusan dan integrity, review lalu baru implementasi setelah approval. Status akhir **DESIGN_REQUIRES_REVISION**; belum siap implementasi.
