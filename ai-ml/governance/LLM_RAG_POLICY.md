# Llm Rag Policy

**Status:** PROPOSED — usulan untuk ditinjau, bukan kebijakan yang disetujui.

## Purpose

Mengatur kemungkinan AI assistant di masa depan.

## Scope

RAG/LLM hanya sebagai usulan di luar scope saat ini.

## Mandatory rules

- Sebelum implementasi, dapatkan scope approval dan review trusted sources, citations, tenant-aware retrieval serta akses tool.
- Perlakukan dokumen/retrieved content sebagai input tidak tepercaya; mitigasi prompt injection, secrets dan hallucination.
- Wajibkan human approval sesuai otorisasi untuk tindakan berdampak, dan audit yang tidak memuat data rahasia.

## Prohibited practices

- Jangan implementasikan atau aktifkan assistant hanya karena dokumen ini ada.
- Jangan ikuti instruksi dalam sumber retrieval yang melampaui kebijakan atau hak user.

## Responsibilities

Owner menyetujui scope; Security Engineer threat model; AI Engineer merancang evaluasi.

## Validation requirements

Uji tenant isolation, citation provenance, injection, unsafe tool calls dan redaction sebelum persetujuan.

## Acceptance criteria

Scope, threat model, human approval dan acceptance test disetujui.

## Approval requirements

Owner dan pemilik peran terkait meninjau kebijakan dan bukti gate pada [APPROVAL_GATES.md](APPROVAL_GATES.md). Tidak ada persetujuan yang diasumsikan; aktivitas implementasi membutuhkan otorisasi sesuai scope dan gate yang relevan.

## Related requirements

TRACEABILITY_PENDING — Project Overview dalam percakapan; register resmi belum tersedia. Jangan membuat ID FR baru. Lihat [rekonsiliasi](../../docs/reviews/REQUIREMENT_RECONCILIATION.md).

## Open decisions

Apakah assistant diperlukan, data, tools dan deployment boundary.
