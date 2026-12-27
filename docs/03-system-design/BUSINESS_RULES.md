# Business rules — refinement

**Status:** PROPOSED; **requirement:** TRACEABILITY_PENDING; **Sumber:** overview, STATE_MACHINE, semantic integrity matrix. **Asumsi:** role yang terautentikasi dan tenant valid diperiksa di API; **open decisions:** ADR-P01–P14. **Acceptance:** positive dan negative tests beserta audit evidence sebelum disetujui.

- Target hanya dinilai dalam scope, waktu, method dan izin yang masih sah; execution aktif default disabled hingga guard siap.
- Parent/child harus konsisten untuk tenant, target dan finding sesuai SEMANTIC_INTEGRITY_MATRIX; layanan wajib memverifikasi hubungan kontekstual yang tidak ditangani FK.
- Severity, CVSS, context, ML suggestion dan analyst priority adalah konsep berbeda. Prediksi merupakan histori immutable; manual dan override dengan alasan tidak menghapus prediksi.
- Hanya analyst berwenang dapat memvalidasi priority dan memutuskan verification/close; ML tidak dapat close. Scope coverage memadai, bukti relevan dan analyst approval wajib; scanner tidak melaporkan finding bukan bukti cukup.
- Invalid run/report, timeout dan verification inconclusive tidak mengubah finding menjadi closed. Verification failed → reopened; occurrence recurrence baru untuk identitas yakin dicatat sebelum analyst memutuskan reopen. Identitas ambigu tidak digabung otomatis.
- Perubahan lifecycle, keputusan dan audit bersifat atomik; version mencegah stale update; histori append-only ditegakkan melalui role database dan application policy. Evidence dibatasi per tenant dan object.
- Retensi usulan bukan perintah penghapusan. Legal hold, open finding dan dependency traceability mengalahkan jadwal purge yang belum disetujui.
