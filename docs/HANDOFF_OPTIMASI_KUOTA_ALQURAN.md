# Handoff & Implementation Spec: Optimasi Kuota Data Alur Input Nilai & Paket Al-Qur'an

> **Instruksi Eksekusi Hemat Token (WAJIB untuk Agen/AI Pelaksana):**  
> *"Gunakan spesifikasi dalam berkas ini sebagai sumber kebenaran. Hanya buka berkas target jika benar-benar perlu menyunting baris spesifik, dan hindari membaca ulang berkas yang sudah dipetakan."*

---

## 1. Ringkasan Tujuan & Konteks Arsitektur

### Akar Masalah yang Sudah Terukur
Saat guru bolak-balik antara halaman daftar kelas/siswa dan lembar input nilai (atau pratinjau cetak rapor), kuota seluler tersedot puluhan hingga ratusan MB per kelas karena 3 hal yang saling bertumpuk:

1. **`logo_base64` raksasa dikirim berulang-ulang dan gagal terkompresi `gzip` antar-elemen:**
   - Tabel `sekolahs` (`backend/internal/models/models.go:16-38`) menyimpan logo sebagai string base64 utuh (`logo_base64`):
     - Sekolah `1` (SMP): `107.826 B`
     - Sekolah `2` (SMA): `941.246 B`
     - Sekolah `3` (SD): `300.814 B`
   - Semua endpoint masal (`tahfiz-masal`, `tahsin-masal`, `tasmi-masal`, `rapor-diniyah-masal`, `keseharian-masal`) menyematkan objek `"sekolah"` penuh **di dalam setiap elemen array siswa** ($N\times$). Karena `gzip` (DEFLATE) di `backend/main.go:519` (`gziphandler.GzipHandler`) memiliki sliding window 32 KB sedangkan `logo_base64` berukuran `108–941 KB`, pengulangan logo antar-siswa **tidak terdeduplikasi oleh `gzip`**.
   - Ukuran wire nyata (terukur pada `siakad_dev`):
     - `/api/guru/kelas/1/tahfiz-masal?rombel=A` (SMP 29 siswa): `2.409.035 B` (~`2,30 MB` gzip) vs `/nilai` kelas yang sama hanya `24.163 B` (`23,60 KB` gzip).
     - `/api/guru/kelas/14/tahfiz-masal?rombel=A` (SD 26 siswa): `5.895.822 B` (~`5,62 MB` gzip) vs `/nilai` hanya `699 B`. Tanpa filter rombel (53 siswa): `12.018.112 B` (~`11,46 MB` gzip).
     - `/api/guru/kelas/4/tahfiz-masal?rombel=A` (SMA 17 siswa): `10.771.175 B` (~`10,27 MB` gzip). Tanpa filter rombel (31 siswa): `19.627.744 B` (~`18,72 MB` gzip).
     - `tahsin-masal`, `tasmi-masal`, `rapor-diniyah-masal`, `keseharian-masal`: `2,28 MB – 10,26 MB` gzip per request.
     - Bahkan endpoint **1 siswa** `GET /api/guru/siswa/{id}/nilai-tahsin`: `84.947 B` (~`83 KB` gzip) untuk SMP (dan hingga ~`617 KB` SMA) karena menyertakan `sekolah` penuh (`tahsin_handler.go:345,368`).
2. **Pemisahan route layout `(blank)` dan `+page@.svelte` memaksa `guru/+layout.svelte` unmount & remount tiap kali kembali:**
   - Halaman daftar `/guru/input-nilai/...` dan `/guru/rapor/...` ada di bawah `frontend/src/routes/guru/+layout.svelte`, sedangkan semua lembar input ada di `frontend/src/routes/(blank)/guru/...` dan pratinjau cetak memakai `+page@.svelte` (reset layout).
   - Tiap kali tombol **Kembali** ditekan, `guru/+layout.svelte` remount dan menembak ulang `GET /api/guru/me/profil` (`994 B`), `GET /api/guru/tahun-ajaran` (`499 B`), `refreshPresensiBanner()`, serta **`GET /api/guru/sekolah` (`940.206 B` / ~`918 KB` gzip untuk akun multi-jenjang karena ikut membawa semua `logo_base64`)**, ditambah memicu `startPrecache()` jika cooldown 10 menit di `sessionStorage` lewat atau sesi baru.
3. **Background Precacher & `localStorage` Penuh:**
   - `frontend/src/lib/offlinePrecacher.svelte.js:268` mengirim query `mata_pelajaran_id`, padahal `backend/internal/nilaiDiniyah/handler.go:77` membaca `mapel_diniyah_id`, sehingga setiap loop mapel mengunduh semua mapel kelas sekaligus.
   - `offlinePrecacher.svelte.js:395` me-loop seluruh rombel dengan `tahfiz-masal` (puluhan MB), dan menyimpan `siakad_offline_sekolahList` (`1,35 MB`) ke `localStorage` cepat memicu `QuotaExceededError`.

### Tujuan Utama
Memangkas konsumsi kuota bolak-balik input nilai & daftar kelas hingga **>95%** dengan:
1. Menghilangkan `logo_base64` dari seluruh respons per-siswa Tahsin, seluruh endpoint `*-masal`, dan endpoint list sekolah (`/api/guru/sekolah`, `/api/sekolah`), sambil tetap menyediakan `logo_base64` via endpoint detail `GET /api/guru/sekolah/{id}` (atau query opt-in `?include_logo=1` bila dibutuhkan per-item).
2. Mencegah re-fetch berulang `/api/guru/me/profil`, `/api/guru/sekolah`, dan `/api/guru/tahun-ajaran` saat `guru/+layout.svelte` remount dari navigasi balik SPA.
3. Memastikan Tab **Kop / Logo Rapor** dan seluruh halaman **Cetak Rapor** (individu maupun massal) tetap mengambil `logo_base64` 1× secara tepat tanpa putus.

---

## 2. Batasan Utama (Non-Negotiables)

Pelaksana **DILARANG** mengubah hal-hal berikut:
1. **UI & Alur Kerja Input Nilai:** Tab `Tahfiz`, `Tasmi'`, `Tahsin`, `Ujian Lulus Sekolah`, `Diniyah`, `Keseharian`, tampilan kartu kelas, daftar siswa, search/filter, dan navigasi **tidak boleh berubah**.
2. **Aturan Bisnis & Perhitungan Nilai:**
   - Perhitungan rata-rata, `total_poin`, `nilai_akhir`, `predikat`, pembulatan, kriteria penilaian, skala Tahsin, dan logika *multi-tahun ajaran* (`tahun_ajaran_id`) tidak boleh berubah.
   - Penguncian pilihan Juz (Tahfiz/Tasmi') dan penguncian Jilid Iqro 1–6 (Tahsin) tidak boleh berubah.
   - Mekanisme autosave antrean FIFO [`syncManager`](file:///home/muhammad-iqbal/projek/siakad-nawawi-be-fe-terbaru/frontend/src/lib/syncManager.svelte.js) dan [`flushAndLeaveSheet`](file:///home/muhammad-iqbal/projek/siakad-nawawi-be-fe-terbaru/frontend/src/lib/components/guru/tahfizSyncHelpers.js#L151-L165) saat klik **Kembali** tidak boleh diubah.
   - Kalkulasi status siswa (`Belum Dinilai` / `ungraded`, `Draft` / `draft`, `Sudah Dinilai` / `graded`) beserta filter & progress bar kelas tidak boleh berubah.
3. **Skema Database & Nilai Tersimpan:** Tidak ada perubahan tabel/kolom SQL atau migrasi DB.
4. **Cetak Rapor & Kop Surat:** Kop, logo sekolah, posisi/ukuran logo, dan teks kop surat pada semua halaman cetak rapor (individu & massal) maupun editor tab Kop/Logo wajib tetap tampil identik.
5. **Lingkup Deployment:** Kerjakan di lokal terlebih dahulu; verifikasi dengan test Go & build frontend sebelum melaporkan selesai.

---

## 3. Peta Berkas & Target Perubahan per Lapisan

### Lapisan 1 — Backend (Go)

#### 1.1 Helper Sanitasi `Sekolah` Tanpa `LogoBase64`
Buat helper kecil (mis. di package `models` atau `nilai` / `sekolah`) yang menyalin value `models.Sekolah` lalu mengosongkan `LogoBase64 = ""`.
* **PENTING:** Selalu buat salinan *value* (`copy := s; copy.LogoBase64 = ""`), **JANGAN PERNAH** memutasi pointer/objek yang berasal dari `cache.Instance` (`sekolah/handler.go:146-163`), karena `GetSekolahByIDHandler` (`GET /api/guru/sekolah/{id}`) menyimpan `models.Sekolah` di in-memory cache untuk cetak rapor & editor Kop.
* Tetap pertahankan field non-logo (`ID`, `NamaSekolah`, `Jenjang`, `Alamat`, `Email`, `Website`, `KepalaSekolah`, `Fitur`, `LogoX`, `LogoY`, `LogoSize`, `KopSurat`, `DividerThickness`) agar utilitas frontend (`extractSekolahKopConfig`, `shouldShowRombelInRapor`, `parseFiturList`) tetap bekerja normal.

#### 1.2 Endpoint Per-Siswa Tahsin (`nilai-tahsin` & `nilai-tahsin-v2`)
* **Target:** `backend/internal/nilai/tahsin_handler.go` — `GetNilaiTahsinBySiswaHandler` (baris `279–374`, respons JSON di baris `333–374`; dipakai juga oleh `GetNilaiTahsinV2BySiswaHandler` di `backend/internal/nilai/tahsin_v2_handler.go:5-7`).
* **Perubahan:**
  * Pada baris `316–317` dan blok respons baris `335–350` serta `358–373`: secara default kirim salinan `sekolah` dengan `LogoBase64 = ""`.
  * Opsional aman: bila query `?include_logo=true` atau `?include_logo=1` dikirim, sertakan `LogoBase64` utuh; jika tidak ada query tersebut (default untuk form input siswa), `LogoBase64` dikosongkan.
  * **Dampak ukuran:** `84.947 B` gzip (SMP) / `~617 KB` (SMA) turun menjadi **~1–2 KB**.
  * **Tetap dipertahankan utuh:** `siswa`, `nilai`, `details`, `indikator_list`, `jilid_list`, `is_configured`, `skor_min`, `skor_maks`, `scope`, `riwayat`, `kelas`, `tahun_ajaran`, `semester`, serta `sekolah` tanpa `logo_base64`.

#### 1.3 Endpoint List Sekolah (`/api/guru/sekolah` & `/api/sekolah`)
* **Target 1:** `backend/internal/guru/handler.go` — `writeGuruSekolahListResponse` (baris `400–421`) & `GetSekolahForGuruHandler` (baris `423–496`).
  * Kosongkan `LogoBase64` pada setiap item `list` sebelum encoding JSON, kecuali bila request memiliki query `?include_logo=true` / `1` (helper bisa menerima parameter atau langsung memanggil helper di `GetSekolahForGuruHandler` dengan membaca `r.URL.Query().Get("include_logo")`).
  * **Dampak ukuran:** `GET /api/guru/sekolah` turun dari `940.206 B` (~`918 KB` gzip) menjadi **~1–2 KB**.
* **Target 2:** `backend/internal/sekolah/handler.go` — `GetSekolahHandler` (baris `19–70`).
  * Sama: kosongkan `LogoBase64` pada `list` di `GET /api/sekolah` secara default kecuali `?include_logo=true` / `1`. (Halaman admin `frontend/src/routes/(dashboard)/institusi/+page.svelte` hanya memakai daftar info sekolah di `/api/sekolah`, tidak memakai `logo_base64` sama sekali).
* **TIDAK DIUBAH:** `GetSekolahByIDHandler` (`backend/internal/sekolah/handler.go:142-165`, terdaftar di `backend/main.go:334` sebagai `GET /api/guru/sekolah/{id}`) dan `UpdateRaporLogoHandler` (`backend/internal/sekolah/handler.go:178-225`, terdaftar di `main.go:515`) **tetap mengembalikan `models.Sekolah` lengkap dengan `logo_base64`** serta tetap menghapus cache `"sekolah_" + strconv.Itoa(sekolahID)` saat update.

#### 1.4 Endpoint Masal (`*-masal`) — Penyumbang 2,3–18,7 MB per Request
* **Target 1 (`tahfiz-masal` & `tahfiz-v2-masal`):** `backend/internal/nilai/tahfiz_handler_masal.go`
  * `loadMasalContextWithDefaultMapel` (baris `137–144`) dan/atau `buildMasalResultEntry` (baris `162–190`, tepatnya baris `180`: `"sekolah": ctx.sekolahByID[riwayat.SekolahID]`).
  * Kosongkan `LogoBase64` pada `ctx.sekolahByID` (kecuali bila eksplisit `?include_logo=true`, namun halaman cetak massal tetap harus memakai fetch sekolah 1× agar tidak menarik $N\times$ logo).
* **Target 2 (`tahsin-masal` & `tahsin-v2-masal`):** `backend/internal/nilai/tahsin_masal_handler.go`
  * Baris `99–118` (`buildTahsinMasalEntry`, baris `108`: `"sekolah": ctx.sekolahByID[riwayat.SekolahID]`) — ikut teratasi otomatis jika `loadMasalContextWithDefaultMapel` mengosongkan `LogoBase64`, karena `GetNilaiTahsinMasalHandler` (`L122`) memanggil `loadMasalContextWithDefaultMapel`.
* **Target 3 (`tasmi-masal` & `tasmi-v2-masal`):** `backend/internal/nilai/tasmi_handler_masal.go`
  * Baris `71–91` (`GetNilaiTasmiMasalHandler`, baris `77`: `"sekolah": ctx.sekolahByID[riwayat.SekolahID]`) — juga memakai `loadTahfizMasalContext` -> ikut teratasi otomatis bila ditangani di `loadMasalContextWithDefaultMapel`.
* **Target 4 (`rapor-diniyah-masal`):** `backend/internal/nilaiDiniyah/handler.go`
  * `GetRaporDiniyahMasalHandler` (baris `431–507`, query sekolah di baris `458–462`, loop siswa di baris `495–503`) memanggil `buildRaporDiniyahData` (`L510–560`, `"sekolah": sekolah` di `L555`).
  * Kosongkan `sekolah.LogoBase64 = ""` sebelum memanggil `buildRaporDiniyahData` di `GetRaporDiniyahMasalHandler` (sementara `GetRaporDiniyahHandler` individu di `L361–428` boleh dibiarkan utuh agar halaman cetak individu Diniyah tidak perlu diubah).
* **Target 5 (`keseharian-masal`):** `backend/internal/keseharian/finalisasi_handler_masal.go`
  * `GetRaporKeseharianMasalHandler` (baris `13–117`, query sekolah di baris `74–75`, append hasil di baris `102–113`). Catatan: selain mengosongkan `sekolah.LogoBase64 = ""`, opsional query sekolah cukup 1× sebelum loop (atau per cache map `sekolahID`) alih-alih di dalam loop `for _, riwayat := range riwayatList`. (`GetRaporSiswaHandler` individu di `finalisasi_handler.go:241-341` dibiarkan utuh agar cetak individu Keseharian tak berubah).

---

### Lapisan 2 — Frontend Helper & Sinkronisasi (`tahfizSyncHelpers.js`)

* **Target:** `frontend/src/lib/components/guru/tahfizSyncHelpers.js` (baris `101–220` & `280–363`, serta `56–100`).
* **Status & Tugas Pelaksana:**
  * `getTahfizStudentStatus` (`L56–84`), `hasPendingDetailInQueue` (`L106–116`), `hasPendingJuzInQueue` (`L118–127`), `flushAndLeaveSheet` (`L151–165`), `getPendingTahsinDetailMap` (`L280–292`), `getPendingTahsinJilid` (`L294–309`), dan `mapTahsinMasalStudentEntry` (`L311–363`) **tidak membaca `item.sekolah` atau `logo_base64`** — hanya membaca `item.siswa`, `item.nilai`, `item.details`, `item.sambung_ayat`, `item.indikator_list`, `item.jenis_penilaian`.
  * Pastikan seluruh caller di halaman kelas tetap memakai helper ini apa adanya agar kalkulasi status (`Sudah Dinilai`, `Draft`, `Belum Dinilai`) & penggabungan antrean offline (`syncManager.queue`) tetap identik. (Tambahkan unit check/verifikasi bila ada perubahan di halaman kelas).

---

### Lapisan 3 — Frontend Layout, Cache SPA, Daftar Kelas, & Precacher

#### 3.1 `guruState.svelte.js` & `guru/+layout.svelte` (Cegah Refetch Saat Kembali dari `(blank)` / `+page@.svelte`)
* **Target:**
  * `frontend/src/lib/guruState.svelte.js` (baris `1–58`)
  * `frontend/src/routes/guru/+layout.svelte` (baris `164–172` & `200–412`)
* **Perilaku saat ini:**
  * `$effect` di `guru/+layout.svelte:200-412` tidak memiliki guard apakah data global guru sudah dimuat pada sesi SPA yang sama; setiap remount langsung menembak `/api/guru/me/profil` (`L256`), `/api/guru/sekolah` (`L271`) [atau `/api/sekolah?limit=100` (`L204`) untuk admin], dan `/api/guru/tahun-ajaran` (`L350`), lalu `$effect` (`L164-172`) memanggil `startPrecache()`.
* **Target perubahan:**
  1. Tambahkan penanda cache sesi di `guruState` (mis. `lastSyncedAt = 0`, `lastSyncedUserKey = ''`, atau `isHydrated`) dan **reset di `guruState.reset()`** (`guruState.svelte.js:15-26`) agar logout/ganti akun selalu mengambil data baru.
  2. Di `$effect` `guru/+layout.svelte:200-412`: tentukan `currentUserKey = `${auth.role}:${auth.loggedInUser || ''}``. Jika `guruState.sekolahList.length > 0 && guruState.tahunList.length > 0` dan `guruState.lastSyncedUserKey === currentUserKey` dan belum lewat TTL (mis. 5–10 menit) — **skip fetch ulang `/api/guru/me/profil`, `/api/guru/sekolah` (`/api/sekolah?limit=100`), dan `/api/guru/tahun-ajaran`** saat layout remount akibat navigasi balik SPA!
     - Catatan edge-case: saat reload halaman penuh (F5 / buka baru), `guruState` di memori JS otomatis kosong (`sekolahList.length === 0`), sehingga fetch tetap berjalan normal pada load awal.
     - Catatan presensi banner: `$effect` `refreshPresensiBanner()` (`L139-143`, ~`230 B` total) boleh tetap jalan atau dibatasi dengan cooldown singkat.
  3. Di `$effect` `L164-172`: `startPrecache()` tetap diproteksi oleh cooldown `hasRecentPrecache(sessionKey)`, namun pindahkan penyimpanan timestamp cooldown-nya ke `localStorage` (lihat poin 3.3).

#### 3.2 Halaman Daftar Kelas Input Nilai (`tahfiz`, `tahsin`, `tasmi`)
* **Target:**
  * `frontend/src/routes/guru/input-nilai/tahfiz/kelas/[kelasId]/+page.svelte` (baris `57–161` & link `<a href>` baris `347–373`)
  * `frontend/src/routes/guru/input-nilai/tahsin/kelas/[kelasId]/+page.svelte` (baris `51–115`)
  * `frontend/src/routes/guru/input-nilai/tasmi/kelas/[kelasId]/+page.svelte` (baris `36–96`)
  * *(Info: `tahfiz-v2/kelas/[kelasId]`, `tahsin-v2/kelas/[kelasId]`, dan `tasmi-v2/kelas/[kelasId]` hanya merender `<RedirectRoute>`, tidak perlu diubah).*
* **Target perubahan:**
  * Di `tahfiz/kelas/[kelasId]/+page.svelte`: pertahankan SWR `localStorage` (`L62-75`, `L151-153`) + fetch `GET /api/guru/kelas/${kelasId}/tahfiz-masal` (`L94-97`). Karena `tahfiz-masal` di BE sudah tanpa `logo_base64`, refresh status setelah klik **Kembali** langsung menampilkan status terbaru siswa (`Sudah Dinilai` / `Draft` / `Belum Dinilai`) dengan ukuran puluhan KB saja (bukan 2,3–10,3 MB).
  * Di `tahsin/kelas/[kelasId]/+page.svelte`: tambahkan SWR `localStorage` ringan (pola key sama seperti `tahfiz`: `siakad_offline_tahsin_kelas_${kelasId}_${rombel}_${jenisPenilaian}_${tahunAjaranId || ''}_${semesterId || ''}`) sebelum & sesudah fetch `tahsin-masal` (`L67`) agar saat klik **Kembali** daftar siswa langsung muncul instan sambil menyinkronkan status terbaru tanpa `logo_base64`.
  * Di `tasmi/kelas/[kelasId]/+page.svelte`: sudah memakai `/api/guru/kelas/${kelasId}/nilai` (`L71`) + SWR `localStorage` (`L41-56`), **tidak perlu diubah**.

#### 3.3 Perbaikan Bug & Cooldown `offlinePrecacher.svelte.js`
* **Target:** `frontend/src/lib/offlinePrecacher.svelte.js`
  1. **Baris `268` (BUG query parameter Diniyah):** Ubah `'mata_pelajaran_id'` → `'mapel_diniyah_id'` agar cocok dengan backend [`GetNilaiDiniyahByKelasHandler`](file:///home/muhammad-iqbal/projek/siakad-nawawi-be-fe-terbaru/backend/internal/nilaiDiniyah/handler.go#L77).
  2. **Baris `27–71` & `13` (`PRECACHE_COOLDOWN_MS` & storage cooldown):**
     * Saat ini `getPrecacheSessionStorageKey` memakai `window.sessionStorage` dengan cooldown 10 menit, sehingga setiap buka tab baru / PWA di-restart OS HP langsung mendownload ulang semua data kelas.
     * Simpan timestamp selesai precache di `localStorage` (kunci mis. `siakad_precache_done_${sessionKey}`) dengan cooldown lebih wajar untuk mode kuota (mis. `60 * 60 * 1000` atau minimal bertahan lintas-tab di `localStorage`), dan tetap hapus kunci ini saat logout di `clearGuruSessionStorage()` (`guruState.svelte.js:48-55`) serta `clearPrecacheMemory()`.
  3. **Baris `395`:** Karena backend `tahfiz-masal` sudah tanpa `logo_base64`, loop Tahfiz di precacher otomatis turun drastis ukurannya; pastikan `safeSetLocalStorage` juga tidak menyimpan `sekolah` berlogo raksasa.

---

### Lapisan 4 — Frontend Konfigurasi Kop/Logo & Cetak Rapor (Menjaga Kop/Logo Tetap Berfungsi)

Karena `GET /api/guru/sekolah`, `*-masal`, dan `nilai-tahsin` tidak lagi membawa `logo_base64`, **6 berkas frontend** berikut WAJIB disesuaikan agar mengambil `logo_base64` 1× via `GET /api/guru/sekolah/${sekolahId}`:

1. **Konfigurasi Kop / Logo Rapor (`frontend/src/routes/guru/konfigurasi/+page.svelte`):**
   * Baris analisis: `20–22` (`selectedSekolah`), `275–348` (`$effect` & `loadKopLogoData`), `407–452` (`saveLogoSettings`), `1689–1692` (klik tab `'kop_logo'`), `3215` (render tab `'kop_logo'`).
   * **Perubahan:**
     * Buat helper `loadKopLogoDetail(sekolahId)` dengan cache map di memory komponen (mis. `sekolahDetailLogoCache` map `sekolahId -> detailObj`) yang hanya memanggil `GET ${apiUrl}/api/guru/sekolah/${sekolahId}` (`credentials: 'include'`) **saat `activeTab === 'kop_logo'`** (baik saat user klik tab Kop/Logo maupun saat sekolah/TA berganti sementara `activeTab === 'kop_logo'`).
     * Isi `customLogoUrl` (`L335`) dan parameter logo/kop dari detail sekolah berlogo tersebut; fallback ke `selectedSekolah` untuk properti non-logo.
     * Pada `saveLogoSettings()` (`L433-446`), perbarui juga entry `sekolahDetailLogoCache` agar perubahan tersimpan konsisten di sesi itu tanpa harus refetch.

2. **Rapor Cetak Individu Tahsin (`frontend/src/routes/(blank)/guru/rapor/tahsin/[siswa_id]/+page@.svelte`):**
   * Baris analisis: `23` (`sekolahId`), `31` (`sekolah`), `120–160` (`fetchTahsinWithVersionFallback` lalu `sekolah = body.sekolah` & `extractSekolahKopConfig`).
   * **Perubahan:** Setelah atau paralel dengan fetch nilai Tahsin, fetch 1× `${apiUrl}/api/guru/sekolah/${resolvedSekolahId}` (bila `resolvedSekolahId` ada) **atau** kirim `?include_logo=1` di query `nilai-tahsin` khusus halaman cetak individu ini (`L112-124`) agar `sekolah.logo_base64` terisi di cetak individu tanpa membebani halaman input nilai!

3. **4 Halaman Cetak Rapor Massal (`+page@.svelte`):**
   * `frontend/src/routes/(blank)/guru/rapor/diniyah/kelas/[kelas_id]/masal/+page@.svelte` (`L23`, `L85–127`)
   * `frontend/src/routes/(blank)/guru/rapor/ujian-tahfiz/kelas/[kelas_id]/masal/+page@.svelte` (`L30`, `L77–108`, `L131–148`)
   * `frontend/src/routes/(blank)/guru/rapor/keseharian/kelas/[kelas_id]/masal/+page@.svelte` (`L23`, `L84–105`)
   * `frontend/src/routes/(blank)/guru/rapor/tahsin/kelas/[kelas_id]/masal/+page@.svelte` (`L25`, `L169–185`)
   * **Perubahan:** Pada ke-4 halaman ini, **JANGAN** meminta `?include_logo=1` di endpoint `*-masal` (karena akan mengulang logo $N\times$). Sebagai gantinya, tambahkan 1× fetch `GET ${apiUrl}/api/guru/sekolah/${resolvedSekolahId}` (di mana `resolvedSekolahId = sekolahId || raporList[0]?.sekolah_id || raporList[0]?.sekolah?.id`, pola sama persis dengan `frontend/src/routes/guru/rapor/ujian-tahfiz/[siswaId]/+page@.svelte:139-151`) lalu berikan objek sekolah utuh (atau merge `{ ...raporSekolah, logo_base64: fullSekolah.logo_base64 }`) ke `extractSekolahKopConfig(...)`.

---

### Lapisan 5 — Berkas yang Ditetapkan Tidak Diubah Logikanya (Referensi Saja)
* `frontend/src/routes/(blank)/guru/input-nilai/[siswaId]/+page.svelte` (Tahfiz & Kelulusan — sudah ringan, autosave via `syncManager`)
* `frontend/src/routes/(blank)/guru/input-nilai-tasmi/[siswaId]/+page.svelte` (Tasmi' — sudah ringan, autosave via `syncManager`)
* `frontend/src/routes/(blank)/guru/input-nilai-tahsin/[siswaId]/+page.svelte` (Tahsin — logika input/Jilid/autosave `createTahsinSheetSync` tidak perlu diubah; hanya otomatis menerima respons API yang lebih kecil)
* `frontend/src/lib/components/guru/InputNilai.svelte` (L70–155 — navigasi tab & pilih kelas Paket Al-Qur'an tetap sama)
* `backend/internal/nilaiDiniyah/handler.go` (`GetRaporDiniyahHandler` L361–428) & `backend/internal/keseharian/finalisasi_handler.go` (`GetRaporSiswaHandler` L241–341) — endpoint per-1-siswa cetak individu, biarkan utuh agar tidak perlu mengubah halaman cetak individu Diniyah & Keseharian.

---

## 4. Kontrak Output & Acceptance Criteria

Implementasi dinyatakan memenuhi spesifikasi jika seluruh kriteria di bawah lulus:

1. **Ukuran Payload API Turun Drastis:**
   * `GET /api/guru/siswa/{siswa_id}/nilai-tahsin` (dan `-v2`) tanpa `?include_logo=1` **tidak menyertakan `logo_base64`** (field `sekolah.logo_base64 === ""`), ukuran wire gzip turun dari `~83–617 KB` menjadi skala beberapa KB (`< 5 KB`).
   * `GET /api/guru/kelas/{kelas_id}/tahfiz-masal`, `tahfiz-v2-masal`, `tahsin-masal`, `tahsin-v2-masal`, `tasmi-masal`, `tasmi-v2-masal`, `rapor-diniyah-masal`, dan `keseharian-masal` **tidak menyertakan `logo_base64`** di tiap elemen siswa.
   * `GET /api/guru/sekolah` dan `GET /api/sekolah` (list) **tidak menyertakan `logo_base64`** secara default (`~918 KB` gzip turun ke `< 5 KB`), sementara `GET /api/guru/sekolah/{id}` tetap mengembalikan `logo_base64` penuh.
2. **Alur Navigasi & Status Paket Al-Qur'an Tidak Berubah:**
   * Membuka `/guru/input-nilai/tahfiz/kelas/[kelasId]` (atau `tahsin` / `tasmi`) -> masuk ke lembar `[siswaId]` -> input nilai / pilih juz / pilih jilid -> klik **Kembali**:
     * Status siswa langsung ter-update akurat (`Belum Dinilai` / `Draft` / `Sudah Dinilai`) di daftar kelas & progress bar kelas.
     * `guru/+layout.svelte` **tidak** me-refetch `/api/guru/sekolah`, `/api/guru/me/profil`, dan `/api/guru/tahun-ajaran` berulang kali saat kembali dalam sesi SPA yang sama.
     * Tidak ada unduhan ulang `logo_base64` di sepanjang alur input nilai.
3. **Konfigurasi Kop / Logo Rapor & Cetak Rapor Tetap Berfungsi Normal:**
   * Di `/guru/konfigurasi`, saat membuka tab **Kop / Logo Rapor**, `logo_base64` terambil 1× untuk `selectedSekolah` yang aktif, pratinjau kop & logo tampil benar, dan simpan pengaturan berhasil (`PUT /api/guru/sekolah/{id}/rapor-logo`).
   * Pada 4 halaman cetak rapor massal (`diniyah`, `ujian-tahfiz`, `keseharian`, `tahsin`) dan 3 halaman cetak rapor individu (`diniyah`, `keseharian`, `tahsin`), logo & kop surat tetap tampil normal.
4. **Verifikasi Build & Test Lokal:**
   * `cd backend && go test ./...` lulus tanpa error.
   * `cd frontend && npm run check && npm run build` lulus tanpa error.
   * Pengukuran curl/HTTP ke endpoint backend lokal (`siakad_dev`) mengonfirmasi penghapusan `logo_base64` pada `/nilai-tahsin`, `*-masal`, dan `/api/guru/sekolah`, serta keberadaan `logo_base64` pada `/api/guru/sekolah/{id}`.
