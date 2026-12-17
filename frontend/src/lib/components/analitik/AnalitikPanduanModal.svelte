<script>
  import Icon from '$lib/components/ui/Icon.svelte';

  let {
    open = false,
    onClose = () => {},
    allowedModules = []
  } = $props();

  let hasMod = (key) => allowedModules.includes(key);
</script>

{#if open}
  <div class="guide-backdrop" role="dialog" aria-modal="true" aria-label="Panduan Raker Analitik Terpadu">
    <button
      type="button"
      class="guide-backdrop-hit"
      onclick={onClose}
      aria-label="Tutup panduan raker"
    ></button>

    <div class="guide-modal">
      <div class="guide-head">
        <div>
          <span class="guide-kicker">PANDUAN RAPAT KERJA (RAKER)</span>
          <h3>Cara Membaca &amp; Memakai Analitik Terpadu</h3>
        </div>
        <button type="button" class="guide-close" onclick={onClose} aria-label="Tutup">
          <Icon name="x" size={18} />
        </button>
      </div>

      <div class="guide-body">
        <div class="guide-flow">
          <h4>Alur Cepat Saat Memimpin Raker</h4>
          <ol>
            <li>
              <strong>Kunci Konteks Rapat:</strong> Pastikan <em>Jenjang</em> (SD/SMP/SMA) &amp;
              <em>Tahun Ajaran</em> di header atas sudah benar. Gunakan <strong>Semua Rombel</strong>
              untuk melihat kondisi umum jenjang, lalu ganti ke rombel spesifik (mis. <em>VII A</em>) saat
              membahas laporan per kelas.
            </li>
            <li>
              <strong>Bahas per Tab Pilar Aktif:</strong> Tab hanya menampilkan paket yang aktif di sekolah &amp;
              diizinkan untuk akun Anda. Pindahkan tab dari kiri ke kanan sebagai urutan agenda rapat.
            </li>
            <li>
              <strong>Bedah Santri Tanpa Pindah Halaman:</strong> Klik nama santri di tabel prioritas mana pun
              (atau tekan <strong>Profil OAA</strong>) untuk membuka rapor ringkas lintas pilar secara instan
              <strong>tanpa AI</strong>.
            </li>
          </ol>
        </div>

        <div class="guide-cards">
          {#if hasMod('diniyah')}
            <div class="g-card accent-diniyah">
              <div class="g-title">1. Tab Diniyah — Diagram Per Kelas, KKM 65 &amp; Remidi</div>
              <ul>
                <li>
                  <strong>Tampilan Per Kelas Otomatis:</strong> Secara default grafik terpecah menjadi satu kartu
                  diagram per rombel (<em>VII A</em>, <em>VII B</em>, dst.) agar kelas yang turun tidak tertutup
                  rata-rata jenjang. Gunakan tombol <em>Per Rombel / Per Angkatan / Gabungan</em> di atas grafik.
                </li>
                <li>
                  <strong>Toggle Evaluasi PTS vs PAS:</strong> Pakai <em>Evaluasi PTS &amp; Remidi</em> di tengah
                  semester untuk melihat lonjakan/penurunan dari <strong>UH → Murni PTS → NA Remidi</strong>.
                  Pakai <em>PAS &amp; Nilai Rapor</em> saat rapat kenaikan/rapor akhir.
                </li>
                <li>
                  <strong>Cek Gap UH vs Ujian:</strong> Jika UH sangat tinggi tetapi Murni PTS jatuh di bawah garis
                  merah KKM 65, evaluasi ketepatan standar soal UH atau kesiapan ujian tulis kelas tersebut.
                </li>
                <li>
                  <strong>Evaluasi AI Opsional:</strong> Klik chip <em>Kelas [Tingkat]</em> di atas KPI jika butuh
                  histogram sebaran nilai &amp; evaluasi AI per mapel.
                </li>
              </ul>
            </div>
          {/if}

          {#if hasMod('tahsin') && hasMod('tahfiz')}
            <div class="g-card accent-alquran">
              <div class="g-title">Tab Al-Qur'an (Gabungan) — Audit Tuntas 100% Tahsin ∪ Tahfiz</div>
              <ul>
                <li>
                  <strong>Cek Status Sempurna (100%):</strong> Tab ini menggabungkan siswa jalur
                  <strong>Tahsin</strong> dan jalur <strong>Tahfiz Semester</strong> dalam satu tampilan
                  sehingga sekolah langsung tahu apakah seluruh siswa sudah punya nilai ujian Al-Qur'an.
                </li>
                <li>
                  <strong>Pantau Kelengkapan Per Rombel:</strong> Grafik batang bertumpuk membedakan porsi
                  siswa <em>Tahsin</em>, <em>Tahfiz</em>, <em>Ganda</em>, dan <em>Kosong</em> per kelas.
                </li>
                <li>
                  <strong>Tindak Lanjuti Siswa Kosong &amp; Ganda:</strong> Daftar di bawah menampilkan siswa
                  yang belum memiliki nilai di kedua jalur sama sekali, serta peringatan khusus jika ada siswa
                  tercatat di Tahsin sekaligus Tahfiz.
                </li>
              </ul>
            </div>
          {/if}

          {#if hasMod('tahsin')}
            <div class="g-card accent-tahsin">
              <div class="g-title">2. Tab Tahsin — Progres Input &amp; Klinik Per Jilid</div>
              <ul>
                <li>
                  <strong>Cek Kepatuhan Input Guru:</strong> Di layar <em>Overview</em>, bandingkan angka
                  <strong>Sudah Dinilai</strong> dengan <strong>Belum Dinilai (-)</strong> untuk menagih progres
                  penguji sebelum cetak rapor.
                </li>
                <li>
                  <strong>Klik Kartu Jilid (1–6):</strong> Masuk ke detail jilid untuk melihat urutan
                  <strong>Indikator Terlemah</strong> di paling atas.
                </li>
                <li>
                  <strong>Klik Bar Indikator atau Predikat:</strong> Kotak rincian kelas otomatis muncul
                  (mis. <em>VII B: 4 siswa</em>) agar raker langsung menunjuk kelas mana yang butuh pengulangan materi.
                </li>
              </ul>
            </div>
          {/if}

          {#if hasMod('tahfiz')}
            <div class="g-card accent-tahfiz">
              <div class="g-title">3. Tab Tahfiz &amp; Tasmi' — Sub-Modul &amp; Kualitas Bacaan</div>
              <ul>
                <li>
                  <strong>Pilah Program:</strong> Gunakan tombol <em>Tahfiz Semester</em>, <em>Ujian Kelulusan</em>,
                  <em>Sambung Ayat</em>, dan <em>Tasmi' Tahap 1–5</em> agar capaian hafalan reguler tidak
                  tercampur dengan ujian tahapan atau kelulusan.
                </li>
                <li>
                  <strong>Indikator Terlemah:</strong> Grafik menyesuaikan indikator &amp; skala resmi jenjang
                  (SD skala 0–5; SMP/SMA skala 0–100). Fokuskan target raker pada batang paling rendah.
                </li>
              </ul>
            </div>
          {/if}

          {#if hasMod('keseharian')}
            <div class="g-card accent-keseharian">
              <div class="g-title">4. Tab Keseharian — Pembiasaan Adab &amp; Frekuensi Kasus</div>
              <ul>
                <li>
                  <strong>Grafik Indikator Adab (0–100):</strong> Indikator berwarna merah/oranye di bagian bawah
                  menunjukkan kebiasaan santri yang paling lemah (mis. bahasa Arab/piket) untuk dijadikan program
                  perbaikan pekanan.
                </li>
                <li>
                  <strong>Pelanggaran vs Iqob:</strong> Fokuskan pembahasan raker pada <strong>jumlah kasus</strong>
                  pelanggaran terbanyak (bukan poin), lalu bandingkan dengan jumlah pelaksanaan <strong>Iqob</strong>
                  &amp; <strong>Pemutihan</strong> untuk melihat apakah pembinaan berjalan seimbang.
                </li>
                <li>
                  <strong>Tabel Prioritas Santri:</strong> Otomatis mengurutkan santri dengan <strong>jumlah kasus
                  pelanggaran terbanyak</strong> agar langsung dibahas pembinaannya bersama wali asrama/wali kelas.
                </li>
              </ul>
            </div>
          {/if}

          <div class="g-card accent-oaa">
            <div class="g-title">Profil Holistik "OAA" (Tanpa AI)</div>
            <p>
              Menampilkan gabungan seluruh pilar aktif satu santri (<strong>Al-Qur'an</strong>,
              <strong>Diniyah</strong>, <strong>Adab</strong>, dan <strong>Disiplin</strong>) secara instan
              dan gratis tanpa memakai kuota AI. Jika sekolah mengaktifkan Diniyah dan butuh catatan naratif,
              tombol <em>Analisis AI Diniyah</em> tetap tersedia secara opsional di dalam kartu Diniyah santri.
            </p>
          </div>
        </div>
      </div>

      <div class="guide-foot">
        <button type="button" class="btn-done" onclick={onClose}>Mengerti, Tutup Panduan</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .guide-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.5);
    backdrop-filter: blur(2px);
    z-index: 950;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 1rem;
  }
  .guide-backdrop-hit {
    position: absolute;
    inset: 0;
    border: none;
    background: transparent;
  }
  .guide-modal {
    position: relative;
    z-index: 1;
    width: min(760px, 100%);
    max-height: 90vh;
    background: #ffffff;
    border-radius: 14px;
    box-shadow: 0 20px 45px rgba(15, 23, 42, 0.22);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
  .guide-head {
    padding: 1rem 1.25rem;
    border-bottom: 1px solid #e2e8f0;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }
  .guide-kicker {
    font-size: 0.72rem;
    font-weight: 700;
    letter-spacing: 0.05em;
    color: #4338ca;
  }
  .guide-head h3 {
    margin: 0.15rem 0 0;
    font-size: 1.1rem;
    color: #0f172a;
  }
  .guide-close {
    border: 1px solid #e2e8f0;
    background: #f8fafc;
    color: #334155;
    width: 34px;
    height: 34px;
    border-radius: 8px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }
  .guide-body {
    padding: 1rem 1.25rem;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 0.9rem;
  }
  .guide-flow {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    padding: 0.9rem 1rem;
  }
  .guide-flow h4 {
    margin: 0 0 0.5rem;
    font-size: 0.92rem;
    color: #0f172a;
  }
  .guide-flow ol {
    margin: 0;
    padding-left: 1.15rem;
    font-size: 0.83rem;
    color: #334155;
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    line-height: 1.5;
  }
  .guide-cards {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }
  .g-card {
    border: 1px solid #e2e8f0;
    border-left-width: 4px;
    border-radius: 10px;
    padding: 0.85rem 1rem;
    background: #ffffff;
  }
  .accent-diniyah { border-left-color: #4338ca; }
  .accent-alquran { border-left-color: #047857; }
  .accent-tahsin { border-left-color: #0f766e; }
  .accent-tahfiz { border-left-color: #b45309; }
  .accent-keseharian { border-left-color: #6d28d9; }
  .accent-oaa { border-left-color: #0f172a; background: #f8fafc; }

  .g-title {
    font-size: 0.88rem;
    font-weight: 700;
    color: #0f172a;
    margin-bottom: 0.4rem;
  }
  .g-card ul {
    margin: 0;
    padding-left: 1.1rem;
    font-size: 0.82rem;
    color: #334155;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    line-height: 1.48;
  }
  .g-card p {
    margin: 0;
    font-size: 0.82rem;
    color: #334155;
    line-height: 1.5;
  }
  .guide-foot {
    padding: 0.8rem 1.25rem;
    border-top: 1px solid #e2e8f0;
    background: #f8fafc;
    display: flex;
    justify-content: flex-end;
  }
  .btn-done {
    border: none;
    background: #0f766e;
    color: #ffffff;
    border-radius: 8px;
    padding: 0.5rem 1rem;
    font-size: 0.83rem;
    font-weight: 600;
    cursor: pointer;
  }
</style>
