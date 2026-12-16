<script>
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { toastStore } from '$lib/toast.svelte.js';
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
    formatTahunAjaranLabel,
    hasScoredMasalItem
  } from '$lib/components/rapor/raporUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let kelasId = $derived($page.params.kelas_id);
  let rombel = $derived($page.url.searchParams.get('rombel') || '');
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || '');
  let paramTaId = $derived($page.url.searchParams.get('tahun_ajaran_id') || '');
  let paramSemId = $derived($page.url.searchParams.get('semester_id') || '');
  let onlyScoredParam = $derived($page.url.searchParams.get('only_scored'));

  let loading = $state(true);
  let error = $state('');
  let raporList = $state([]);
  let filterOnlyScored = $state(true);
  let lastOnlyScoredParam = null;

  $effect(() => {
    if (onlyScoredParam !== lastOnlyScoredParam) {
      lastOnlyScoredParam = onlyScoredParam;
      if (onlyScoredParam === '0') filterOnlyScored = false;
      else if (onlyScoredParam === '1') filterOnlyScored = true;
    }
  });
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

  // PDF Download State
  let isDownloading = $state(false);
  let dlProgress = $state(0);
  let dlTotal = $state(0);
  let dlCurrentName = $state('');
  let dlStage = $state('');

  onMount(() => {
    ttdKepala = localStorage.getItem('ttdKepala_global') || '';
    ttdPenguji = localStorage.getItem('ttdPenguji_tahsin_global') || localStorage.getItem('ttdMusyrif_global') || '';
    ttdKepalaSize = parseInt(localStorage.getItem('ttdKepalaSize_global')) || 100;
    ttdPengujiSize = parseInt(localStorage.getItem('ttdPengujiSize_tahsin_global')) || 100;
    loadData();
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

  async function loadData() {
    loading = true;
    error = '';
    try {
      const params = new SvelteURLSearchParams({
        mata_pelajaran: 'Tahsin',
        jenis_penilaian: 'semester'
      });
      if (sekolahId) params.append('sekolah_id', sekolahId);
      if (rombel && rombel !== '__kosong__') params.append('rombel', rombel);
      if (paramTaId) params.append('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.append('semester_id', paramSemId);

      const result = await fetchTahsinWithVersionFallback({
        apiUrl,
        pathV1: `/api/guru/kelas/${kelasId}/tahsin-masal`,
        queryString: params.toString()
      });

      if (!result.ok) {
        throw new Error('Gagal memuat data rapor ujian tahsin masal.');
      }

      const rawData = result.data;
      const sortedData = (rawData || []).sort((a, b) => {
        const nameA = a.siswa?.nama_lengkap || '';
        const nameB = b.siswa?.nama_lengkap || '';
        return nameA.localeCompare(nameB);
      });

      // Ambil Catatan Rapor Khusus Tahsin
      const paramsCatatan = new SvelteURLSearchParams({
        jenis_rapor: 'tahsin'
      });
      if (sekolahId) paramsCatatan.append('sekolah_id', sekolahId);
      if (rombel && rombel !== '__kosong__') paramsCatatan.append('rombel', rombel);
      if (paramTaId) paramsCatatan.append('tahun_ajaran_id', paramTaId);
      if (paramSemId) paramsCatatan.append('semester_id', paramSemId);

      const resCatatan = await fetch(`${apiUrl}/api/guru/kelas/${kelasId}/catatan-rapor?${paramsCatatan.toString()}`, {
        credentials: 'include'
      });

      let catMap = {};
      if (resCatatan.ok) {
        const catBody = await resCatatan.json();
        const catList = catBody.catatan || [];
        catList.forEach((c) => {
          catMap[c.siswa_id] = c.catatan;
        });
      }

      raporList = sortedData.map((item) => {
        return {
          ...item,
          catatan: catMap[item.siswa?.id] || item.catatan || item.nilai?.catatan || ''
        };
      });
      const raporSekolahId = sekolahId || raporList[0]?.sekolah_id || raporList[0]?.sekolah?.id;
      if (raporSekolahId) {
        try {
          const sekolahRes = await fetch(`${apiUrl}/api/guru/sekolah/${raporSekolahId}`, { credentials: 'include' });
          if (sekolahRes.ok) {
            const sekolahDetail = await sekolahRes.json();
            raporList = raporList.map((item) => ({
              ...item,
              sekolah: { ...(item.sekolah || {}), ...sekolahDetail }
            }));
          }
        } catch (err) {
          console.error('Gagal mengambil detail sekolah untuk kop rapor', err);
        }
      }
      if (
        raporList.some(
          (r) => !r?.tahun_ajaran?.nama_tahun || !(r?.semester?.nama_semester || r?.semester?.tipe_semester)
        )
      ) {
        periodFallback = await fetchPeriodLabels(apiUrl, paramTaId, paramSemId);
      }

      // Ambil metadata kop surat dari item pertama yang punya sekolah
      const firstSekolah = raporList.find((r) => r.sekolah)?.sekolah;
      if (firstSekolah) {
        kopConfig = extractSekolahKopConfig(firstSekolah, [
          {
            text: firstSekolah.nama_sekolah || 'SMP ISLAM IMAM NAWAWI',
            color: '#000000',
            size: 18,
            bold: true
          },
          {
            text: firstSekolah.alamat || 'Jl. Tjilik Riwut KM 8, Palangka Raya',
            color: '#000000',
            size: 12,
            bold: false
          }
        ]);
      }
    } catch (err) {
      error = err.message || 'Gagal memuat data rapor masal';
    } finally {
      loading = false;
    }
  }

  // Filter siswa: jika filterOnlyScored aktif, hanya tampilkan yang sudah ada nilai/jilid
  let scoredCount = $derived(
    raporList.filter((r) => hasScoredMasalItem('tahsin', r)).length
  );
  let totalCount = $derived(raporList.length);

  let displayedRaporList = $derived(
    filterOnlyScored
      ? raporList.filter((r) => hasScoredMasalItem('tahsin', r))
      : raporList
  );

  function getActiveJilid(rapor) {
    return rapor.nilai?.jilid || 1;
  }

  function getIndikatorsForStudent(rapor) {
    const jilid = getActiveJilid(rapor);
    const list = rapor.indikator_list || [];
    return list
      .filter((ind) => ind.jilid === jilid)
      .sort((a, b) => (a.urutan || 0) - (b.urutan || 0));
  }

  function getDetailMap(rapor) {
    const map = {};
    const details = rapor.details || [];
    for (const d of details) {
      map[d.kode] = d.nilai;
    }
    return map;
  }

  function getStudentSummary(rapor, indikators) {
    return computeTahsinRaporSummary({
      indikators,
      details: rapor.details || [],
      nilaiHeader: rapor.nilai,
      kriteriaPenilaian: rapor.kriteria_penilaian || [],
      skorMaks: rapor.skor_maks
    });
  }

  async function downloadSemuaPDF() {
    if (displayedRaporList.length === 0) {
      toastStore.show('Tidak ada data siswa untuk di-download.', 'error');
      return;
    }
    isDownloading = true;
    dlProgress = 0;
    dlTotal = displayedRaporList.length;
    dlCurrentName = '';
    dlStage = 'pdf';

    try {
      let activeTaName = 'TA';
      try {
        const taRes = await fetch(`${apiUrl}/api/guru/tahun-ajaran`, { credentials: 'include' });
        if (taRes.ok) {
          const resData = await taRes.json();
          const tas = resData.data || resData;
          const ta = tas.find((t) => (paramTaId ? t.id == paramTaId : t.status === 'Active'));
          if (ta && ta.nama_tahun) activeTaName = ta.nama_tahun.replace(/\//g, '-');
        }
      } catch {
        // gunakan label default TA
      }

      const html2pdf = (await import('html2pdf.js')).default;
      const JSZip = (await import('jszip')).default;
      const { saveAs } = await import('file-saver');

      const zip = new JSZip();
      let semCleanGlobal = 'Sem';

      const noPrintEls = document.querySelectorAll('.no-print');
      noPrintEls.forEach((el) => {
        if (!el.classList.contains('dl-overlay')) el.style.display = 'none';
      });

      for (let idx = 0; idx < displayedRaporList.length; idx++) {
        const rapor = displayedRaporList[idx];
        dlProgress = idx + 1;
        dlCurrentName = rapor.siswa?.nama_lengkap || `Siswa_${idx + 1}`;
        const elId = `rapor-container-${rapor.siswa?.id}`;
        const element = document.getElementById(elId);

        if (element) {
          const taClean = rapor.tahun_ajaran
            ? (rapor.tahun_ajaran.nama_tahun || '').replace(/\//g, '-')
            : activeTaName;
          const semClean = rapor.semester ? rapor.semester.tipe_semester || 'Sem' : 'Sem';
          semCleanGlobal = semClean;
          const namaClean = (rapor.siswa?.nama_lengkap || 'Siswa').replace(/\s+/g, '_');

          const origStyles = {
            padding: element.style.padding,
            margin: element.style.margin,
            boxShadow: element.style.boxShadow,
            width: element.style.width,
            maxWidth: element.style.maxWidth
          };

          element.style.padding = '0';
          element.style.margin = '0';
          element.style.boxShadow = 'none';
          element.style.width = '210mm';
          element.style.maxWidth = 'none';

          const opt = {
            margin: 0,
            filename: `Rapor_Tahsin_${namaClean}_${semClean}_${taClean}.pdf`,
            image: { type: 'jpeg', quality: 1 },
            html2canvas: { scale: 2, useCORS: true, width: 794, windowWidth: 794 },
            jsPDF: { unit: 'mm', format: 'a4', orientation: 'portrait' }
          };

          const pdfBlob = await html2pdf().set(opt).from(element).outputPdf('blob');
          zip.file(opt.filename, pdfBlob);

          Object.assign(element.style, origStyles);
        }
      }

      noPrintEls.forEach((el) => (el.style.display = ''));

      dlStage = 'zip';
      dlCurrentName = 'Mengompresi ke file ZIP...';

      const zipBlob = await zip.generateAsync({ type: 'blob' });
      const zipFilename = `Rapor_Masal_Tahsin_Kelas_${kelasId}_${semCleanGlobal}_${activeTaName}.zip`;
      saveAs(zipBlob, zipFilename);

      dlStage = 'done';
      dlCurrentName = zipFilename;
      await new Promise((r) => setTimeout(r, 1500));

      toastStore.show('Berhasil mengunduh semua file PDF Rapor Tahsin!', 'success');
    } catch (err) {
      console.error(err);
      toastStore.show('Gagal memproses file PDF: ' + err.message, 'error');
    } finally {
      isDownloading = false;
      dlStage = '';
      document.querySelectorAll('.no-print').forEach((el) => (el.style.display = ''));
    }
  }
</script>

<svelte:head>
  <title>Cetak Rapor Ujian Tahsin Masal - SIAKAD</title>
</svelte:head>

<div class="print-wrapper bg-gray-100 py-8 font-sans text-sm text-black min-h-screen">
  <!-- PRINT ACTIONS -->
  <div class="print-actions no-print">
    <button type="button" class="btn-back" onclick={() => goto('/guru/rapor/tahsin')}>
      <Icon name="chevronLeft" size={18} />
      Kembali
    </button>
    <button type="button" class="btn-print" onclick={() => window.print()} disabled={loading || !!error || displayedRaporList.length === 0}>
      <Icon name="printer" size={18} />
      Cetak Semua Rapor (Print)
    </button>
    <button type="button" class="btn-download" onclick={downloadSemuaPDF} disabled={loading || !!error || displayedRaporList.length === 0 || isDownloading}>
      <Icon name="download" size={18} />
      {isDownloading ? '⏳ Memproses PDF...' : 'Download ZIP PDF'}
    </button>
  </div>

{#if loading}
  <div class="flex justify-center items-center p-20 text-gray-500 font-sans">
    <p>Memuat rapor ujian tahsin masal...</p>
  </div>
{:else if error}
  <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded m-8 font-sans" style="max-width: 210mm; margin: 1.5rem auto;">
    <strong>Error:</strong> {error}
  </div>
{:else}

    <!-- PENGATURAN CETAK (NO PRINT) -->
    <div class="settings-box no-print">
      <div class="flex justify-between items-center mb-2">
        <h4 class="font-bold">Pengaturan Cetak Masal (Tidak ikut terprint)</h4>
        <label class="filter-toggle">
          <input type="checkbox" bind:checked={filterOnlyScored} />
          <span>Hanya cetak siswa yang telah dinilai ({scoredCount} dari {totalCount} siswa)</span>
        </label>
      </div>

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

    {#if displayedRaporList.length === 0}
      <div class="empty-box no-print">
        <Icon name="info" size={32} />
        <p class="font-semibold mt-2">Tidak ada data siswa untuk dicetak.</p>
        {#if filterOnlyScored && scoredCount === 0}
          <p class="text-xs text-gray-500 mt-1">
            Belum ada siswa di rombel ini yang memiliki nilai ujian tahsin. Anda dapat menonaktifkan filter di atas untuk melihat seluruh siswa.
          </p>
        {/if}
      </div>
    {:else}
      <!-- RENDER EACH STUDENT RAPOR -->
      {#each displayedRaporList as rapor, idx (rapor.siswa?.id ?? idx)}
        {@const activeJilid = getActiveJilid(rapor)}
        {@const indikators = getIndikatorsForStudent(rapor)}
        {@const detailMap = getDetailMap(rapor)}
        {@const summary = getStudentSummary(rapor, indikators)}
        {@const totalPoin = summary.totalPoin}
        {@const nilaiAkhir = summary.nilaiAkhir}
        {@const predikatLabel = summary.predikat}

        <div
          class="a4-container mb-8"
          id="rapor-container-{rapor.siswa?.id}"
          style="position:relative;"
        >
          <!-- KOP SURAT -->
          <RaporKopHeader {...kopConfig} />

          <!-- TITLE SECTION -->
          <div class="title-section">
            <h3 class="title-main">RAPOR UJIAN TAHSIN AL-QUR'AN</h3>
            <p class="title-sub">METODE BACAAN IQRO (JILID {activeJilid})</p>
          </div>

          <!-- STUDENT INFO -->
          <RaporStudentForm
            nama={rapor.siswa?.nama_lengkap || '-'}
            nisNisn={formatNisNisn(rapor.siswa)}
            kelas={formatKelasLabel(rapor)}
            semester={formatSemesterLabel(rapor.semester, periodFallback.semesterLabel || '-')}
            tahunAjaran={formatTahunAjaranLabel(rapor.tahun_ajaran, periodFallback.tahunAjaranLabel || '-')}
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
                {#if indikators.length > 0}
                  {#each indikators as ind, i (ind.id || ind.kode)}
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
                    {nilaiAkhir}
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
              {rapor.catatan || '-'}
            </p>
          </div>

          <div style="margin-top: 12px;">
            <KriteriaPenilaianBox kriteriaPenilaian={rapor.kriteria_penilaian || []} />
          </div>

          <!-- TANDA TANGAN (SIGNATURES) -->
          <RaporSignatures
            variant="full"
            fontSize="13px"
            paddingX="12px"
            cellPaddingX="12px"
            marginTop="24px"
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
      {/each}
    {/if}
{/if}
</div>

<!-- DOWNLOAD PROGRESS OVERLAY -->
{#if isDownloading}
  <div class="dl-overlay no-print">
    <div class="dl-modal">
      <div class="dl-icon">
        <div class="dl-spinner"></div>
      </div>
      <h3 class="dl-title">Mengunduh PDF Rapor Tahsin</h3>
      <p class="dl-subtitle">
        {#if dlStage === 'pdf'}
          Memproses siswa ({dlProgress}/{dlTotal}):<br />
          <strong>{dlCurrentName}</strong>
        {:else if dlStage === 'zip'}
          {dlCurrentName}
        {:else if dlStage === 'done'}
          Selesai! Mengunduh <strong>{dlCurrentName}</strong>
        {/if}
      </p>
      <div class="dl-progress-wrap">
        <div
          class="dl-progress-bar"
          class:dl-progress-indeterminate={dlStage === 'zip'}
          style="width: {dlStage === 'pdf' ? (dlProgress / dlTotal) * 100 : 100}%"
        ></div>
      </div>
      <p class="dl-progress-text">
        {dlStage === 'pdf' ? `${Math.round((dlProgress / dlTotal) * 100)}% selesai` : 'Harap tunggu...'}
      </p>
    </div>
  </div>
{/if}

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
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .btn-print {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    background: #0b7c3d;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.6rem 1.75rem;
    font-weight: 700;
    font-size: 0.95rem;
    cursor: pointer;
    box-shadow: 0 4px 6px -1px rgba(11, 124, 61, 0.3);
  }

  .btn-download {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    background: #2563eb;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.6rem 1.5rem;
    font-weight: 700;
    font-size: 0.95rem;
    cursor: pointer;
    box-shadow: 0 4px 6px -1px rgba(37, 99, 235, 0.3);
  }

  .btn-download:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .settings-box {
    background: white;
    border-radius: 12px;
    max-width: 210mm;
    margin: 0 auto 1.5rem;
    padding: 1.25rem;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    border: 1px solid #e5e7eb;
  }

  .filter-toggle {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.85rem;
    font-weight: 600;
    color: #374151;
    cursor: pointer;
  }

  .empty-box {
    background: white;
    border-radius: 12px;
    max-width: 210mm;
    margin: 0 auto;
    padding: 3rem 1.5rem;
    text-align: center;
    color: #6b7280;
    border: 1px dashed #d1d5db;
  }

  .settings-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 0.75rem 1rem;
    font-size: 0.85rem;
    font-weight: 600;
    color: #4b5563;
  }

  .form-input {
    display: block;
    width: 100%;
    margin-top: 0.25rem;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    padding: 0.4rem 0.6rem;
    font-size: 0.85rem;
    font-weight: normal;
  }

  /* A4 CONTAINER MIRIP KESEHARIAN */
  .a4-container {
    background: white;
    width: 100%;
    max-width: 210mm;
    margin: 0 auto 2.5rem;
    padding: 1.2cm !important;
    box-sizing: border-box;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
    font-family: Arial, Helvetica, sans-serif;
    font-size: 13.5px;
    color: black;
    page-break-after: always;
    break-after: page;
  }

  .title-section {
    text-align: center;
    margin-bottom: 20px;
  }

  .title-main {
    font-weight: 700;
    font-size: 16px;
    text-decoration: underline;
    text-underline-offset: 4px;
    margin: 0;
  }

  .title-sub {
    font-size: 12.5px;
    font-weight: 700;
    margin: 4px 0 0;
    color: #374151;
    letter-spacing: 0.5px;
  }

  .rapor-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 12.5px;
    border-top: 1px solid black;
    border-left: 1px solid black;
  }

  .rapor-table th,
  .rapor-table td {
    border: none;
    border-bottom: 1px solid black;
    border-right: 1px solid black;
    padding: 5px 8px;
    vertical-align: middle;
  }

  .rapor-table th {
    font-weight: 700;
    text-align: center;
    background-color: #f9fafb;
  }

  .catatan-box {
    border: 1px solid black;
    padding: 8px 12px;
    margin-top: 12px;
    margin-bottom: 20px;
  }

  /* DOWNLOAD PROGRESS OVERLAY */
  .dl-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.6);
    backdrop-filter: blur(6px);
    z-index: 99999;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .dl-modal {
    background: white;
    border-radius: 20px;
    padding: 2.5rem 3rem;
    max-width: 420px;
    width: 90%;
    text-align: center;
    box-shadow: 0 25px 60px rgba(0, 0, 0, 0.3);
  }

  .dl-icon {
    margin-bottom: 1.25rem;
    display: flex;
    justify-content: center;
  }

  .dl-spinner {
    width: 48px;
    height: 48px;
    border: 4px solid #e2e8f0;
    border-top-color: #2563eb;
    border-radius: 50%;
    animation: dlSpin 0.8s linear infinite;
  }

  @keyframes dlSpin {
    to {
      transform: rotate(360deg);
    }
  }

  .dl-title {
    font-size: 1.25rem;
    font-weight: 700;
    color: #1e293b;
    margin: 0 0 0.5rem;
  }

  .dl-subtitle {
    font-size: 0.9rem;
    color: #64748b;
    margin: 0 0 1.25rem;
    line-height: 1.5;
  }

  .dl-progress-wrap {
    width: 100%;
    height: 10px;
    background: #e2e8f0;
    border-radius: 999px;
    overflow: hidden;
  }

  .dl-progress-bar {
    height: 100%;
    background: linear-gradient(90deg, #2563eb, #3b82f6);
    border-radius: 999px;
    transition: width 0.4s ease;
  }

  .dl-progress-indeterminate {
    width: 40% !important;
    animation: dlIndeterminate 1.5s ease-in-out infinite;
  }

  @keyframes dlIndeterminate {
    0% {
      transform: translateX(-100%);
    }
    100% {
      transform: translateX(350%);
    }
  }

  .dl-progress-text {
    font-size: 0.8rem;
    color: #94a3b8;
    margin: 0.75rem 0 0;
    font-weight: 600;
  }

  @media print {
    :global(body) {
      background: white !important;
    }
    .print-wrapper {
      background: white !important;
      padding: 0 !important;
    }
    .no-print {
      display: none !important;
    }
    .a4-container {
      box-shadow: none !important;
      margin: 0 auto !important;
      padding: 0.8cm !important;
      max-width: 100% !important;
      page-break-after: always !important;
      break-after: page !important;
    }
  }
</style>
