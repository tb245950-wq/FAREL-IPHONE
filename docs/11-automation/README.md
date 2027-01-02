# VulnSight · Modul 11 — Automation Workflow

**CYB-09 · Praktikum Rekayasa Sistem · FAREL-IPHONE**

Pipeline memeriksa konsistensi dokumentasi API dengan kode Go, serta nama tabel pada migrasi SQL dengan pemetaan GORM. Pada pengujian lokal, pipeline menolak paket ketika rute berbeda dan menyimpan satu paket saat semua pemeriksaan lulus.

## Hasil pengujian di Windows

Pengujian berlangsung pada 29 Desember 2026 melalui PowerShell dengan Python 3.13.0 dan PyYAML 6.0.3. Branch pengujian adalah `feature/m11-automation`. Commit `3798709` merupakan versi dasar proyek. Saat pengujian, berkas pipeline masih berupa perubahan lokal.

| Uji | Hasil yang diamati | Bukti |
|---|---|---|
| Gagal terkontrol · 12.41 WIB | Salinan OpenAPI di memori memakai `GET /readiness`. Go tetap memakai `GET /ready`. Skrip mendeteksi perbedaan, keluar dengan kode `1`, dan tidak menyimpan paket. | [Log gagal](evidence/20261229-124042/01-gagal.txt) · [Terminal](evidence/20261229-124042/01-gagal.png) |
| Lulus · 12.48 WIB | Dengan dokumen asli, 31 nama tabel dan 2 rute cocok. Skrip keluar dengan kode `0` dan menyimpan `kontrak.zip`. | [Log lulus](evidence/20261229-124042/02-lulus.txt) · [Terminal](evidence/20261229-124042/02-lulus.png) |
| Isi arsip · 2 Januari 2027 | Arsip 1.118 byte dapat dibuka. `tabel.json` memuat 31 nama tabel dan `openapi.json` memuat jalur `/health` serta `/ready`. | [Pemeriksaan isi ZIP](evidence/20261229-124042/03-verifikasi-artefak.png) |
| Integritas · 2 Januari 2027 | Nilai SHA-256 yang dihitung ulang dari ZIP cocok dengan nilai yang tersimpan dalam log lulus. PowerShell menampilkan `True`. | [Log SHA-256](evidence/20261229-124042/04-verifikasi-sha256.txt) · [Terminal](evidence/20261229-124042/04-verifikasi-sha256.png) |

## Cara kerja pipeline

1. **Pemicu.** Pengembang menjalankan [skrip Python](../../ci/m11.py) dari direktori utama proyek. Opsi `--demo-gagal` mengubah satu rute pada salinan di memori tanpa mengedit berkas sumber.
2. **Build.** Skrip mengonversi [OpenAPI](../api/openapi.yaml) ke JSON dan membaca bagian Up dari [migrasi SQL](../../apps/api/internal/migrations/). Pada versi yang diuji terdapat lima berkas SQL. Skrip membuat arsip sementara berisi `openapi.json` dan `tabel.json`.
3. **Pemeriksaan data.** Skrip membandingkan nama tabel SQL dengan hasil pemetaan `TableName()` pada [model GORM](../../apps/api/internal/persistence/models.go). Skrip juga memeriksa bahwa tabel `ml_predictions` dan `priority_decisions` terpisah.
4. **Pemeriksaan API.** Skrip membandingkan metode dan jalur pada [router Go](../../apps/api/internal/httpapi/router.go) dengan OpenAPI. Dokumentasi harus memuat respons `200` untuk `GET /health`, serta `200` dan `503` untuk `GET /ready`.
5. **Keputusan.** Jika pemeriksaan gagal, arsip sementara dihapus. Jika lulus, skrip menyimpan paket di `build/m11/<ID-run>/kontrak.zip` dan mencetak SHA-256.

Pemeriksaan bersifat statis dan mengikuti pola penulisan kode pada versi yang diuji. Angka respons berasal dari dokumentasi API. Pengujian ini tidak mengirim permintaan HTTP, menguji kolom dan relasi basis data, menjalankan model ML, atau melakukan deployment. Tidak ada tahap persetujuan otomatis.

## Menjalankan ulang dari PowerShell

Dari direktori utama proyek, buat lingkungan Python jika belum tersedia dan pasang [dependensi pipeline](../../ci/requirements-m11.txt).

```powershell
python -m venv .venv
$py = ".\.venv\Scripts\python.exe"
& $py -m pip install -r .\ci\requirements-m11.txt
```

Jalankan uji negatif dan periksa bahwa kegagalan disebabkan oleh perbedaan rute. Paket dari eksekusi terdahulu tetap tersimpan.

```powershell
& $py .\ci\m11.py --demo-gagal
"Kode keluar uji negatif = $LASTEXITCODE"
```

Jalankan uji dengan dokumen asli. Periksa baris `SIMPAN`, `SHA256`, dan `HASIL`.

```powershell
& $py .\ci\m11.py
"Kode keluar uji normal = $LASTEXITCODE"
```

## Memeriksa artefak pengujian 29 Desember

ID run lulus adalah `20261229-124815-550599`. Untuk memeriksa ZIP asli di komputer pengujian, jalankan perintah berikut dari direktori utama.

```powershell
$paket = ".\build\m11\20261229-124815-550599\kontrak.zip"
$log = ".\docs\11-automation\evidence\20261229-124042\02-lulus.txt"
$baris = Select-String -LiteralPath $log -Pattern '^SHA256\s+'
$awal = $baris.Line -replace '^SHA256\s+', ''
$aktual = (Get-FileHash -LiteralPath $paket -Algorithm SHA256 -ErrorAction Stop).Hash
$awal -ieq $aktual
```

Hasil yang tercatat adalah `True`. Setiap eksekusi baru memiliki ID sendiri dan dapat menghasilkan hash ZIP berbeda karena metadata waktu. Selalu cocokkan arsip dengan log dari eksekusi yang sama.

## Integrasi GitHub Actions

[Workflow](../../.github/workflows/m11.yml) menyediakan pemicu manual dan pemicu pull request ke `main` untuk perubahan pada berkas terkait. Konfigurasi menggunakan Python 3.12 di Ubuntu, memasang dependensi, menjalankan target `verify` dari [GNU Make](../../ci/m11.mk), lalu mengunggah paket jika pemeriksaan lulus. Bukti di atas mencakup pengujian lokal Windows. Eksekusi GitHub Actions perlu diverifikasi secara terpisah.
