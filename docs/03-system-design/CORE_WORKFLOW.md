# Core system workflow

**Tujuan:** merancang alur finding sampai closure. **Scope:** assessment berizin dan import, risk, analyst, remediation dan monitoring. **Status:** PROPOSED. **Sumber:** Project Overview CYB-09 dalam percakapan, discovery, decision register. **Requirement:** TRACEABILITY_PENDING; NEED-01–08 dari overview, belum diverifikasi dengan master. **Asumsi:** satu anggota aktif mengoperasikan satu organisasi aktif; authorized target harus telah diperiksa. **Open decisions:** ADR-P01, P03–P12, P14. **Acceptance umum:** setiap keberhasilan dan kegagalan di bawah diuji terhadap tenant, role, histori dan idempotensi; belum ada yang diverifikasi.

## Actors dan tanggung jawab

| Actor | Tanggung jawab / batas |
|---|---|
| Administrator | Kelola organisasi, anggota dan role; tidak otomatis berhak memutuskan priority. |
| Security Analyst | Kelola scope/assessment, validasi risiko dan prioritas, verifikasi serta close/reopen sesuai permission. |
| Developer | Lihat finding dan tugas yang diizinkan, update pekerjaan dan submit evidence; tidak menutup finding tanpa hak. |
| System | Validasi input, otorisasi, transaksi, histori, dispatch dan pelaporan; tidak membuat keputusan keamanan final. |
| Assessment Tool | Menghasilkan laporan untuk target dan scope yang disetujui; bukan pemegang keputusan. |
| ML Service | Mengembalikan rekomendasi dan metadata; tidak mengubah finding atau keputusan. |

Software Engineer dan AI Engineer adalah peran pengembangan project, bukan actor operasional secara otomatis.

## Alur utama

```mermaid
flowchart TD
 A[Target dan scope berizin] --> B[Assessment dan run]
 B --> C[Import hasil atau eksekusi terkendali]
 C --> D[Validasi dan simpan hasil mentah]
 D --> E[Normalisasi dan deduplikasi konservatif]
 E --> F[Finding dan occurrence]
 F --> G[Contextual risk assessment]
 G --> H[Rekomendasi ML opsional]
 H --> I[Validasi atau override analyst]
 G --> I
 I --> J[Assignment dan remediation]
 J --> K[Evidence]
 K --> L[Re-assessment]
 L --> M{Verification oleh analyst}
 M -->|Berhasil| N[Verified lalu closed]
 M -->|Gagal| O[Reopen dan tindak lanjut]
 N -->|Recurrence dikonfirmasi| O
 F --> P[Dashboard dan report]
```

## Kontrak workflow

Seluruh flow berikut memiliki output audit dengan actor, tenant, waktu dan correlation ID; perubahan penting dan audit ditulis dalam transaksi sama. Semua aksi memerlukan sesi valid, membership aktif, role dan object authorization, kecuali login; kegagalan ditolak tanpa perubahan dan tidak membocorkan data tenant. Acceptance setiap workflow: uji jalur sukses, alternatif, exception, pelanggaran authorization dan histori; status PROPOSED.

| ID / tujuan | Actor; trigger; precondition; input | Main success flow dan output/postcondition | Alternative / exception; aturan dan acceptance khusus |
|---|---|---|---|
| WF-01 Account | User; login/account request; account aktif; credentials | Validasi, buat sesi berumur terbatas; logout revoke; reset token sekali pakai dan change password butuh bukti identitas | Credentials salah generik, rate limit; reset melalui kanal terverifikasi; tidak ungkap akun. Uji expiry/revocation. |
| WF-02 Organization/RBAC | Admin; invite atau role change; izin admin; user, roles | Buat/update membership dan grants; audit; berlaku di tenant terpilih | Role tidak sah/last admin terkunci: tolak; revoke sesi bila policy perlu. Uji akses lintas tenant. |
| WF-03 Target | Analyst; daftar target; bukti izin, owner, scope, window; URL/host | Simpan target dan scope disetujui; assessment hanya pada scope aktif | Scope expired atau tak terbukti: reject; archive mempertahankan histori. Uji scope deny dan redirect. |
| WF-04 Assessment | Analyst; create/run/import; scope aktif; target, mode, provenance | Buat assessment dan run; import hasil atau eksekusi terbatas; simpan status dan referensi laporan | Gagal/timeout ditandai failed/timed_out, retry aman; hasil malformed dikarantina tanpa finding parsial; run execution nonaktif sampai guard siap. |
| WF-05 Ingestion | System/analyst; report diterima; run valid; report | Batasi ukuran, tipe, parser dan parse; simpan immutable raw pointer/hash lalu normalisasi dalam batch; occurrence terkait finding | Duplicate import diproses sekali per tenant/run/hash; parser gagal tidak mengubah finding, karantina dan audit. Uji import ulang. |
| WF-06 Normalize/dedupe | System, analyst; data source valid; mapping versi; raw record | Canonicalize aman, fingerprint version; match identitas pasti lalu occurrence; ambiguous masuk review | Beda endpoint tetap terpisah; identitas lintas scanner tidak pasti tidak di-merge; collision atau input buruk masuk review. Uji recurrence. |
| WF-07 Risk | Analyst; finding ada; konteks tersedia; CVSS dan faktor | Simpan snapshot faktor dengan sumber, waktu dan metodologi, validasi range | Data tidak ada tetap unknown; manual decision tetap mungkin dengan alasan. Tidak ada formula final. Uji missing vs zero. |
| WF-08 ML | System; permintaan analyst; fitur sesuai schema; risk snapshot | API panggil ML, validasi response, simpan prediction immutable beserta model/features | Timeout, unavailable, response invalid: catat failure terpisah dan berikan manual priority; jangan overwrite prediksi. Uji semua error. |
| WF-09 Decision | Analyst; prediction tersedia atau manual; izin priority; P1–P4 | Analyst accept atau override dengan alasan saat berbeda; simpan decision baru dan audit | Tidak ada prediction: manual dengan alasan; stale risk/prediction perlu review; concurrent update ditolak. Uji keputusan tanpa ML. |
| WF-10 Remediation | Analyst assign; developer update; finding prioritized; assignee satu tenant | Buat task, deadline; append update dan bukti privat; status task diselesaikan dan finding siap verifikasi | Deadline lewat tampil overdue tanpa mengubah keputusan; assignee invalid ditolak; evidence gagal upload tidak dianggap tersimpan. Uji assignment dan overdue. |
| WF-11 Reassessment | Analyst; remediation siap; scope masih berizin; run terkait finding | Jalankan/import ulang dan simpan occurrence atau hasil observasi yang mengidentifikasi metode dan cakupan | Failure/timeout/scan coverage tidak memadai: verifikasi inconclusive, tidak close; scope expired blok eksekusi. |
| WF-12 Verify/close/reopen | Analyst; selesai reassessment; evidence dan coverage memadai | Catat verification dan keputusan; verified kemudian close; jika masih ditemukan reopen dengan alasan | Gagal atau recurrence terkonfirmasi: reopen, histori lama tetap; concurrent transition conflict. Uji close tanpa evidence ditolak. |
| WF-13 Report/audit | Member berizin; dashboard/report; tenant aktif; filter | Agregasi finding berdasarkan status, severity, priority, task; audit akses/ekspor bila policy mewajibkan | Tidak ada data: empty; ekspor dibatasi, tidak mengungkap tenant lain. Uji aggregasi lintas tenant. |

## Business rules dan keamanan

- Severity, CVSS, contextual risk, ML recommendation, approved priority dan MoSCoW adalah konsep berbeda. Hanya analyst yang berwenang menetapkan priority final; tanpa ML boleh manual.
- Import atau hasil gagal tidak mengimplikasikan vulnerability sudah hilang. Closure hanya setelah verifikasi yang memenuhi kriteria. Recurrence yang telah dikonfirmasi menghasilkan reopening, bukan menghapus histori.
- User input/laporan/evidence tidak terpercaya: validasi di API, simpan objek private, batasi parser/egress, jangan log secret. Frontend tidak mengakses DB, Redis atau ML secara langsung.
- Assessment execution hanya untuk target yang izinnya berlaku dan scope terverifikasi; bukti izin, network boundary, DNS serta redirect diperiksa berulang, bukan hanya ketika submit.
