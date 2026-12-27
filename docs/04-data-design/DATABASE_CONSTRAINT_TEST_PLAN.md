# Database constraint test plan

**Status:** PROPOSED; **Requirement:** TRACEABILITY_PENDING; **Sumber:** SQL dan SEMANTIC_INTEGRITY_MATRIX. **Tujuan/scope:** acceptance test terisolasi; **asumsi:** gunakan database disposable saja. **Open decisions:** ADR-P01, P06; **acceptance:** positive fixtures berhasil, setiap negative scenario ditolak pada layer yang disebut tanpa efek samping.

| ID provisional | Setup dan operasi | Expected |
|---|---|---|
| DBT-01 | Buat dua organisasi dan target masing-masing; finding A referensikan target B | FK violation |
| DBT-02 | Scope target B, assessment target A di tenant sama | FK violation |
| DBT-03 | Run target B, assessment target A | FK violation |
| DBT-04 | Result target B, run target A | FK violation |
| DBT-05 | Occurrence finding target A, result target B | FK violation |
| DBT-06 | Risk finding A; prediction menyatakan finding B | FK violation |
| DBT-07 | Prediction finding B, decision finding A | FK violation |
| DBT-08 | Task finding B pada verification finding A | FK violation |
| DBT-09 | Verification run target B untuk finding target A | FK violation |
| DBT-10 | Verification task A, run lain target sama tetapi bukan reassessment task A | service reject; DB FK saja tidak cukup |
| DBT-11 | Manual priority dengan prediction_id NULL | DB terima bila FK finding dan actor valid; service wajib reason |
| DBT-12 | Actor organisasi lain atau tidak aktif | FK menolak cross-tenant; service menolak inactive dan missing permission |
| DBT-13 | Import record sama dua kali pada run sama | unique violation/no-op dalam transaction |
| DBT-14 | Dua update dengan version sama | satu berhasil, lainnya conflict di service |
| DBT-15 | RLS tanpa tenant, tenant berbeda, pooled reused connection, worker | deny default; tidak ada leakage setelah reset; ketika RLS diimplementasikan |
| DBT-16 | Close tanpa evidence, coverage atau analyst | service tolak; DB FK tidak menjamin |

Lakukan tiap test dalam transaction/rollback, tidak gunakan application DB; jangan ubah existing container. Catat PostgreSQL version, hasil aktual, SQLSTATE dan log tanpa secret. Security: role test minimally privileged, no data nyata. Hasil eksekusi terbatas DBT-01–09, 11 dan 13 tercantum di DESIGN_VALIDATION_REPORT; DBT-10, 12, 14–16 tetap rencana dan bukan bukti lulus.
