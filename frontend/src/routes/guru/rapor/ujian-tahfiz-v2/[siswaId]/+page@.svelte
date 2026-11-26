<script>
  import { onMount } from 'svelte';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import { goto } from '$app/navigation';
  import { page } from '$app/stores';
  import Icon from '$lib/components/ui/Icon.svelte';
  import RaporSignatures from '$lib/components/rapor/RaporSignatures.svelte';
  import KriteriaPenilaianBox from '$lib/components/rapor/KriteriaPenilaianBox.svelte';
  import RaporKopHeader from '$lib/components/rapor/RaporKopHeader.svelte';
  import RaporStudentForm from '$lib/components/rapor/RaporStudentForm.svelte';
  import {
    extractSekolahKopConfig,
    fetchPeriodLabels,
    formatJuzLabel,
    resolveSingleRaporFormData
  } from '$lib/components/rapor/raporUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || '1');
  let paramTaId = $derived($page.url.searchParams.get('tahun_ajaran_id') || '');
  let paramSemId = $derived($page.url.searchParams.get('semester_id') || '');


  let siswaId = $derived($page.params.siswaId);
  let customTanggalRapor = $state(
    new Date().toLocaleDateString('id-ID', {
      day: 'numeric',
      month: 'long',
      year: 'numeric'
    })
  );
  let customKota = $state('Palangka Raya');
  let customGuruPembimbing = $state('Ust. Muhammad Rasyid, S.Pd.I');
  let customSubJudul = $state("Evaluasi Pembelajaran Juz 30 (Juz 'Amma)");

  let sekolah = $state(null);
  let nilaiHeader = $state(null);
  let raporMeta = $state(null);
  let periodFallback = $state({ semesterLabel: '', tahunAjaranLabel: '' });
  let independentCatatan = $state('');
  let details = $state([]);
  let sambungAyat = $state([]);
  let kriteriaPenilaian = $state([]);
  let loading = $state(true);
  let error = $state('');

  let formInfo = $derived(
    resolveSingleRaporFormData(raporMeta, $page.url.searchParams, periodFallback, { sekolah })
  );
  let juzDiujikan = $derived(formatJuzLabel(nilaiHeader, details) || '-');

  // Dynamic Kop & Logo
  const DEFAULT_KOP_LINES = [
    { text: 'SMP ISLAM IMAM NAWAWI', color: '#000000', size: 18, bold: true },
    { text: 'Alamat Sekolah', color: '#000000', size: 12, bold: false }
  ];
  let kopConfig = $state(extractSekolahKopConfig(null, DEFAULT_KOP_LINES));

  // Local Signature Settings
  let ttdMusyrif = $state('');
  let ttdMusyrifSize = $state(100);

  $effect(() => {
    if (ttdMusyrifSize !== undefined) localStorage.setItem('ttdMusyrifSize_global', ttdMusyrifSize.toString());
  });

  function handleTtdMusyrif(e) {
    const file = e.target.files[0];
    if (!file) return;
    const reader = new FileReader();
    reader.onload = (event) => {
      ttdMusyrif = event.target.result;
      localStorage.setItem('ttdMusyrif_global', ttdMusyrif);
    };
    reader.readAsDataURL(file);
  }

  function clearTtdMusyrif() {
    ttdMusyrif = '';
    localStorage.removeItem('ttdMusyrif_global');
  }

  onMount(async () => {
    ttdMusyrif = localStorage.getItem('ttdMusyrif_global') || '';
    const mSize = localStorage.getItem('ttdMusyrifSize_global');
    if (mSize) ttdMusyrifSize = parseInt(mSize) || 100;

    await Promise.all([loadSekolah(), loadNilaiTahfizV2(), loadKonfigurasiTahfiz(), loadCatatanRapor()]);

    // If no data in v2, check if v1 has data and redirect
    if (!nilaiHeader && details.length === 0) {
      try {
        const params = new SvelteURLSearchParams({ jenis_penilaian: 'semester', mata_pelajaran: 'Tahfiz' });
        if (paramTaId) params.set('tahun_ajaran_id', paramTaId);
        if (paramSemId) params.set('semester_id', paramSemId);
        const v1Res = await fetch(`${apiUrl}/api/guru/siswa/${siswaId}/nilai-tahfiz?${params.toString()}`, { credentials: 'include' });
        if (v1Res.ok) {
          const v1Body = await v1Res.json();
          if (v1Body.nilai || (v1Body.details && v1Body.details.length > 0)) {
            const newPath = $page.url.pathname.replace('/rapor/ujian-tahfiz-v2/', '/rapor/ujian-tahfiz/');
            goto(`${newPath}?${$page.url.searchParams.toString()}`, { replaceState: true });
            return;
          }
        }
      } catch {}
    }

    loading = false;
  });

  async function loadCatatanRapor() {
    try {
      const params = new SvelteURLSearchParams({ jenis_rapor: 'tahfiz_v2' });
      if (sekolahId) params.set('sekolah_id', sekolahId);
      if (paramTaId) params.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.set('semester_id', paramSemId);
      const res = await fetch(`${apiUrl}/api/guru/siswa/${siswaId}/catatan-rapor?${params.toString()}`, {
        credentials: 'include'
      });
      if (res.ok) {
        const body = await res.json();
        if (body?.catatan) independentCatatan = body.catatan;
      }
    } catch {}
  }

  async function loadKonfigurasiTahfiz() {
    try {
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/konfigurasi-nilai-tahfiz`, {
        credentials: 'include'
      });
      if (res.ok) {
        const body = await res.json();
        kriteriaPenilaian = body.kriteria_penilaian || [];
      }
    } catch {
      // Use fallback if fails
    }
  }

  async function loadSekolah() {
    try {
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}`, {
        credentials: 'include'
      });
      if (res.ok) {
        sekolah = await res.json();
        kopConfig = extractSekolahKopConfig(sekolah, DEFAULT_KOP_LINES);
      }
    } catch {
      // Fallback: kop tetap tampil tanpa data
    }
  }

  async function loadNilaiTahfizV2() {
    try {
      const params = new SvelteURLSearchParams({
        jenis_penilaian: 'semester',
        mata_pelajaran: 'Tahfiz'
      });
      if (paramTaId) params.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.set('semester_id', paramSemId);
      const res = await fetch(
        `${apiUrl}/api/guru/siswa/${siswaId}/nilai-tahfiz-v2?${params.toString()}`,
        { credentials: 'include' }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal memuat data nilai tahfiz v2.');
      }
      const body = await res.json();
      raporMeta = body;
      nilaiHeader = body.nilai || null;
      if (!body?.tahun_ajaran?.nama_tahun || !(body?.semester?.nama_semester || body?.semester?.tipe_semester)) {
        periodFallback = await fetchPeriodLabels(apiUrl, paramTaId, paramSemId);
      }
      sambungAyat = body.sambung_ayat || body.nilai?.sambung_ayat || [];
      const rawDetails = body.details || [];

      if (nilaiHeader && nilaiHeader.juz_yang_diujikan) {
        const selectedJuz = nilaiHeader.juz_yang_diujikan
          .split(',')
          .map((s) => parseInt(s.trim()))
          .filter((n) => !isNaN(n));
        if (selectedJuz.length > 0) {
          if (selectedJuz.length === 1 && selectedJuz[0] === 30) {
            customSubJudul = "Evaluasi Pembelajaran Juz 30 (Juz 'Amma)";
          } else {
            customSubJudul = `Evaluasi Pembelajaran Juz ${selectedJuz.join(', ')}`;
          }
          try {
            const materiRes = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/materi-tahfiz`, {
              credentials: 'include'
            });
            if (materiRes.ok) {
              const materiData = await materiRes.json();
              const filteredMateri = materiData.filter((m) => selectedJuz.includes(m.juz));
              const detailMap = new Map(rawDetails.map((d) => [d.nama_materi, d]));
              details = filteredMateri.map((m) => {
                if (detailMap.has(m.nama_materi)) {
                  return detailMap.get(m.nama_materi);
                }
                return {
                  nama_materi: m.nama_materi,
                  juz: m.juz,
                  urutan: m.urutan,
                  skor_kelancaran: 0,
                  skor_tajwid: 0,
                  skor_makharijul_huruf: 0,
                  total_poin: 0
                };
              });
              return;
            }
          } catch {}
        }
      }

      details = rawDetails;
    } catch (err) {
      error = err.message || 'Gagal memuat data nilai tahfiz v2.';
    }
  }

  // V2: 3 kategori (kelancaran, tajwid, makharij), masing-masing 0-100
  // Total poin per materi = max 300
  let totalPoin = $derived(details.reduce((sum, d) => sum + (d.total_poin || 0), 0));
  let maxPoin = $derived(details.length * 300);

  let averageScore = $derived(
    nilaiHeader?.nilai_akhir != null
      ? Math.round(nilaiHeader.nilai_akhir)
      : details.length > 0
        ? Math.round((totalPoin / 3) / details.length)
        : 0
  );

  function getPredicate(score) {
    if (!kriteriaPenilaian || kriteriaPenilaian.length === 0) {
      if (score >= 90) return 'مُمْتَاز';
      if (score >= 80) return 'جَيِّد جِدًّا';
      if (score >= 70) return 'جَيِّد';
      if (score >= 60) return 'مَقْبُول';
      return 'رَاسِب';
    }

    for (const k of kriteriaPenilaian) {
      if (score >= k.min && score <= k.max) {
        return k.arab;
      }
    }
    return '';
  }

  function getPredikatSambungAyatLabel(pred) {
    if (pred === 'A') return 'Mumtaz';
    if (pred === 'B') return 'Jayyid Jiddan';
    if (pred === 'C') return 'Jayyid';
    if (pred === 'D') return 'Maqbul';
    return '';
  }

  function goBack() {
    goto(`/guru/rapor/ujian-tahfiz-v2`);
  }
</script>
<svelte:head>
  <meta name="viewport" content="width=850, user-scalable=yes">
</svelte:head>


<div class="no-print controls">
  <button type="button" class="btn-secondary" onclick={goBack}>
    <Icon name="arrowLeft" size={16} /> Kembali ke Daftar Siswa
  </button>
  <button type="button" class="btn-primary" onclick={() => window.print()} disabled={loading}>
    <Icon name="printer" size={16} /> Cetak Rapor
  </button>
</div>

<div
  class="settings-box no-print"
  style="max-width: 210mm; margin: 0 auto 1.5rem; background: white; padding: 1rem; border-radius: 8px; box-shadow: 0 4px 12px rgba(0,0,0,0.05); border: 1px solid #e2e8f0;"
>
  <h4 style="margin-top: 0;">Pengaturan Cetak (Tidak ikut terprint)</h4>
  <div
    style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem;"
  >
    <label
      style="display: flex; flex-direction: column; font-size: 0.85rem; font-weight: 600; color: #475569; gap: 0.25rem;"
    >
      Kota:
      <input type="text" class="form-input" bind:value={customKota} />
    </label>
    <label
      style="display: flex; flex-direction: column; font-size: 0.85rem; font-weight: 600; color: #475569; gap: 0.25rem;"
    >
      Tanggal Rapor (contoh: 21 Juni 2026):
      <input type="text" class="form-input" bind:value={customTanggalRapor} />
    </label>
    <label
      style="display: flex; flex-direction: column; font-size: 0.85rem; font-weight: 600; color: #475569; gap: 0.25rem;"
    >
      Guru Pembimbing Tahfiz:
      <input type="text" class="form-input" bind:value={customGuruPembimbing} />
    </label>
    <label
      style="display: flex; flex-direction: column; font-size: 0.85rem; font-weight: 600; color: #475569; gap: 0.25rem;"
    >
      Keterangan Evaluasi (Sub-Judul):
      <input type="text" class="form-input" bind:value={customSubJudul} />
    </label>
    <label
      style="display: flex; flex-direction: column; font-size: 0.85rem; font-weight: 600; color: #475569; gap: 0.25rem;"
    >
      Ttd Guru Pembimbing:
      <div style="display: flex; gap: 0.4rem; align-items: center;">
        <input type="file" class="form-input" style="flex: 1; min-width: 0;" accept="image/*" onchange={handleTtdMusyrif} />
        {#if ttdMusyrif}
          <button type="button" class="btn-clear-ttd" onclick={clearTtdMusyrif}>Hapus Ttd</button>
        {/if}
      </div>
    </label>
    <label
      style="display: flex; flex-direction: column; font-size: 0.85rem; font-weight: 600; color: #475569; gap: 0.25rem;"
    >
      Ukuran Ttd Guru Pembimbing ({ttdMusyrifSize}%):
      <input type="range" min="10" max="300" class="form-input" bind:value={ttdMusyrifSize} />
    </label>
  </div>
</div>

<div class="page">
  <div>
    <div class="report-header">
      <!-- Dynamic Header from Konfigurasi -->
      <RaporKopHeader {...kopConfig} />
      <div class="report-title">
        <h2>RAPOR HAFALAN AL-QUR'AN</h2>
        <h3>{customSubJudul}</h3>
      </div>
    </div>

    {#if error}
      <div class="alert-error">{error}</div>
    {/if}

    {#if loading}
      <div class="loading-state">Memuat data rapor...</div>
    {:else}
      <RaporStudentForm
        useElementIds={true}
        nama={formInfo.nama}
        nisNisn={formInfo.nisNisn}
        kelas={formInfo.kelas}
        semester={formInfo.semester}
        tahunAjaran={formInfo.tahunAjaran}
        extraFields={[{ label: 'JUZ DIUJIKAN', value: juzDiujikan, bold: true }]}
        showPredicate={true}
        predicate={getPredicate(averageScore)}
      />

      {#if details.length > 0}
        <table id="tahfiz-table">
          <thead>
            <tr>
              <th rowspan="2">No</th>
              <th rowspan="2" class="text-left">Nama Surah</th>
              <th colspan="3">Kategori Penilaian</th>
              <th rowspan="2">Total Poin</th>
            </tr>
            <tr>
              <th class="col-kategori">Kelancaran</th>
              <th class="col-kategori">Tajwid</th>
              <th class="col-kategori">Makharij</th>
            </tr>
          </thead>
          <tbody>
            {#each details as row, index (index)}
              <tr>
                <td>{index + 1}</td>
                <td class="text-left">{row.nama_materi}</td>
                <td>{row.skor_kelancaran ?? 0}</td>
                <td>{row.skor_tajwid ?? 0}</td>
                <td>{row.skor_makharijul_huruf ?? 0}</td>
                <td>{row.total_poin || 0}</td>
              </tr>
            {/each}
          </tbody>
          <tbody>
            <tr class="tfoot-row">
              <td colspan="5" class="tfoot-label">Total Poin Diperoleh</td>
              <td class="tfoot-value">{totalPoin} / {maxPoin}</td>
            </tr>
            <tr class="tfoot-row">
              <td colspan="5" class="tfoot-label">Rata-rata Nilai (Skala 100)</td>
              <td class="tfoot-value">{averageScore}</td>
            </tr>
          </tbody>
        </table>
      {:else}
        <div class="empty-state-message">
          <p>Belum ada data nilai tahfiz v2 untuk siswa ini.</p>
        </div>
      {/if}

      <!-- Wrapper Footer Rapor supaya tidak terpotong -->
      <div style="page-break-inside: avoid; break-inside: avoid;">
        {#if sambungAyat && sambungAyat.length > 0}
          <div class="sambung-ayat-report-section">
            <table class="sambung-ayat-table">
              <thead>
                <tr>
                  <th colspan="3" class="table-section-title">EVALUASI SAMBUNG AYAT (HAFALAN JUZ SEBELUMNYA)</th>
                </tr>
                <tr>
                  <th style="width: 45px; text-align: center;">No</th>
                  <th style="text-align: left;">Juz yang Diuji</th>
                  <th style="width: 200px; text-align: center;">Predikat</th>
                </tr>
              </thead>
              <tbody>
                {#each sambungAyat as sa, sIndex (sIndex)}
                  <tr>
                    <td style="text-align: center;">{sIndex + 1}</td>
                    <td style="text-align: left; font-weight: 600;">Juz {sa.juz}</td>
                    <td style="text-align: center;">
                      <strong>{sa.predikat}</strong>
                      {#if getPredikatSambungAyatLabel(sa.predikat)}
                        <span style="font-size: 11px; color: #475569; margin-left: 4px;">({getPredikatSambungAyatLabel(sa.predikat)})</span>
                      {/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}

        <!-- Catatan -->
        <div class="catatan-box">
          <p style="font-weight: 700; margin-bottom: 4px;">CATATAN:</p>
          <p style="white-space: pre-wrap;">{independentCatatan || nilaiHeader?.catatan || '-'}</p>
        </div>

        <div class="report-footer">
          <KriteriaPenilaianBox {kriteriaPenilaian} />
          <div class="signatures">
            <RaporSignatures
              variant="footer"
              dateElementId="print-date"
              leftTopLabel="Mengetahui,"
              leftTitle="Orang Tua / Wali Siswa"
              leftName="( ____________________ )"
              rightKota={customKota}
              rightTanggal={customTanggalRapor}
              rightTitle="Guru Pembimbing Tahfiz"
              rightName={`( ${customGuruPembimbing || '____________________'} )`}
              rightTtd={ttdMusyrif}
              rightTtdAlt="Ttd Musyrif"
              rightTtdSize={ttdMusyrifSize}
            />
          </div>
        </div>
      </div>
    {/if}
  </div>
</div>

<style>
  @import url('https://fonts.googleapis.com/css2?family=Aref+Ruqaa&family=Cinzel:wght@600&family=Inter:wght@400;600;700&display=swap');

  @page {
    size: A4;
    margin: 1cm;
  }

  :root {
    --print-width: 210mm;
    --print-height: 297mm;
  }

  :global(html) {
    background-color: #f3f4f6;
  }

  :global(body) {
    background-color: #f3f4f6;
    font-family: 'Inter', sans-serif;
    color: #000;
    margin: 0;
    padding: 0;
  }

  .form-input {
    padding: 0.5rem;
    border: 1px solid #cbd5e1;
    border-radius: 6px;
    font-family: inherit;
  }

  .controls {
    max-width: 210mm;
    margin: 1.25rem auto 1rem;
    padding: 0 0.25rem;
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.75rem;
  }

  .btn-clear-ttd {
    background: #fee2e2;
    color: #b91c1c;
    border: 1px solid #fecaca;
    border-radius: 6px;
    padding: 0.45rem 0.65rem;
    font-size: 0.78rem;
    font-weight: 700;
    cursor: pointer;
    white-space: nowrap;
  }
  .btn-clear-ttd:hover {
    background: #fecaca;
  }

  .btn-primary,
  .btn-secondary {
    border: none;
    border-radius: 0.5rem;
    padding: 0.625rem 1.25rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    cursor: pointer;
    box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
  }

  .btn-primary {
    background: #111827;
    color: #fff;
  }

  .btn-secondary {
    background: #f8fafc;
    color: #111827;
    border: 1px solid #d1d5db;
  }

  .loading-state {
    text-align: center;
    padding: 3rem 1rem;
    color: #64748b;
    font-size: 0.95rem;
    font-weight: 600;
  }

  .alert-error {
    margin: 0.75rem 0;
    padding: 1rem 1.2rem;
    border-radius: 0.5rem;
    color: #b91c1c;
    background: #fee2e2;
    border: 1px solid #fecaca;
    font-size: 0.875rem;
  }

  .empty-state-message {
    text-align: center;
    padding: 2rem;
    border: 1px dashed #cbd5e1;
    border-radius: 0.5rem;
    color: #64748b;
    font-size: 0.9rem;
    margin-bottom: 1.5rem;
  }

  .empty-state-message p {
    margin: 0;
  }

  .page {
    width: var(--print-width);
    min-height: var(--print-height);
    padding: 1cm !important;
    margin: 20px auto;
    background: white;
    box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    box-sizing: border-box;
    position: relative;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
  }

  .report-header {
    text-align: center;
    margin-bottom: 1.5rem;
  }

  .report-title {
    margin-bottom: 0.25rem;
  }

  .report-title h2 {
    margin: 0;
    font-size: 1.15rem;
    letter-spacing: 0.08em;
    font-weight: 700;
    text-transform: uppercase;
    color: #000;
    text-decoration: underline;
    text-underline-offset: 4px;
  }

  .report-title h3 {
    margin: 0.25rem 0 0;
    font-size: 0.95rem;
    font-weight: 600;
    color: #404040;
  }

  #tahfiz-table {
    width: 99.8%;
    border-collapse: collapse;
    font-size: 9.5pt;
    margin-bottom: 1.5rem;
    
  }

  #tahfiz-table th,
  #tahfiz-table td {
    border: 1px solid #000;
    padding: 4px 6px;
    text-align: center;
    color: #000;
  }

  #tahfiz-table th {
    background: #f9fafb;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    font-size: 8.5pt;
  }

  #tahfiz-table th.col-kategori {
    width: 15%;
    font-size: 7.5pt;
  }

  .tfoot-row td {
    border: 1px solid #000;
    padding: 5px 8px;
    font-weight: 700;
    background: #f9fafb;
  }

  .tfoot-label {
    text-align: right;
    font-size: 9pt;
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .tfoot-value {
    text-align: center;
    font-size: 10pt;
    font-weight: 800;
    color: #111827;
  }

  .text-left {
    text-align: left !important;
  }

  .sambung-ayat-report-section {
    margin-top: 14px;
    margin-bottom: 12px;
  }
  .sambung-ayat-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 8.5pt;
  }
  .sambung-ayat-table th, .sambung-ayat-table td {
    border: 1px solid #000;
    padding: 4px 8px;
  }
  .sambung-ayat-table th {
    background-color: #f1f5f9;
    font-weight: 700;
    text-transform: uppercase;
  }
  .table-section-title {
    background-color: #e2e8f0 !important;
    text-align: left;
    padding: 5px 8px !important;
    font-size: 8pt;
    letter-spacing: 0.5px;
  }

  .report-footer {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 1.25rem;
    margin-top: 1rem;
  }

  .catatan-box {
    margin-top: 1rem;
    margin-bottom: 0.5rem;
    border: 1px solid #000;
    padding: 0.5rem;
    min-height: 80px;
    font-size: 9pt;
  }
  .catatan-box p {
    margin: 0;
  }

  .signatures {
    width: 100%;
    font-size: 13.5px;
    text-align: center;
  }

  @media print {
    :global(html),
    :global(body) {
      background: white;
      margin: 0;
      padding: 0;
    }
    .page {
      margin: 0;
      padding: 0 !important;
      box-shadow: none;
      width: 100%;
      min-height: auto !important;
      height: auto !important;
    }
    .no-print {
      display: none !important;
    }
    thead {
      display: table-header-group;
    }
    tr {
      page-break-inside: avoid;
    }
  }

  
</style>
