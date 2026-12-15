<script>
  import Icon from '$lib/components/ui/Icon.svelte';

  const sections = [
    { id: 'langkah-awal', label: '1. Langkah Awal' },
    { id: 'absensi-guru', label: '2. Absensi Harian' },
    { id: 'konfigurasi', label: '3. Konfigurasi Awal' },
    { id: 'input-nilai', label: '4. Input Nilai' },
    { id: 'rapor', label: '5. Catatan & Cetak Rapor' },
    { id: 'fitur-lain', label: '6. Analitik & Log' },
    { id: 'offline-sync', label: '7. Offline & Sinkronisasi' },
    { id: 'faq', label: '8. Kendala Umum' }
  ];

  const faqItems = [
    {
      q: 'Kenapa beberapa menu (seperti Konfigurasi, Diniyah, atau Kelola Absensi) tidak muncul?',
      a: 'Menu di Portal Guru mengikuti hak akses yang diberikan Admin pada masing-masing jenjang sekolah. Periksa pilihan Jenjang di header atas, lalu cek daftar izin Anda pada menu Profil Saya bagian "Hak Akses Anda".'
    },
    {
      q: 'Kenapa daftar kelas atau siswa terlihat kosong?',
      a: 'Pastikan pil Jenjang Sekolah dan Tahun Ajaran / Semester di header atas sudah sesuai dengan periode aktif tempat Anda mengajar. Jika masih kosong, hubungi Admin untuk memastikan siswa sudah dimasukkan ke rombel kelas pada tahun ajaran tersebut.'
    },
    {
      q: 'Bagaimana jika tombol Absen Masuk / Pulang gagal atau lokasi tidak terbaca?',
      a: 'Pastikan Anda telah menyetujui izin akses Lokasi (GPS) browser untuk aplikasi ini dan perangkat berada di dalam radius area sekolah yang ditentukan.'
    },
    {
      q: 'Apakah aplikasi bisa dibuka dan dipakai dari HP saat mengajar?',
      a: 'Ya. Seluruh halaman absensi, input nilai, pengisian catatan massal, hingga pratinjau rapor menyesuaikan layar HP secara otomatis melalui navigasi bawah maupun tombol menu kiri atas.'
    }
  ];

  let openFaq = $state(0);

  function scrollToSection(id) {
    if (typeof document === 'undefined') return;
    const el = document.getElementById(id);
    if (el) {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  }
</script>

<svelte:head>
  <title>Panduan Guru - SIAKAD</title>
</svelte:head>

<div class="panduan-container">
  <header class="page-header">
    <p class="eyebrow">Panduan Portal Guru</p>
    <h1 class="page-title">Mulai Menggunakan Aplikasi untuk Pertama Kali</h1>
    <p class="page-subtitle">
      Alur ringkas dan berurutan mulai dari menyiapkan akun, absensi harian, mengatur materi, mengisi
      nilai siswa, hingga mencetak rapor.
    </p>
  </header>

  <nav class="quick-nav" aria-label="Daftar isi panduan guru">
    {#each sections as item (item.id)}
      <button type="button" class="quick-pill" onclick={() => scrollToSection(item.id)}>
        {item.label}
      </button>
    {/each}
  </nav>

  <div class="flow-banner">
    <div class="flow-icon">
      <Icon name="clipboard" size={20} />
    </div>
    <div>
      <strong>Urutan Kerja Ideal Guru:</strong>
      <span>
        Cek Jenjang &amp; Semester di Header → Absen Harian di Beranda → Cek Konfigurasi Awal
        Semester → Input Nilai Selama Semester → Isi Catatan &amp; Cetak Rapor.
      </span>
    </div>
  </div>

  <div class="content-section">
    <!-- 1. LANGKAH AWAL -->
    <section id="langkah-awal" class="card">
      <div class="step-badge">1</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="grid" size={20} class="title-icon" />
          <h2>Langkah Awal Setelah Login Pertama Kali</h2>
        </div>
        <p>
          Sebelum mulai membuka data kelas atau menginput nilai, pastikan tiga hal mendasar berikut
          sudah sesuai:
        </p>
        <ol class="step-list">
          <li>
            <strong>Pilih Jenjang Sekolah yang Benar:</strong> Perhatikan pil
            <span class="ui-chip">Jenjang: ...</span> di bagian atas (Header). Jika Anda mengajar di
            lebih dari satu unit (misalnya SD dan SMP), klik pil tersebut untuk berpindah jenjang.
          </li>
          <li>
            <strong>Pastikan Tahun Ajaran &amp; Semester Aktif:</strong> Di sebelah pil Jenjang terdapat
            pil <span class="ui-chip">Tahun Ajaran - Semester</span>. Seluruh data siswa, nilai, dan
            rapor mengikuti periode yang sedang aktif ini.
          </li>
          <li>
            <strong>Cek Profil &amp; Amankan Kata Sandi:</strong> Buka menu
            <strong>Profil Saya</strong> di bagian bawah sidebar untuk melihat hak akses fitur Anda
            serta mengganti password bawaan pada bagian <em>Ganti Password</em>.
          </li>
        </ol>
      </div>
    </section>

    <!-- 2. ABSENSI HARIAN -->
    <section id="absensi-guru" class="card">
      <div class="step-badge">2</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="clock" size={20} class="title-icon" />
          <h2>Rutinitas Harian: Absensi &amp; Pengajuan Izin</h2>
        </div>
        <div class="mini-grid">
          <div class="mini-box">
            <h3>Beranda — Absen Masuk &amp; Pulang</h3>
            <p>
              Halaman <strong>Beranda</strong> langsung menampilkan status presensi Anda hari ini.
              Tekan <strong>Catat Absen Masuk</strong> saat tiba di sekolah dan
              <strong>Catat Absen Pulang</strong> saat selesai bertugas. Izinkan akses lokasi (GPS)
              browser agar radius area sekolah terbaca.
            </p>
          </div>
          <div class="mini-box">
            <h3>Menu Riwayat &amp; Izin</h3>
            <p>
              Gunakan tab <strong>Riwayat Kehadiran</strong> untuk memantau rekap jam masuk dan
              pulang. Jika berhalangan hadir (Izin/Sakit), ajukan melalui tab
              <strong>Pengajuan Izin</strong> dan pantau status persetujuannya di halaman yang sama.
            </p>
          </div>
        </div>
        <p class="note-line">
          <Icon name="calendar" size={15} />
          <span>
            <strong>Catatan Khusus:</strong> Menu <strong>Kelola Absensi</strong> hanya muncul bagi
            guru yang diberi wewenang sebagai manajer presensi untuk memantau atau membuat rekap
            absensi bulanan seluruh guru.
          </span>
        </p>
      </div>
    </section>

    <!-- 3. KONFIGURASI AWAL -->
    <section id="konfigurasi" class="card">
      <div class="step-badge">3</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="settings" size={20} class="title-icon" />
          <h2>Persiapan Awal Semester: Menu Konfigurasi</h2>
        </div>
        <p>
          Jika Anda memiliki akses ke menu <strong>Konfigurasi</strong>, lakukan penyesuaian berikut
          di awal semester <em>sebelum</em> mulai menilai atau mencetak rapor:
        </p>
        <ul class="feature-list">
          <li>
            <strong>Tahfiz &amp; Tasmi':</strong> Tentukan <em>Target Ujian Lulus Sekolah</em>, rentang
            <em>Predikat Nilai Rapor</em> (Mumtaz, Jayyid Jiddan, dst.), dan kelola status aktif
            <em>Daftar Surah (30 Juz)</em>.
          </li>
          <li>
            <strong>Indikator Tahsin:</strong> Periksa atau sesuaikan indikator penilaian bacaan per
            jilid Iqro.
          </li>
          <li>
            <strong>Mapel Diniyah &amp; Keseharian:</strong> Kelola daftar mata pelajaran Diniyah,
            indikator Keseharian, daftar poin Pelanggaran, poin pengurangan Iqob, serta kriteria
            penilaian masing-masing.
          </li>
          <li>
            <strong>Kop &amp; Logo Rapor:</strong> Aktifkan/nonaktifkan tampilan nama rombel di biodata
            rapor, unggah logo sekolah, atur posisi dan tebal garis kop, serta sesuaikan baris teks
            kop surat (ukuran, warna, tebal, miring/<em>italic</em>, dan jarak spasi atas/bawah
            termasuk angka minus) sambil melihat pratinjau A4 langsung.
          </li>
        </ul>
      </div>
    </section>

    <!-- 4. INPUT NILAI -->
    <section id="input-nilai" class="card">
      <div class="step-badge">4</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="edit" size={20} class="title-icon" />
          <h2>Mengisi Nilai Siswa: Menu Input Nilai</h2>
        </div>
        <p>
          Buka menu <strong>Input Nilai</strong>, pilih bidang di bilah tab atas
          (<strong>Al-Qur'an</strong>, <strong>Diniyah</strong>, atau <strong>Keseharian</strong>),
          lalu pilih <strong>Kelas &amp; Rombel</strong> yang Anda ampu:
        </p>
        <div class="module-list">
          <div class="module-item">
            <span class="module-tag">Al-Qur'an</span>
            <div>
              <strong>Ujian Tahfiz, Ujian Tahsin, Ujian Tasmi', &amp; Ujian Lulus Sekolah</strong>
              <p>
                Berpindah antar-jenis ujian melalui tab di bagian atas halaman. Pada
                <em>Ujian Tahfiz</em> pilih juz yang diujikan per siswa; pada <em>Ujian Tahsin</em>
                pilih jilid Iqro aktif; sedangkan pada <em>Ujian Tasmi'</em> nilai dapat dicatat
                bertahap (Tahap 1, Tahap 2, dst.). Perubahan skor tersimpan otomatis saat diketik.
              </p>
            </div>
          </div>
          <div class="module-item">
            <span class="module-tag">Diniyah</span>
            <div>
              <strong>Nilai Mata Pelajaran Diniyah</strong>
              <p>
                Pilih kelas lalu mata pelajaran yang diampu. Anda dapat mengisi nilai UH (jumlah
                kolom UH bisa disesuaikan), Murni PTS, Remidi PTS, dan PAS langsung di tabel atau
                memakai template Excel yang disediakan.
              </p>
            </div>
          </div>
          <div class="module-item">
            <span class="module-tag">Keseharian</span>
            <div>
              <strong>Poin Keseharian serta Pelanggaran &amp; Iqob</strong>
              <p>
                Gunakan tab <strong>Poin Keseharian</strong> untuk mengisi/merekap nilai perilaku
                harian per kelas, dan tab <strong>Pelanggaran &amp; Iqob</strong> untuk mencatat
                pelanggaran beserta iqob penebus poinnya per siswa.
              </p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 5. RAPOR -->
    <section id="rapor" class="card">
      <div class="step-badge">5</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="fileText" size={20} class="title-icon" />
          <h2>Mengisi Catatan &amp; Mencetak Rapor</h2>
        </div>
        <p>Setelah seluruh nilai masuk di akhir semester, buka menu <strong>Rapor</strong>:</p>
        <ol class="step-list">
          <li>
            <strong>Pilih Jenis Rapor &amp; Kelas:</strong> Pilih jenis rapor yang ingin diterbitkan,
            lalu pilih kelas/rombel. Kartu siswa menampilkan status nilai (misalnya jilid/juz/mapel
            serta rata-rata, atau label <em>Belum Ujian/Dinilai</em>). Gunakan kotak centang
            <strong>Hanya tampilkan siswa yang telah dinilai</strong> untuk menyaring cepat.
          </li>
          <li>
            <strong>Isi Catatan Sekaligus:</strong> Klik tombol
            <span class="ui-chip">Isi Catatan Masal</span> di kanan atas daftar siswa untuk menuliskan
            atau membuat catatan pembimbing/wali secara cepat untuk satu kelas sekaligus.
          </li>
          <li>
            <strong>Cetak Satuan atau Sekelas Penuh:</strong> Klik langsung kartu
            <strong>nama siswa</strong> untuk mencetak 1 rapor, atau tekan
            <span class="ui-chip green">Cetak Rapor Masal</span> <em>(tersedia selain Ujian Tasmi')</em> untuk
            mencetak sekelas sekaligus atau mengunduh satu file <code>.zip</code> berisi seluruh PDF
            siswa.
          </li>
          <li>
            <strong>Atur Tanggal &amp; Tanda Tangan Sebelum Print:</strong> Di bagian atas halaman
            cetak tersedia panel <em>Pengaturan Cetak</em> (Kota, Tanggal Rapor, Nama Pengesah, dan
            unggahan gambar tanda tangan beserta ukurannya). Tanda tangan tersimpan otomatis di
            browser perangkat Anda.
          </li>
        </ol>
      </div>
    </section>

    <!-- 6. ANALITIK & LOG -->
    <section id="fitur-lain" class="card">
      <div class="step-badge">6</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="barChart2" size={20} class="title-icon" />
          <h2>Pantau Perkembangan &amp; Raker: Analitik Terpadu &amp; Log Aktivitas</h2>
        </div>
        <p>
          Menu <strong>Analitik</strong> otomatis menampilkan tab sesuai paket aktif jenjang (SD/SMP/SMA)
          dan izin guru. Di dalamnya tersedia tombol <strong>Panduan Raker</strong> dan
          <strong>Profil OAA</strong> sebagai pegangan langsung saat rapat kerja.
        </p>
        <div class="mini-grid">
          <div class="mini-box">
            <h3>Diniyah (KKM 65 &amp; Remidi)</h3>
            <p>
              Gunakan switch <em>Evaluasi PTS &amp; Remidi</em> vs <em>PAS &amp; Nilai Rapor</em> untuk
              memantau gap UH → PTS/PAS dan efektivitas remidi. Klik chip <em>Kelas</em> di atas grafik jika
              perlu rincian histogram &amp; evaluasi AI per mapel.
            </p>
          </div>
          <div class="mini-box">
            <h3>Tahsin (Progres &amp; Detail Per Jilid)</h3>
            <p>
              Pantau progres penilaian guru (<em>Sudah Dinilai</em> vs <em>Belum Dinilai</em>), lalu klik kartu
              Jilid 1–6 dan klik batang indikator/predikat untuk melihat rincian kelas yang paling butuh pembinaan.
            </p>
          </div>
          <div class="mini-box">
            <h3>Tahfiz &amp; Tasmi'</h3>
            <p>
              Pilah data antara <em>Tahfiz Semester</em>, <em>Ujian Kelulusan</em>, <em>Sambung Ayat</em>,
              dan <em>Tasmi' Tahap 1–5</em> untuk menemukan indikator bacaan terlemah sesuai skala jenjang.
            </p>
          </div>
          <div class="mini-box">
            <h3>Keseharian &amp; Kedisiplinan</h3>
            <p>
              Menampilkan rata-rata indikator pembiasaan adab (0–100) serta <strong>jumlah kasus</strong>
              pelanggaran terbanyak, pelaksanaan iqob, pemutihan, dan daftar santri prioritas pembinaan.
            </p>
          </div>
          <div class="mini-box">
            <h3>Profil Holistik "OAA" (Tanpa AI)</h3>
            <p>
              Klik baris siswa di tabel mana pun atau tombol <em>Profil OAA</em> untuk membedah keseimbangan
              Al-Qur'an, Diniyah, Adab, dan Disiplin satu santri secara instan tanpa menggunakan kuota AI.
            </p>
          </div>
          <div class="mini-box">
            <h3>Log Aktivitas</h3>
            <p>
              Menampilkan riwayat perubahan nilai dan pengaturan yang dilakukan guru pada jenjang
              sekolah yang sama agar perubahan data mudah ditelusuri kapan saja.
            </p>
          </div>
        </div>
      </div>
    </section>

    <!-- 7. OFFLINE & SYNC -->
    <section id="offline-sync" class="card highlight-card">
      <div class="step-badge dark">7</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="wifiOff" size={20} class="title-icon blue" />
          <h2>Mode Offline (&ldquo;Anti-Mati Lampu&rdquo;) &amp; Aturan Aman Mengisi Nilai</h2>
        </div>
        <p>
          Saat Anda membuka Portal Guru dalam keadaan online, aplikasi otomatis mengunduh cache data
          kelas &amp; siswa (ditandai indikator hijau sementara di header) supaya halaman penilaian
          Tahfiz, Tasmi', Diniyah, dan Keseharian tetap bisa dibuka serta diisi meski internet
          putus.
        </p>

        <div class="warning-box">
          <strong>Aturan Emas — Hindari Nilai Saling Menimpa:</strong> Pastikan hanya ada
          <strong>SATU GURU</strong> yang menginput nilai untuk kelas dan mata pelajaran yang sama
          pada waktu bersamaan. Jika dua guru mengedit nilai siswa yang sama secara offline lalu
          online bergantian, data yang tersinkron paling akhir akan menimpa input sebelumnya
          (<em>Last-Write-Wins</em>).
        </div>

        <h3 class="sub-heading">Arti Indikator Sinkronisasi di Pojok Kanan Atas</h3>
        <div class="indicator-list">
          <div class="indicator-item">
            <span class="cloud-icon success"><Icon name="check" size={16} /></span>
            <div>
              <strong>Tidak Ada Badge Antrean (Online Normal)</strong>
              <p>Semua nilai dan perubahan sudah tersinkron dengan aman ke server pusat.</p>
            </div>
          </div>
          <div class="indicator-item">
            <span class="cloud-icon warning"><Icon name="cloud" size={16} /></span>
            <div>
              <strong>Badge Kuning (&ldquo;X antrean&rdquo;)</strong>
              <p>
                Ada perubahan yang tersimpan di perangkat dan menunggu dikirim. Ketuk badge tersebut
                untuk memicu kirim manual saat koneksi kembali stabil.
              </p>
            </div>
          </div>
          <div class="indicator-item">
            <span class="cloud-icon info"><Icon name="refreshCw" size={16} /></span>
            <div>
              <strong>Animasi Putar (&ldquo;Menyinkronkan X...&rdquo;)</strong>
              <p>
                Aplikasi sedang mengirimkan antrean ke server. Tunggu hingga selesai sebelum menutup
                tab browser.
              </p>
            </div>
          </div>
          <div class="indicator-item">
            <span class="cloud-icon offline"><Icon name="cloudOff" size={16} /></span>
            <div>
              <strong>Badge Merah (&ldquo;Offline&rdquo; / &ldquo;Sesi Berakhir&rdquo;)</strong>
              <p>
                Data tetap aman di perangkat. Jika muncul <em>Sesi Berakhir</em>, ketuk badge merah
                tersebut lalu pilih <strong>Login Tab Baru</strong> dan tekan
                <strong>Coba Sinkronkan</strong>. Hindari menekan Refresh (<code>F5</code>) berulang
                kali agar cache offline tidak diunduh ulang.
              </p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 8. FAQ -->
    <section id="faq" class="card">
      <div class="step-badge dark">8</div>
      <div class="card-content">
        <div class="card-title-row">
          <Icon name="helpCircle" size={20} class="title-icon" />
          <h2>Pertanyaan &amp; Kendala Umum Guru Baru</h2>
        </div>
        <div class="faq-list">
          {#each faqItems as item, idx (item.q)}
            <div class="faq-item" class:open={openFaq === idx}>
              <button
                type="button"
                class="faq-trigger"
                aria-expanded={openFaq === idx}
                onclick={() => (openFaq = openFaq === idx ? -1 : idx)}
              >
                <span>{item.q}</span>
                <span class="faq-chevron">
                  <Icon name="chevronDown" size={16} />
                </span>
              </button>
              {#if openFaq === idx}
                <p class="faq-answer">{item.a}</p>
              {/if}
            </div>
          {/each}
        </div>
      </div>
    </section>
  </div>
</div>

<style>
  .panduan-container {
    box-sizing: border-box;
    width: 100%;
    padding: 24px 16px 40px;
    max-width: 900px;
    margin: 0 auto;
    font-family: 'Inter', sans-serif;
  }

  .panduan-container *,
  .panduan-container *::before,
  .panduan-container *::after {
    box-sizing: border-box;
  }

  .page-header {
    margin-bottom: 20px;
    text-align: center;
  }

  .eyebrow {
    margin: 0 0 6px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: #0b7c3d;
  }

  .page-title {
    font-size: 26px;
    font-weight: 800;
    color: #0f172a;
    margin: 0 0 8px;
    line-height: 1.25;
  }

  .page-subtitle {
    color: #475569;
    font-size: 15px;
    line-height: 1.6;
    max-width: 660px;
    margin: 0 auto;
  }

  .quick-nav {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 8px;
    margin-bottom: 18px;
  }

  .quick-pill {
    background: #fff;
    border: 1px solid #cbd5e1;
    color: #334155;
    padding: 6px 12px;
    border-radius: 999px;
    font-size: 12.5px;
    font-weight: 600;
    font-family: inherit;
    cursor: pointer;
    transition: all 0.15s ease;
  }

  .quick-pill:hover {
    border-color: #0b7c3d;
    color: #0b7c3d;
    background: #ecfdf5;
  }

  .flow-banner {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    background: #ecfdf5;
    border: 1px solid #bbf7d0;
    border-radius: 12px;
    padding: 14px 16px;
    margin-bottom: 20px;
    font-size: 13.5px;
    color: #14532d;
    line-height: 1.5;
  }

  .flow-icon {
    width: 34px;
    height: 34px;
    border-radius: 9px;
    background: #0b7c3d;
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .content-section {
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .card {
    background: #fff;
    border-radius: 14px;
    padding: 22px;
    display: flex;
    gap: 18px;
    box-shadow: 0 1px 3px rgba(15, 23, 42, 0.05);
    border: 1px solid #e2e8f0;
    scroll-margin-top: 84px;
  }

  .highlight-card {
    border-color: #cbd5e1;
    background: #fcfcfd;
  }

  .step-badge {
    width: 38px;
    height: 38px;
    border-radius: 10px;
    background: #ecfdf5;
    border: 1px solid #bbf7d0;
    color: #0b7c3d;
    font-weight: 800;
    font-size: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .step-badge.dark {
    background: #eff6ff;
    border-color: #bfdbfe;
    color: #1d4ed8;
  }

  .card-content {
    flex: 1;
    min-width: 0;
  }

  .card-title-row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 10px;
  }

  :global(.title-icon) {
    color: #0b7c3d;
    flex-shrink: 0;
  }

  :global(.title-icon.blue) {
    color: #2563eb;
  }

  .card-content h2 {
    font-size: 17px;
    font-weight: 700;
    color: #0f172a;
    margin: 0;
  }

  .card-content p {
    color: #475569;
    font-size: 14px;
    line-height: 1.6;
    margin: 0 0 12px;
  }

  .card-content p:last-child {
    margin-bottom: 0;
  }

  .step-list,
  .feature-list {
    margin: 0;
    padding-left: 18px;
    color: #475569;
    font-size: 14px;
    line-height: 1.65;
  }

  .step-list li,
  .feature-list li {
    margin-bottom: 8px;
  }

  .step-list li:last-child,
  .feature-list li:last-child {
    margin-bottom: 0;
  }

  .ui-chip {
    display: inline-block;
    background: #f1f5f9;
    border: 1px solid #cbd5e1;
    color: #1e293b;
    padding: 1px 7px;
    border-radius: 6px;
    font-size: 12.5px;
    font-weight: 600;
  }

  .ui-chip.green {
    background: #ecfdf5;
    border-color: #bbf7d0;
    color: #065f46;
  }

  .mini-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }

  .mini-box {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    padding: 14px;
  }

  .mini-box h3 {
    margin: 0 0 6px;
    font-size: 14px;
    font-weight: 700;
    color: #0f172a;
  }

  .mini-box p {
    margin: 0;
    font-size: 13.5px;
    color: #475569;
    line-height: 1.55;
  }

  .note-line {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    margin-top: 12px !important;
    padding: 10px 12px;
    background: #fffbeb;
    border: 1px solid #fde68a;
    border-radius: 8px;
    color: #92400e !important;
    font-size: 13px !important;
  }

  .module-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .module-item {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 12px 14px;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
  }

  .module-tag {
    background: #0b7c3d;
    color: #fff;
    font-size: 11.5px;
    font-weight: 700;
    padding: 3px 9px;
    border-radius: 6px;
    white-space: nowrap;
    margin-top: 2px;
  }

  .flow-banner > div:last-child,
  .indicator-item > div,
  .module-item > div {
    min-width: 0;
  }

  .module-item > div > strong {
    display: block;
    font-size: 14px;
    color: #0f172a;
    margin-bottom: 3px;
  }

  .module-item p {
    margin: 0;
    font-size: 13.5px;
    color: #475569;
  }

  .warning-box {
    background: #fef2f2;
    border-left: 4px solid #ef4444;
    padding: 12px 14px;
    color: #991b1b;
    font-size: 13.5px;
    line-height: 1.55;
    border-radius: 0 8px 8px 0;
    margin-bottom: 14px;
  }

  .sub-heading {
    margin: 0 0 12px;
    font-size: 14.5px;
    font-weight: 700;
    color: #1e293b;
  }

  .indicator-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .indicator-item {
    display: flex;
    gap: 12px;
    align-items: flex-start;
  }

  .cloud-icon {
    width: 30px;
    height: 30px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .cloud-icon.success {
    background: #22c55e;
    color: #fff;
  }
  .cloud-icon.warning {
    background: #eab308;
    color: #fff;
  }
  .cloud-icon.info {
    background: #3b82f6;
    color: #fff;
  }
  .cloud-icon.offline {
    background: #ef4444;
    color: #fff;
  }

  .indicator-item > div > strong {
    display: block;
    color: #0f172a;
    font-size: 13.5px;
    margin-bottom: 2px;
  }

  .indicator-item p {
    margin: 0;
    font-size: 13px;
    color: #64748b;
  }

  .faq-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .faq-item {
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    overflow: hidden;
    background: #f8fafc;
  }

  .faq-item.open {
    background: #fff;
    border-color: #bbf7d0;
  }

  .faq-trigger {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 14px;
    background: transparent;
    border: none;
    text-align: left;
    font-family: inherit;
    font-size: 14px;
    font-weight: 600;
    color: #0f172a;
    cursor: pointer;
  }

  .faq-chevron {
    color: #64748b;
    display: flex;
    transition: transform 0.15s ease;
    flex-shrink: 0;
  }

  .faq-item.open .faq-chevron {
    transform: rotate(180deg);
    color: #0b7c3d;
  }

  .faq-answer {
    margin: 0 !important;
    padding: 0 14px 12px;
    font-size: 13.5px !important;
    color: #475569 !important;
    line-height: 1.6;
  }

  code {
    background: #e2e8f0;
    padding: 1px 5px;
    border-radius: 4px;
    font-size: 12px;
  }

  @media (max-width: 768px) {
    .panduan-container {
      padding-bottom: 96px;
    }
  }

  @media (max-width: 640px) {
    .panduan-container {
      padding: 16px 12px 96px;
    }
    .page-title {
      font-size: 21px;
    }
    .card {
      flex-direction: column;
      padding: 16px;
      gap: 12px;
    }
    .mini-grid {
      grid-template-columns: 1fr;
    }
    .module-item {
      flex-direction: column;
      gap: 6px;
    }
  }
</style>
