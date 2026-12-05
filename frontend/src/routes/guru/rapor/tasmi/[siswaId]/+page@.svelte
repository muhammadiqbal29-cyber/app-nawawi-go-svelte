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
  import RaporCatatanEditor from '$lib/components/rapor/RaporCatatanEditor.svelte';
  import '$lib/components/rapor/raporMobilePreview.css';
  import {
    computeTahfizAverageScore,
    computeTahfizTotalPoin,
    extractSekolahKopConfig,
    fetchPeriodLabels,
    formatJuzLabel,
    hasScoredDetailRows,
    isCompleteScoredDetail,
    isScoredTasmiHistoryItem,
    matchTasmiHistoryEntry,
    resolveInitialTasmiTahap,
    resolveKriteriaPredicate,
    resolveSingleRaporFormData,
    roundScore2
  } from '$lib/components/rapor/raporUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || '1');
  let paramTaId = $derived($page.url.searchParams.get('tahun_ajaran_id') || '');
  let paramSemId = $derived($page.url.searchParams.get('semester_id') || '');


  let siswaId = $derived($page.params.siswaId);
  let selectedKelasId = $derived($page.url.searchParams.get('selectedKelasId') || '');
  let customTanggalRapor = $state(
    new Date().toLocaleDateString('id-ID', {
      day: 'numeric',
      month: 'long',
      year: 'numeric'
    })
  );
  let customKota = $state('Palangka Raya');
  let customGuruPembimbing = $state('Ust. Muhammad Rasyid, S.Pd.I');
  let customSubJudul = $state("Laporan Pencapaian Hafalan Al-Qur'an");
  let tahap = $state(1);

  let sekolah = $state(null);
  let nilaiHeader = $state(null);
  let raporMeta = $state(null);
  let periodFallback = $state({ semesterLabel: '', tahunAjaranLabel: '' });
  let independentCatatan = $state('');
  let editableCatatan = $state('');
  let savedCatatan = $state('');
  let details = $state([]);
  let kriteriaPenilaian = $state([]);
  let loading = $state(true);
  let error = $state('');
  let riwayatList = $state([]);

  let formInfo = $derived(
    resolveSingleRaporFormData(raporMeta, $page.url.searchParams, periodFallback, { sekolah })
  );
  let tasmiExtraFields = $derived.by(() => {
    const juzLabel = formatJuzLabel(nilaiHeader, details);
    const fields = [{ label: "TAHAP TASMI'", value: `Tahap ${tahap}`, bold: true }];
    if (juzLabel) fields.push({ label: 'JUZ DIUJIKAN', value: juzLabel, bold: true });
    return fields;
  });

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

    
      await Promise.all([loadSekolah(), loadKonfigurasiTasmi(), loadRiwayat()]);
      
      // Rapor should always default to the highest scored Tahap (or highest Tahap if all empty)
      if (riwayatList.length > 0) {
        tahap = resolveInitialTasmiTahap(riwayatList);
        await loadNilaiTasmi();
      } else {
        // No v1 riwayat found — check if v2 has data and redirect
        try {
          const v2Res = await fetch(`${apiUrl}/api/guru/siswa/${siswaId}/riwayat-tasmi-v2?sekolah_id=${sekolahId}`, { credentials: 'include' });
          if (v2Res.ok) {
            const v2Data = await v2Res.json();
            if ((v2Data.riwayat || []).length > 0) {
              const newPath = $page.url.pathname.replace('/rapor/tasmi/', '/rapor/tasmi-v2/');
              goto(`${newPath}?${$page.url.searchParams.toString()}`, { replaceState: true });
              return;
            }
          }
        } catch {}
        await loadNilaiTasmi();
      }

    
    loading = false;
  });

  
  async function loadRiwayat() {
    try {
      const res = await fetch(`${apiUrl}/api/guru/siswa/${siswaId}/riwayat-tasmi?sekolah_id=${sekolahId}`, {
        credentials: 'include'
      });
      if (res.ok) {
        const data = await res.json();
        riwayatList = data.riwayat || [];
      }
    } catch (e) {
      console.error(e);
    }
  }

  async function loadKonfigurasiTasmi() {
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

  async function loadCatatanRapor(taOverride = '', semOverride = '') {
    independentCatatan = '';
    try {
      const params = new URLSearchParams({ jenis_rapor: `tasmi_${tahap}` });
      if (sekolahId) params.set('sekolah_id', sekolahId);
      const taVal = taOverride || paramTaId;
      const semVal = semOverride || paramSemId;
      if (taVal) params.set('tahun_ajaran_id', String(taVal));
      if (semVal) params.set('semester_id', String(semVal));
      const res = await fetch(`${apiUrl}/api/guru/siswa/${siswaId}/catatan-rapor?${params.toString()}`, {
        credentials: 'include'
      });
      if (res.ok) {
        const body = await res.json();
        if (body?.catatan) independentCatatan = body.catatan;
      }
    } catch {}
  }

  async function loadNilaiTasmi() {
    try {
      const params = new URLSearchParams({
        jenis_penilaian: 'semester',
        mata_pelajaran: 'Ujian Tasmi',
        tahap: String(tahap)
      });
      if (paramTaId) params.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.set('semester_id', paramSemId);
      // Cari riwayat untuk tahap yang dipilih
      const riwayatMatched = matchTasmiHistoryEntry(riwayatList, tahap, paramTaId, paramSemId);
      if (riwayatMatched) {
        params.set('tahun_ajaran_id', riwayatMatched.tahun_ajaran_id);
        params.set('semester_id', riwayatMatched.semester_id);
      }
      await loadCatatanRapor(riwayatMatched?.tahun_ajaran_id, riwayatMatched?.semester_id);
      const res = await fetch(
        `${apiUrl}/api/guru/siswa/${siswaId}/nilai-tasmi?${params.toString()}`,
        { credentials: 'include' }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal memuat data nilai tasmi.');
      }
      const body = await res.json();
      raporMeta = body;
      nilaiHeader = body.nilai || null;
      if (!body?.tahun_ajaran?.nama_tahun || !(body?.semester?.nama_semester || body?.semester?.tipe_semester)) {
        periodFallback = await fetchPeriodLabels(
          apiUrl,
          riwayatMatched?.tahun_ajaran_id || paramTaId,
          riwayatMatched?.semester_id || paramSemId
        );
      }
      let rawDetails = body.details || [];

      // Fetch materi to show all surahs for the selected juz
      const materiRes = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/materi-tahfiz`, { credentials: 'include' });
      if (materiRes.ok) {
        const materiData = await materiRes.json();
        if (nilaiHeader && nilaiHeader.juz_yang_diujikan) {
           const selectedJuz = nilaiHeader.juz_yang_diujikan.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n));
           const filteredMateri = materiData.filter(m => selectedJuz.includes(m.juz));
           
           const detailMap = new Map(rawDetails.map(d => [d.nama_materi, d]));
           
           details = filteredMateri.map(m => {
              if (detailMap.has(m.nama_materi)) {
                 return detailMap.get(m.nama_materi);
              }
              return {
                 nama_materi: m.nama_materi,
                 juz: m.juz,
                 urutan: m.urutan,
                 skor_hafalan: null,
                 skor_kelancaran: null,
                 skor_mad: null,
                 skor_tajwid: null,
                 skor_makharijul_huruf: null,
                 total_poin: null
              };
           });
        } else {
           details = rawDetails;
        }
      } else {
        details = rawDetails;
      }
      const resolvedCatatan = independentCatatan || nilaiHeader?.catatan || '';
      editableCatatan = resolvedCatatan;
      savedCatatan = resolvedCatatan;
    } catch (err) {
      error = err.message || 'Gagal memuat data nilai tasmi.';
    }
  }

  let totalPoin = $derived(computeTahfizTotalPoin(nilaiHeader, details, 'v1'));
  let maxPoin = $derived(details.length * 25);
  let draftSurahNames = $derived(
    details.filter((d) => !isCompleteScoredDetail(d, 'v1') && (d?.status === 'draft' || d?.skor_hafalan != null || d?.skor_kelancaran != null || d?.skor_mad != null || d?.skor_tajwid != null || d?.skor_makharijul_huruf != null))
      .map((d) => d.nama_materi)
  );

  let hasScoredData = $derived(hasScoredDetailRows(nilaiHeader, details));
  let averageScore = $derived(
    computeTahfizAverageScore(nilaiHeader, details, { version: 'v1', nullWhenEmpty: true })
  );

  function getPredicate(score) {
    return resolveKriteriaPredicate(score, kriteriaPenilaian, hasScoredData);
  }

  function goBack() {
    const params = new SvelteURLSearchParams();
    if (selectedKelasId) params.set('selectedKelasId', selectedKelasId);
    goto(`/guru/rapor/tasmi?${params.toString()}`);
  }

  async function handleTahapChange() {
    nilaiHeader = null;
    independentCatatan = '';
    editableCatatan = '';
    savedCatatan = '';
    details = [];
    await loadNilaiTasmi();
  }
</script>
<svelte:head>
  <title>Rapor Ujian Tasmi' - {formInfo?.nama || 'Siswa'}</title>
</svelte:head>

<div class="rapor-preview-shell">
<div class="no-print controls">
  <button type="button" class="btn-secondary" onclick={goBack}>
    <Icon name="arrowLeft" size={16} /> Kembali ke Daftar Siswa
  </button>
  <button type="button" class="btn-primary" onclick={() => window.print()} disabled={loading}>
    <Icon name="printer" size={16} /> Cetak Rapor
  </button>
</div>


<!-- Riwayat Tasmi (Persisten Lintas Semester) -->
{#if riwayatList.length > 0}
<div class="riwayat-box no-print" style="max-width: 210mm; margin: 0 auto 1.5rem; background: white; padding: 1.5rem; border-radius: 8px; box-shadow: 0 4px 12px rgba(0,0,0,0.05); border: 1px solid #e2e8f0;">
  <h3 style="margin-top: 0; color: #1e293b; display: flex; align-items: center; gap: 0.5rem;">
    <Icon name="award" size={20} /> Riwayat Kelulusan Tasmi' Siswa
  </h3>
  <table style="width: 100%; border-collapse: collapse; margin-top: 1rem; text-align: left; font-size: 0.9rem;">
    <thead>
      <tr>
        <th style="padding: 0.75rem; background: #f8fafc; border-bottom: 2px solid #e2e8f0;">Tahap</th>
        <th style="padding: 0.75rem; background: #f8fafc; border-bottom: 2px solid #e2e8f0;">Juz yang Diujikan</th>
        <th style="padding: 0.75rem; background: #f8fafc; border-bottom: 2px solid #e2e8f0;">Predikat</th>
        <th style="padding: 0.75rem; background: #f8fafc; border-bottom: 2px solid #e2e8f0;">Nilai Akhir</th>
        <th style="padding: 0.75rem; background: #f8fafc; border-bottom: 2px solid #e2e8f0;">Catatan</th>
      </tr>
    </thead>
    <tbody>
      {#each riwayatList as r}
        <tr style="border-bottom: 1px solid #e2e8f0;">
          <td style="padding: 0.75rem;">Tahap {r.tahap}</td>
          <td style="padding: 0.75rem; font-weight: 600;">{r.juz_yang_diujikan || '-'}</td>
          <td style="padding: 0.75rem; font-family: 'Aref Ruqaa', serif; font-size: 1.25rem;">
            {isScoredTasmiHistoryItem(r)
              ? resolveKriteriaPredicate(r.nilai_akhir, kriteriaPenilaian, true) || r.predikat || '-'
              : '-'}
          </td>
          <td style="padding: 0.75rem;">{roundScore2(r.nilai_akhir) ?? '0'}</td>
          <td style="padding: 0.75rem; color: #64748b;">{r.catatan || '-'}</td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>
{/if}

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
      
      <div style="display: flex; justify-content: space-between; align-items: center;">
        Tahap Ujian:
        <span style="font-size: 0.7rem; background: #e0f2fe; color: #0284c7; padding: 2px 6px; border-radius: 4px; font-weight: bold;">Auto-set</span>
      </div>
      <select bind:value={tahap} onchange={handleTahapChange} class="form-input">
        <option value={1}>Tahap 1</option>
        <option value={2}>Tahap 2</option>
        <option value={3}>Tahap 3</option>
        <option value={4}>Tahap 4</option>
        <option value={5}>Tahap 5</option>
      </select>
    </label>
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
      Guru Pembimbing Tasmi':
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

  <RaporCatatanEditor
    bind:value={editableCatatan}
    savedValue={savedCatatan}
    {apiUrl}
    {sekolahId}
    tahunAjaranId={paramTaId || raporMeta?.tahun_ajaran?.id || ''}
    semesterId={paramSemId || raporMeta?.semester?.id || ''}
    jenisRapor={`tasmi_${tahap}`}
    {siswaId}
    mode="tasmi"
    version="v1"
    {details}
    {nilaiHeader}
    hasScored={hasScoredData}
    {kriteriaPenilaian}
    disabled={loading}
    onSaved={(savedText) => {
      savedCatatan = savedText;
      independentCatatan = savedText;
      if (nilaiHeader) nilaiHeader.catatan = savedText;
      riwayatList = riwayatList.map((r) =>
        Number(r.tahap) === Number(tahap) ? { ...r, catatan: savedText } : r
      );
    }}
  />
</div>

<div class="rapor-paper-scroll">
<div class="page">
  <div>
    <div class="report-header">
      <!-- Dynamic Header from Konfigurasi -->
      <RaporKopHeader {...kopConfig} />
      <div class="report-title">
        <h2>RAPOR UJIAN TASMI'</h2>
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
        extraFields={tasmiExtraFields}
        showPredicate={true}
        predicate={getPredicate(averageScore)}
      />

      {#if draftSurahNames.length > 0}
        <div class="no-print" style="margin-bottom: 0.75rem; padding: 0.65rem 0.9rem; background: #fffbeb; border: 1px solid #fcd34d; border-radius: 6px; color: #92400e; font-size: 0.85rem;">
          <strong>Catatan (Tidak tercetak):</strong> Ada {draftSurahNames.length} surah berstatus <strong>Draft</strong> karena sebagian kolom nilai belum diisi lengkap ({draftSurahNames.join(', ')}). Surah draft belum dihitung ke Total Poin dan Rata-rata Nilai Rapor.
        </div>
      {/if}

      {#if details.length > 0}
        <table id="tahfiz-table">
          <thead>
            <tr>
              <th rowspan="2">No</th>
              <th rowspan="2" class="text-left">Nama Surah</th>
              <th colspan="5">Kategori Penilaian</th>
              <th rowspan="2">Total Poin</th>
            </tr>
            <tr>
              <th class="col-kategori">Hafalan</th>
              <th class="col-kategori">Kelancaran</th>
              <th class="col-kategori">Mad</th>
              <th class="col-kategori">Tajwid</th>
              <th class="col-kategori">Makharij</th>
            </tr>
          </thead>
          <tbody>
            {#each details as row, index (index)}
              <tr>
                <td>{index + 1}</td>
                <td class="text-left">{row.nama_materi}</td>
                <td>{row.skor_hafalan ?? '-'}</td>
                <td>{row.skor_kelancaran ?? '-'}</td>
                <td>{row.skor_mad ?? '-'}</td>
                <td>{row.skor_tajwid ?? '-'}</td>
                <td>{row.skor_makharijul_huruf ?? '-'}</td>
                <td>{isCompleteScoredDetail(row, 'v1') ? (row.total_poin ?? '-') : '-'}</td>
              </tr>
            {/each}
          </tbody>
          <tbody>
            <tr class="tfoot-row">
              <td colspan="7" class="tfoot-label">Total Poin Diperoleh</td>
              <td class="tfoot-value">{totalPoin} / {maxPoin}</td>
            </tr>
            <tr class="tfoot-row">
              <td colspan="7" class="tfoot-label">Rata-rata Nilai (Skala 100)</td>
              <td class="tfoot-value">{averageScore}</td>
            </tr>
          </tbody>
        </table>
      {:else}
        <div class="empty-state-message">
          <p>Belum ada data nilai tasmi' untuk siswa ini.</p>
        </div>
      {/if}

      <!-- Wrapper Footer Rapor supaya tidak terpotong -->
      <div style="page-break-inside: avoid; break-inside: avoid;">
        <!-- Catatan -->
        <div class="catatan-box">
          <p style="font-weight: 700; margin-bottom: 4px;">CATATAN:</p>
          <p style="white-space: pre-wrap;">{editableCatatan || '-'}</p>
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
              rightTitle="Guru Pembimbing Tasmi'"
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

  .separator {
    width: 100%;
    border-top: 1px solid #e5e7eb;
    margin: 4px 0 0;
  }

  .total-score {
    font-size: 1rem;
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
    width: 12%;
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

  .tfoot-predicate {
    font-family: 'Aref Ruqaa', serif;
    font-size: 14pt;
    line-height: 1.4;
  }

  .text-left {
    text-align: left !important;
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
