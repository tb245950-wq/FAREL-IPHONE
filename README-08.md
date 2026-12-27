VulnSight — Modul 8
Engineering Baseline Review (UTS)
Mata kuliah: Rekayasa Sistem
Proyek: VulnSight
Environment: Linux, Docker Compose, Git lokal
Baseline: baseline-v1
Commit baseline: 8f45efe2be1a9df858d45f78af918fbe671a7edc
1. Tujuan
Memverifikasi konsistensi requirement, desain, implementasi, repository dan environment; membuktikan bahwa baseline dapat direproduksi; serta mencatat temuan sebelum deployment. Selama review, jangan menambahkan fitur atau mengubah tag baseline. Panduan ini merupakan prosedur pengujian proyek, bukan pengganti lembar artefak resmi dosen.
2. Prasyarat
- Git, Docker Engine dan Docker Compose tersedia.
- Docker daemon aktif dan pengguna memiliki akses yang sah.
- Repository lokal dan tag baseline tersedia.
- Base image serta dependency offline disiapkan sebelum pengujian offline.
- Port host tidak berbenturan dengan proyek lain.
git --version
docker version
docker compose version
cd ~/Documents/vulsign_reksis
git status
git remote -v
3. Freeze baseline
git show --no-patch baseline-v1
git rev-parse 'baseline-v1^{commit}'
git log --oneline --graph --decorate --all -15
Pastikan hash sesuai dengan commit baseline di atas. Jangan membuat ulang atau memindahkan tag. Perubahan working tree tidak otomatis menjadi bagian dari baseline.

Bukti 01: screenshot tag, hash commit dan Git log.
4. Repository bersama dan fresh clone
Jika bare repository VulnSight belum tersedia, buat terlebih dahulu. Jika sudah ada, gunakan yang tersedia.
mkdir -p ~/git
git init --bare ~/git/vulsign_reksis.git
Dari repository utama, tambahkan remote lokal jika belum ada:
cd ~/Documents/vulsign_reksis
git remote add local "$HOME/git/vulsign_reksis.git"
git remote -v
Jika local sudah ada, periksa URL-nya dengan git remote get-url local. Pastikan menunjuk ke bare repository yang benar sebelum push. Jika kebijakan praktikum melarang remote eksternal, lepaskan remote GitHub setelah memeriksa konfigurasinya; jangan push ke GitHub.
git push local developer
git push local baseline-v1
git ls-remote local
Clone ke direktori baru yang belum ada:
mkdir -p ~/Documents/baseline-review
cd ~/Documents/baseline-review
git clone --no-local --branch baseline-v1 \
  "$HOME/git/vulsign_reksis.git" vulnsight-baseline-v1
cd vulnsight-baseline-v1
pwd
git status
git rev-parse HEAD
git describe --tags --exact-match
Detached HEAD adalah normal ketika checkout tag. Fresh clone lulus jika hash dan tag sesuai serta working tree bersih. Clone lokal tidak membuktikan akses antar-workstation; untuk itu ulangi clone melalui SSH/LAN yang telah disepakati dengan anggota kelompok.

Bukti 02–03: remote lokal, push tag, fresh clone dan hash.
5. Reproducibility testing
Kerjakan dari direktori fresh clone. Jangan menyalin source, node_modules atau konfigurasi rahasia dari folder lama.
cd ~/Documents/baseline-review/vulnsight-baseline-v1
cat README.md
find apps -name Dockerfile -type f
cp -n .env.example .env
docker compose -p vulnsight-review config --quiet
docker compose -p vulnsight-review config --services
Sesuaikan konfigurasi lokal mengikuti README baseline. Jika .env.example tidak tersedia, catat sebagai temuan. Jangan menyimpan secret ke Git atau screenshot.
5.1 Build
set -o pipefail
docker compose -p vulnsight-review --progress=plain build \
  2>&1 | tee ../build-baseline.log
Catat exit code segera setelah perintah selesai (echo $?, pada Bash). Jika gagal, simpan log dan catat temuan. Jangan mengklaim semua service lulus.

Perhatian: jika Compose menggunakan nama image eksplisit seperti vulnsight-api:local, build review dapat mengganti tag image milik proyek development. Gunakan workstation/daemon pengujian terpisah, atau override nama image review yang terdokumentasi jika diperlukan. Nama project saja tidak mengisolasi tag image eksplisit.
5.2 Run
docker ps --format 'table {{.Names}}\t{{.Ports}}'
ss -ltn
docker compose -p vulnsight-review up -d --no-build --pull never
docker compose -p vulnsight-review ps -a
Jika port bertabrakan, hentikan sementara hanya proyek VulnSight lama dengan izin, atau gunakan override port review yang terdokumentasi. Jangan menghentikan SITARA, ORVEXA atau proyek lain. Jangan gunakan down -v atau prune volume.
5.3 Smoke test
curl -i --max-time 10 http://127.0.0.1:8083/health
docker compose -p vulnsight-review logs --tail=30 worker
docker compose -p vulnsight-review exec -T postgres pg_isready
docker compose -p vulnsight-review exec -T redis redis-cli ping
Untuk Website dan Portal, lihat port aktual pada docker compose -p vulnsight-review ps, kemudian akses melalui browser. Untuk ML Service, jika endpoint /health tersedia:
docker compose -p vulnsight-review exec -T ml-service \
  python -c "import urllib.request; print(urllib.request.urlopen('http://127.0.0.1:8000/health').read().decode())"
Service	Hasil yang diharapkan	Hasil aktual review
API	HTTP 200	Belum diuji
Worker	Running dan startup log	Belum diuji
PostgreSQL	Accepting connections	Belum diuji
Redis	PONG	Belum diuji
Website	Halaman tampil	Belum diuji
Portal	Halaman tampil	Belum diuji
ML Service	Health endpoint berhasil	Belum diuji


Smoke test tidak membuktikan integrasi database, antrean atau seluruh fitur bisnis. Reproducibility lulus apabila semua komponen dalam scope baseline dapat dibangun dan dijalankan dari clone dengan prosedur terdokumentasi.

Bukti 04–05: build log, status container dan hasil smoke test.
6. Offline build
6.1 Persiapan saat online
mkdir -p ~/Documents/baseline-review/artifacts
docker image ls
Pastikan image berikut tersedia sesuai Dockerfile/Compose aktual: node:22-alpine, golang:1.25-alpine, alpine:3.22, python:3.12-slim, postgres:17-alpine, redis:7-alpine. Gunakan docker pull untuk image yang belum tersedia saat masih online.
docker save -o ~/Documents/baseline-review/artifacts/base-images.tar \
  node:22-alpine golang:1.25-alpine alpine:3.22 \
  python:3.12-slim postgres:17-alpine redis:7-alpine
sha256sum ~/Documents/baseline-review/artifacts/base-images.tar
Pada workstation pengujian, impor dengan docker load -i base-images.tar dari lokasi artefak yang sesuai.
Dependency	Kebutuhan offline
npm	Cache/registry lokal dan lockfile
Python pip	Wheelhouse sesuai platform dan versi Python
Go	Module cache atau vendor sesuai konfigurasi build
Alpine apk	Paket/repository lokal
Next.js fonts	Font lokal jika diperlukan
BuildKit frontend	Frontend Dockerfile tersedia lokal jika diperlukan


Base image saja tidak cukup. Dockerfile baseline harus dapat menggunakan dependency lokal tersebut; jika belum mendukung, catat sebagai temuan, jangan diam-diam mengubah baseline.
6.2 Pengujian
Gunakan workstation pengujian terisolasi. Putuskan akses internet eksternal tanpa mengganggu layanan lain. Catat kondisi jaringan dan uji akses registry:
curl -I --connect-timeout 5 --max-time 10 https://registry-1.docker.io
Kegagalan curl saja tidak membuktikan semua akses internet terputus; dokumentasikan juga kondisi jaringan pengujian.
cd ~/Documents/baseline-review/vulnsight-baseline-v1
set -o pipefail
docker compose -p vulnsight-review --progress=plain build \
  2>&1 | tee ../offline-build-cached.log

docker compose -p vulnsight-review --progress=plain build --no-cache \
  2>&1 | tee ../offline-build-clean.log
Catat exit code masing-masing build. --no-cache menonaktifkan penggunaan cache layer build, tetapi tidak otomatis menghapus cache mount dependency. Dokumentasikan dependency/cache yang tersedia. Jangan menghapus cache global untuk membuktikan pengujian.
Skenario	Status
Offline run dari image lokal	Belum diuji
Offline build dengan cache	Belum diuji
Offline build tanpa cache layer	Belum diuji


Jika hanya offline run atau cached build yang berhasil, jangan menyebutnya clean offline build. Catat kegagalan dan dependency yang belum tersedia sebagai backlog.

Bukti 06: kondisi jaringan, log build offline dan exit code.
7. Traceability matrix
Gunakan requirement asli kelompok. ID dan requirement berikut merupakan contoh yang harus dicocokkan dengan dokumen resmi proyek.
ID	Requirement	Desain	Implementasi	Pengujian	Status review
REQ-01	API menerima HTTP request	Go REST API	apps/api/cmd/server/main.go	GET /health, HTTP 200	Belum diuji ulang
REQ-02	Layanan database tersedia	PostgreSQL	docker-compose.yml	pg_isready	Belum diuji ulang
REQ-03	Background process tersedia	Go Worker	apps/worker/cmd/worker/main.go	Status dan startup log	Belum diuji ulang


git show baseline-v1:apps/api/cmd/server/main.go
git show baseline-v1:apps/worker/cmd/worker/main.go
git show baseline-v1:docker-compose.yml
Hubungkan setiap requirement dengan diagram desain aktual, file implementasi, hasil test dan nama bukti. Sensor konfigurasi sensitif sebelum dibagikan.

Bukti 07: requirement, desain, implementasi dan hasil test yang saling terkait.
8. Technical review
git shortlog -sn baseline-v1
git log baseline-v1 --format='%h | %an | %s'
git log baseline-v1 --oneline -- apps/api/
git log baseline-v1 --oneline -- apps/worker/
git log baseline-v1 --oneline -- apps/website/ apps/portal/
git log baseline-v1 --oneline -- docker-compose.yml
Setiap anggota menjelaskan kontribusi aktual, alasan pemilihan teknologi, hubungan desain dengan kode, cara build/run, pengujian dan keterbatasan. Git log merupakan bukti pendukung, bukan pengganti penjelasan anggota.
Anggota	Kontribusi	Commit/file	Hasil review
[Nama]	[Komponen]	[Hash/path]	[Hasil]
[Nama]	[Komponen]	[Hash/path]	[Hasil]


Bukti 08: riwayat kontribusi dan catatan review anggota.
9. Backlog temuan
Critical: menghalangi checkpoint wajib atau menimbulkan risiko serius. Major: menghambat fungsi penting atau reproduksi sebagian. Minor: kekurangan kecil yang tidak menghalangi fungsi utama. Sesuaikan klasifikasi dengan hasil review aktual.
ID	Temuan	Severity	Owner	Target	Status
REV-01	Offline build belum terverifikasi	Critical jika checkpoint wajib gagal	[Nama]	[Tanggal]	Open — perlu diuji
REV-02	Build Website/Portal/ML belum terverifikasi	Major jika build gagal	[Nama]	[Tanggal]	Open — perlu diuji
REV-03	Kelengkapan README belum diperiksa	TBD	[Nama]	[Tanggal]	Open — perlu diuji


Contoh di atas bukan hasil audit final. Tambahkan error aktual, root cause, usulan tindakan dan bukti verifikasi. Jangan menambahkan fitur baru pada sesi review.
10. Artefak dan checklist UTS
Simpan bukti di luar fresh clone selama pengujian agar working tree baseline tetap bersih. Setelah review, arsipkan dokumentasi pada repository development sesuai ketentuan dosen tanpa memindahkan tag baseline.
docs/modul-08/
├── README.md
├── traceability-matrix.md
├── technical-review.md
├── review-backlog.md
├── logs/
└── evidence/
    ├── 01-baseline-tag.png
    ├── 02-local-remote.png
    ├── 03-fresh-clone.png
    ├── 04-build.png
    ├── 05-runtime.png
    ├── 06-offline-build.png
    ├── 07-traceability.png
    └── 08-technical-review.png
- [x] Tag baseline-v1 telah ditunjukkan pada pengujian sebelumnya.
- [ ] Remote lokal dan akses bersama diverifikasi.
- [ ] Fresh clone berhasil dengan hash yang sesuai.
- [ ] README dapat diikuti tanpa source dari folder lama.
- [ ] Build dan runtime baseline berhasil.
- [ ] Offline build berhasil dan keterbatasan dicatat.
- [ ] Traceability matrix sesuai requirement asli.
- [ ] Technical review setiap anggota selesai.
- [ ] Backlog memiliki severity, owner dan target.
- [ ] Screenshot dan log aktual tersedia.
11. Penutupan review
docker compose -p vulnsight-review stop
git status
git rev-parse HEAD
Jangan menghapus volume. Jika proyek development sebelumnya dihentikan, jalankan kembali sesuai prosedur proyek tersebut. Pastikan nama image development tidak tertimpa sebelum menjalankannya.

Keputusan akhir: PASS / FAIL / NOT TESTED untuk setiap checkpoint. Status keseluruhan belum dapat dinyatakan PASS sebelum seluruh checkpoint wajib terbukti. Catat keterbatasan secara jujur.
