# State machines dan transisi

**Tujuan:** batas lifecycle; **Scope:** entitas operasional; **Status:** PROPOSED; **Sumber:** overview, CORE_WORKFLOW; **Requirement:** TRACEABILITY_PENDING. **Asumsi:** setiap transisi diperiksa di API dan memiliki authorization, optimistic version, audit dan histori atomik; state bukan izin. **Open decisions:** ADR-P05, P09, P13. **Acceptance:** semua transisi invalid dan race ditolak, tanpa mengubah state atau menghasilkan audit keberhasilan.

```mermaid
stateDiagram-v2
 [*] --> OPEN
 OPEN --> PRIORITIZED: analyst decision
 PRIORITIZED --> ASSIGNED: task assigned
 ASSIGNED --> IN_REMEDIATION: developer starts
 IN_REMEDIATION --> PENDING_VERIFICATION: evidence submitted
 PENDING_VERIFICATION --> VERIFIED: verification passed
 PENDING_VERIFICATION --> REOPENED: verification failed
 VERIFIED --> CLOSED: analyst closes
 CLOSED --> REOPENED: recurrence confirmed
 REOPENED --> IN_REMEDIATION: task resumed
```

`IDENTIFIED`, `NORMALIZED`, `RISK_ASSESSED`, `PENDING_VALIDATION` adalah stage yang diturunkan dari data; bukan status tersimpan tambahan. Priority dapat diubah melalui keputusan baru tanpa mengubah status. Manual priority diizinkan saat ML gagal.

| Dari → ke | Actor / trigger | Prasyarat / bukti | DB dan audit | Gagal |
|---|---|---|---|---|
| OPEN → PRIORITIZED | Analyst / decision | Risk context dinilai, priority P1–P4 dan alasan manual/override | decision baru, status history, audit | reject tanpa perubahan |
| PRIORITIZED → ASSIGNED | Analyst / assign | assignee aktif tenant sama, task dibuat | task, history, audit | reject |
| ASSIGNED → IN_REMEDIATION | Developer/analyst / mulai | task terkait aktif | update task, history, audit | conflict |
| IN_REMEDIATION → PENDING_VERIFICATION | Developer / submit | task selesai, evidence diserahkan; pengecualian hanya jika kebijakan owner menyetujuinya, namun verification tetap perlu bukti memadai | update, evidence, history, audit | reject |
| PENDING_VERIFICATION → VERIFIED | Analyst / pass | verification passed, reassessment valid, cakupan dan evidence memadai serta analyst approval; scanner tidak melapor saja tidak cukup | verification, history, audit | reject/inconclusive |
| PENDING_VERIFICATION → REOPENED | Analyst / gagal | verification failed dan alasan | verification, history, audit | reject |
| VERIFIED → CLOSED | Analyst / close | verification passed masih berlaku; tidak ada recurrence baru | history, audit | reject/conflict |
| CLOSED → REOPENED | Analyst / recurrence | observasi terkonfirmasi, alasan | occurrence, history, audit | reject |
| REOPENED → IN_REMEDIATION | Analyst/developer / mulai lagi | task aktif atau baru | task update, history, audit | reject |

State lain, semua PROPOSED: target `draft → authorized → archived` (authorization bisa berakhir; jalankan hanya saat scope aktif); assessment `draft → active → completed` atau `cancelled`; assessment run `queued → running → succeeded|failed|timed_out`, retry run baru; task `open → in_progress → submitted → done` atau `reopened → in_progress`; verification `pending → passed|failed|inconclusive`, immutable result; prediksi sinkron diusulkan sehingga tidak ada state job ML, timeout tercatat sebagai request error tanpa prediction palsu. Transisi selain yang disebut ditolak. Pelaksana khusus adalah analyst untuk target/assessment/verification, system/worker untuk run, developer/analyst untuk task. Setiap transisi menyimpan waktu, actor, alasan saat gagal/reopen dan audit; failure tidak diam-diam mengubah state. Diagram target dan assessment bersifat usulan dan perlu policy pembatalan yang disetujui.
