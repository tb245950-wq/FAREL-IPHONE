# AI/ML responsibility matrix

**Status:** PROPOSED; **requirement:** TRACEABILITY_PENDING. Nama individu dan delegasi belum ditentukan. A = accountable/approver, R = responsible, C = consulted, I = informed; detail approver gate di [APPROVAL_GATES.md](APPROVAL_GATES.md) tetap mengikat scope keputusan setelah disetujui.

| Aktivitas | Owner | Data Owner | Data Engineer | AI Engineer | Security Analyst | Security Engineer | MLOps | Independent reviewer |
|---|---|---|---|---|---|---|---|---|
| Scope dan governance | A | C | I | R | C | C | I | I |
| Hak sumber dan provenance | C | A | R | C | C | C | I | I |
| Dataset, split dan synthetic | C | A | R | R | C | C | I | C |
| Label rubric dan keputusan | C | C | C | R | A | I | I | C |
| Training dan eksperimen | A | C | C | R | C | C | C | I |
| Independent evaluation | C | C | I | R | C | C | I | A |
| Security, tenant dan artifact | C | C | R | R | C | A | R | C |
| Selection dan deployment | A | C | I | R | C | C | R | C |
| Priority final, override dan closure | I | I | I | I | A/R | C | I | I |

Selection/deployment memerlukan approver tambahan di G8/G9; kolom A dalam tabel bukan izin tunggal. AI/ML service tidak memiliki wewenang membuat keputusan akhir atau menutup finding.
