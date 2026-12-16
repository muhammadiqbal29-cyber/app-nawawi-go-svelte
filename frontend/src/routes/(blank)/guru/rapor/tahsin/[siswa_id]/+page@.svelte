<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/stores';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';
  import RaporSignatures from '$lib/components/rapor/RaporSignatures.svelte';
  import RaporKopHeader from '$lib/components/rapor/RaporKopHeader.svelte';
  import RaporStudentForm from '$lib/components/rapor/RaporStudentForm.svelte';
  import KriteriaPenilaianBox from '$lib/components/rapor/KriteriaPenilaianBox.svelte';
  import { fetchTahsinWithVersionFallback } from '$lib/components/rapor/raporBrowserUtils.js';
  import {
    computeTahsinRaporSummary,
    extractSekolahKopConfig,
    fetchPeriodLabels,
    formatKelasLabel,
    formatNisNisn,
    formatSemesterLabel,
    formatTahunAjaranLabel
  } from '$lib/components/rapor/raporUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let siswaId = $derived($page.params.siswa_id);
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || '');
  let paramTaId = $derived($page.url.searchParams.get('tahun_ajaran_id') || '');
  let paramSemId = $derived($page.url.searchParams.get('semester_id') || '');

  let loading = $state(true);
  let error = $state('');

  let siswa = $state(null);
  let sekolah = $state(null);
  let riwayat = $state(null);
  let kelasObj = $state(null);
  let semester = $state(null);
  let tahunAjaran = $state(null);
  let nilaiHeader = $state(null);
  let details = $state([]);
  let allIndikators = $state([]);
  let kriteriaPenilaian = $state([]);
  let skorMaks = $state(100);
  let catatan = $state('');
  let periodFallback = $state({ semesterLabel: '', tahunAjaranLabel: '' });

  // Dynamic Print Settings
  let customKota = $state('');
  let customTanggalRapor = $state('');
  let customKepalaSekolah = $state('');
  let customGuruPenguji = $state('');

  // Kop & Logo
  let kopConfig = $state(extractSekolahKopConfig(null));

  // Local Signature Settings
  let ttdKepala = $state('');
  let ttdPenguji = $state('');
  let ttdKepalaSize = $state(100);
  let ttdPengujiSize = $state(100);

  onMount(() => {
    ttdKepala = localStorage.getItem('ttdKepala_global') || '';
    ttdPenguji = localStorage.getItem('ttdPenguji_tahsin_global') || localStorage.getItem('ttdMusyrif_global') || '';
    ttdKepalaSize = parseInt(localStorage.getItem('ttdKepalaSize_global')) || 100;
    ttdPengujiSize = parseInt(localStorage.getItem('ttdPengujiSize_tahsin_global')) || 100;
  });

  $effect(() => {
    if (ttdKepalaSize !== undefined) localStorage.setItem('ttdKepalaSize_global', ttdKepalaSize.toString());
    if (ttdPengujiSize !== undefined) localStorage.setItem('ttdPengujiSize_tahsin_global', ttdPengujiSize.toString());
  });

  function handleTtdKepala(e) {
    const file = e.target.files[0];
    if (!file) return;
    const reader = new FileReader();
    reader.onload = (event) => {
      ttdKepala = event.target.result;
      localStorage.setItem('ttdKepala_global', ttdKepala);
    };
    reader.readAsDataURL(file);
  }

  function clearTtdKepala() {
    ttdKepala = '';
    localStorage.removeItem('ttdKepala_global');
  }

  function handleTtdPenguji(e) {
    const file = e.target.files[0];
    if (!file) return;
    const reader = new FileReader();
    reader.onload = (event) => {
      ttdPenguji = event.target.result;
      localStorage.setItem('ttdPenguji_tahsin_global', ttdPenguji);
    };
    reader.readAsDataURL(file);
  }

  function clearTtdPenguji() {
    ttdPenguji = '';
    localStorage.removeItem('ttdPenguji_tahsin_global');
    localStorage.removeItem('ttdMusyrif_global');
  }

  $effect(() => {
    if (siswaId) {
      loadData();
    }
  });

  async function loadData() {
    loading = true;
    error = '';
    try {
      const params = new SvelteURLSearchParams({
        mata_pelajaran: 'Tahsin',
        jenis_penilaian: 'semester',
        include_logo: '1'
      });
      if (sekolahId) params.append('sekolah_id', sekolahId);
      if (paramTaId) params.append('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.append('semester_id', paramSemId);

      const result = await fetchTahsinWithVersionFallback({
        apiUrl,
        pathV1: `/api/guru/siswa/${siswaId}/nilai-tahsin`,
        queryString: params.toString()
      });

      if (!result.ok) {
        throw new Error('Gagal memuat data rapor tahsin siswa');
      }

      const body = result.data;
      siswa = body.siswa || null;
      sekolah = body.sekolah || null;
      riwayat = body.riwayat || null;
      kelasObj = body.kelas || null;
      semester = body.semester || null;
      tahunAjaran = body.tahun_ajaran || null;
      if (!tahunAjaran?.nama_tahun || !(semester?.nama_semester || semester?.tipe_semester)) {
        periodFallback = await fetchPeriodLabels(apiUrl, paramTaId, paramSemId);
      }
      nilaiHeader = body.nilai || null;
      details = body.details || [];
      allIndikators = body.indikator_list || [];
      kriteriaPenilaian = Array.isArray(body.kriteria_penilaian) ? body.kriteria_penilaian : [];
      skorMaks = Number(body.skor_maks || nilaiHeader?.skor_maks || 100);

      // Setup Kop & Logo dari Sekolah
      if (sekolah) {
        kopConfig = extractSekolahKopConfig(sekolah, [
          {
            text: sekolah.nama_sekolah || 'SMP ISLAM IMAM NAWAWI',
            color: '#000000',
            size: 18,
            bold: true
          },
          {
            text: sekolah.alamat || 'Jl. Tjilik Riwut KM 8, Palangka Raya',
            color: '#000000',
            size: 12,
            bold: false
          }
        ]);
      }

      // Load Catatan Rapor khusus Tahsin
      const paramsCatatan = new SvelteURLSearchParams({
        jenis_rapor: 'tahsin'
      });
      if (sekolahId) paramsCatatan.append('sekolah_id', sekolahId);
      if (paramTaId) paramsCatatan.append('tahun_ajaran_id', paramTaId);
      if (paramSemId) paramsCatatan.append('semester_id', paramSemId);

      const resCatatan = await fetch(`${apiUrl}/api/guru/siswa/${siswaId}/catatan-rapor?${paramsCatatan.toString()}`, {
        credentials: 'include'
      });
      if (resCatatan.ok) {
        const catBody = await resCatatan.json();
        catatan = catBody.catatan || (nilaiHeader?.catatan || '');
      } else {
        catatan = nilaiHeader?.catatan || '';
      }
    } catch (err) {
      error = err.message || 'Gagal memuat data rapor';
    } finally {
      loading = false;
    }
  }

  // Active Iqro Jilid
  let activeJilid = $derived(nilaiHeader?.jilid || 1);

  // Indikator-indikator jilid aktif
  let currentIndikators = $derived(
    allIndikators
      .filter((ind) => ind.jilid === activeJilid)
      .sort((a, b) => (a.urutan || 0) - (b.urutan || 0))
  );

  let detailMap = $derived.by(() => {
    const map = {};
    for (const d of details) {
      map[d.kode] = d.nilai;
    }
    return map;
  });

  let summary = $derived(
    computeTahsinRaporSummary({
      indikators: currentIndikators,
      details,
      nilaiHeader,
      kriteriaPenilaian,
      skorMaks
    })
  );
  let totalPoin = $derived(summary.totalPoin);
  let nilaiAkhirCalculated = $derived(summary.nilaiAkhir);
  let predikatLabel = $derived(summary.predikat);
</script>

<svelte:head>
  <title>Rapor Ujian Tahsin - {siswa?.nama_lengkap || 'Siswa'}</title>
</svelte:head>

<div class="print-wrapper bg-gray-100 py-8 font-sans text-sm text-black min-h-screen">
  <!-- PRINT ACTIONS -->
  <div class="print-actions no-print">
    <button type="button" class="btn-back" onclick={() => goto('/guru/rapor/tahsin')}>
      <Icon name="chevronLeft" size={18} />
      Kembali
    </button>
    <button type="button" class="btn-print" onclick={() => window.print()} disabled={loading || !!error}>
      <Icon name="printer" size={18} />
      Cetak Rapor
    </button>
  </div>

{#if loading}
  <div class="flex justify-center items-center p-20 text-gray-500">
    <p>Memuat rapor tahsin siswa...</p>
  </div>
{:else if error}
  <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded m-8" style="max-width: 210mm; margin: 1.5rem auto;">
    <strong>Error:</strong> {error}
  </div>
{:else}
    <!-- PENGATURAN CETAK (NO PRINT) -->
    <div class="settings-box no-print">
      <h4 class="font-bold mb-2">Pengaturan Cetak (Tidak ikut terprint)</h4>
      <div class="settings-grid">
        <label>
          Kota:
          <input type="text" class="form-input" bind:value={customKota} placeholder="Contoh: Palangka Raya" />
        </label>
        <label>
          Tanggal Rapor:
          <input type="text" class="form-input" bind:value={customTanggalRapor} placeholder="Contoh: 21 Juni 2026" />
        </label>
        <label>
          Kepala Sekolah:
          <input type="text" class="form-input" bind:value={customKepalaSekolah} placeholder="Nama Kepala Sekolah" />
        </label>
        <label>
          Guru Penguji / Pembimbing:
          <input
            type="text"
            class="form-input"
            bind:value={customGuruPenguji}
            placeholder="Nama Guru Penguji"
          />
        </label>
        <label>
          Ttd Kepala Sekolah (Kanan):
          <div style="display: flex; gap: 0.4rem; align-items: center;">
            <input type="file" class="form-input" style="flex: 1; min-width: 0;" accept="image/*" onchange={handleTtdKepala} />
            {#if ttdKepala}
              <button type="button" class="btn-clear-ttd" onclick={clearTtdKepala}>Hapus</button>
            {/if}
          </div>
        </label>
        <label>
          Ukuran Ttd Kepala ({ttdKepalaSize}%):
          <input type="range" min="10" max="300" class="form-input" bind:value={ttdKepalaSize} />
        </label>
        <label>
          Ttd Penguji (Kiri):
          <div style="display: flex; gap: 0.4rem; align-items: center;">
            <input type="file" class="form-input" style="flex: 1; min-width: 0;" accept="image/*" onchange={handleTtdPenguji} />
            {#if ttdPenguji}
              <button type="button" class="btn-clear-ttd" onclick={clearTtdPenguji}>Hapus</button>
            {/if}
          </div>
        </label>
        <label>
          Ukuran Ttd Penguji ({ttdPengujiSize}%):
          <input type="range" min="10" max="300" class="form-input" bind:value={ttdPengujiSize} />
        </label>
      </div>
    </div>

    <!-- A4 CONTAINER (MIRIP RAPOR KESEHARIAN) -->
    <div class="a4-container" style="position:relative;">
      <!-- KOP SURAT -->
      <RaporKopHeader {...kopConfig} />

      <!-- TITLE SECTION -->
      <div class="title-section">
        <h3 class="title-main">RAPOR UJIAN TAHSIN AL-QUR'AN</h3>
        <p class="title-sub">METODE BACAAN IQRO (JILID {activeJilid})</p>
      </div>

      <!-- STUDENT INFO -->
      <RaporStudentForm
        useElementIds={true}
        nama={siswa?.nama_lengkap || '-'}
        nisNisn={formatNisNisn(siswa)}
        kelas={formatKelasLabel({ kelas: kelasObj, riwayat, sekolah })}
        semester={formatSemesterLabel(semester, periodFallback.semesterLabel || '-')}
        tahunAjaran={formatTahunAjaranLabel(tahunAjaran, periodFallback.tahunAjaranLabel || '-')}
        extraFields={[{ label: 'IQRO DIUJIKAN', value: `Jilid ${activeJilid}`, bold: true }]}
      />

      <!-- TABEL INDIKATOR PENILAIAN -->
      <div class="mb-4">
        <table class="rapor-table">
          <thead>
            <tr>
              <th class="w-12 text-center" style="width: 45px;">NO</th>
              <th>INDIKATOR PENILAIAN</th>
              <th class="w-24 text-center" style="width: 90px;">NILAI</th>
            </tr>
          </thead>
          <tbody>
            {#if currentIndikators.length > 0}
              {#each currentIndikators as ind, i (ind.id || ind.kode)}
                {@const score = detailMap[ind.kode]}
                <tr>
                  <td class="text-center">{i + 1}</td>
                  <td>
                    {ind.indikator}
                    {#if Number(ind.bobot_persen || 0) > 0}
                      <span style="font-size: 0.78em; color: #475569;">(Bobot {ind.bobot_persen}%)</span>
                    {/if}
                  </td>
                  <td class="text-center font-bold">
                    {score !== undefined && score !== null ? score : '-'}
                  </td>
                </tr>
              {/each}
            {:else}
              <tr>
                <td colspan="3" class="text-center py-4 text-gray-500">
                  Belum ada indikator yang terdaftar untuk Iqro {activeJilid}.
                </td>
              </tr>
            {/if}

            <!-- TOTAL POIN -->
            <tr class="font-bold bg-gray-50 print:bg-transparent">
              <td colspan="2" class="text-right pr-4">TOTAL POIN</td>
              <td class="text-center">{totalPoin}</td>
            </tr>

            <!-- NILAI AKHIR (0-100) -->
            <tr class="font-bold bg-gray-50 print:bg-transparent">
              <td colspan="2" class="text-right pr-4">NILAI AKHIR (SKALA 0–100)</td>
              <td class="text-center" style="font-size: 14px; color: black;">
                {nilaiAkhirCalculated}
              </td>
            </tr>

            <!-- PREDIKAT -->
            <tr class="font-bold bg-gray-50 print:bg-transparent">
              <td colspan="2" class="text-right pr-4">PREDIKAT</td>
              <td class="text-center" style="font-size: 14px; color: black;">
                {predikatLabel}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- CATATAN GURU PEMBIMBING -->
      <div class="catatan-box">
        <strong style="display: block; margin-bottom: 4px; font-size: 13px;">
          CATATAN / EVALUASI GURU PEMBIMBING:
        </strong>
        <p style="margin: 0; line-height: 1.5; font-size: 13px; min-height: 40px; white-space: pre-wrap;">
          {catatan || '-'}
        </p>
      </div>

      <div style="margin-top: 12px;">
        <KriteriaPenilaianBox {kriteriaPenilaian} />
      </div>

      <!-- TANDA TANGAN (SIGNATURES) -->
      <RaporSignatures
        variant="full"
        fontSize="13.5px"
        paddingX="12px"
        cellPaddingX="12px"
        marginTop="32px"
        sigSpaceHeight="75px"
        leftTitle="Guru Penguji / Pembimbing,"
        leftName={customGuruPenguji || '( .................................................... )'}
        leftTtd={ttdPenguji}
        leftTtdAlt="Ttd Penguji"
        leftTtdSize={ttdPengujiSize}
        rightKota={customKota}
        rightTanggal={customTanggalRapor}
        rightPreTitle="Mengetahui,"
        rightTitle="Kepala Sekolah,"
        rightName={customKepalaSekolah || '____________________'}
        rightTtd={ttdKepala}
        rightTtdAlt="Ttd Kepala Sekolah"
        rightTtdSize={ttdKepalaSize}
      />
    </div>
{/if}
</div>

<style>
  :global(body) {
    background-color: #f3f4f6;
    margin: 0;
  }

  .print-actions {
    display: flex;
    justify-content: center;
    flex-wrap: wrap;
    gap: 1rem;
    align-items: center;
    max-width: 210mm;
    margin: 0 auto 1.5rem;
    padding: 0 0.75rem;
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

  .btn-back {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    background: #4b5563;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.6rem 1.5rem;
    font-weight: 700;
    font-size: 0.95rem;
    cursor: pointer;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    transition: all 0.2s;
  }
  .btn-back:hover {
    background: #374151;
  }

  .btn-print {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    background: #2563eb;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.6rem 1.5rem;
    font-weight: 700;
    font-size: 0.95rem;
    cursor: pointer;
    box-shadow: 0 4px 12px rgba(37, 99, 235, 0.3);
    transition: all 0.2s;
  }
  .btn-print:hover {
    background: #1d4ed8;
  }

  .settings-box {
    max-width: 210mm;
    margin: 0 auto 1.5rem;
    background: white;
    padding: 1.25rem;
    border-radius: 12px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
    border: 1px solid #e2e8f0;
  }
  .settings-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 1rem;
  }
  .settings-grid label {
    display: flex;
    flex-direction: column;
    font-size: 0.85rem;
    font-weight: 600;
    color: #475569;
    gap: 0.35rem;
  }
  .form-input {
    padding: 0.5rem;
    border: 1px solid #cbd5e1;
    border-radius: 6px;
    font-family: inherit;
    font-size: 0.85rem;
  }

  /* A4 CONTAINER */
  .a4-container {
    background: white;
    width: 100%;
    max-width: 210mm;
    min-height: auto;
    margin: 0 auto;
    padding: 1.2cm !important;
    box-sizing: border-box;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
    font-family: Arial, Helvetica, sans-serif;
    font-size: 13.5px;
    color: black;
  }

  .title-section {
    text-align: center;
    margin-bottom: 20px;
  }
  .title-main {
    font-weight: 800;
    font-size: 16px;
    text-decoration: underline;
    text-underline-offset: 4px;
    margin: 0;
    letter-spacing: 0.5px;
  }
  .title-sub {
    font-weight: 700;
    font-size: 13px;
    margin: 4px 0 0 0;
    color: #334155;
  }

  .rapor-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 13px;
  }

  .rapor-table th,
  .rapor-table td {
    border: 1px solid black;
    padding: 6px 10px;
    vertical-align: middle;
  }

  .rapor-table th {
    font-weight: 700;
    background: #f8fafc;
    text-align: left;
  }

  .text-center {
    text-align: center !important;
  }
  .text-right {
    text-align: right !important;
  }

  .catatan-box {
    margin-top: 16px;
    border: 1px solid black;
    padding: 10px 12px;
    min-height: 60px;
  }

  @media print {
    :global(body) {
      background: white !important;
      margin: 0 !important;
    }
    .no-print {
      display: none !important;
    }
    .print-wrapper {
      padding: 0 !important;
      background: white !important;
    }
    .a4-container {
      box-shadow: none !important;
      margin: 0 !important;
      padding: 0 !important;
      width: 100% !important;
      max-width: none !important;
    }
  }

  @page {
    size: A4 portrait;
    margin: 1cm;
  }
</style>
