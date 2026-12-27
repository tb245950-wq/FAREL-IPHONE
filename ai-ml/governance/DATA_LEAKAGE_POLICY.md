# Data Leakage Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mencegah informasi masa depan dan data pengujian mencemari model.

## Scope

Data acquisition, fitur, split, labeling, training dan evaluasi.

## Mandatory rules

- Split reference sebelum fitting synthesizer dan simpan semua parent-child, synthetic siblings dan entitas terkait dalam satu partisi.
- Gunakan temporal split dan as-of features bila ketersediaan historis terbukti; jika tidak, tandai blocked.
- Ikuti daftar exclude dalam docs/07-machine-learning/DATA_LEAKAGE_ANALYSIS.md.

## Prohibited practices

- Jangan gunakan final EPSS, SLA compliance, exploitation outcome atau hasil remediation tanpa bukti point-in-time.
- Jangan fit preprocessing, synthesizer atau tuning pada test independen.

## Responsibilities

AI Engineer merancang split; Data Engineer menyediakan timestamps; reviewer independen memeriksa.

## Validation requirements

Periksa overlap grup dan lineage, waktu, feature availability dan tuning access.

## Acceptance criteria

Leakage tests lulus atau risiko yang belum terselesaikan memblokir evaluasi.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Group vulnerability tanpa CVE, timestamp dan representativitas.
