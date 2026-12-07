<script>
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import { goto } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import { guruState } from '$lib/guruState.svelte.js';
  import { hasScoredDetailRows, roundScore2 } from './raporUtils.js';
  import {
    computeAlquranAspectAverages,
    generateSingleStudentCatatan,
    KELULUSAN_DEFAULT_CATATAN,
    saveCatatanRaporEntries
  } from './alquranCatatanUtils.js';

  let {
    headTitle = 'Catatan Rapor - SIAKAD',
    title = 'Catatan Evaluasi Rapor',
    backPath = '/guru/rapor',
    masalEndpoint = 'tahfiz-masal',
    mode = 'tahfiz',
    version = 'v2',
    jenisRapor = 'tahfiz',
    hasTahapSelector = false,
    emptyEntityError = 'Gagal memuat data rapor siswa'
  } = $props();

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let kelasId = $derived($page.params.kelas_id);
  let kelasLabel = $derived($page.url.searchParams.get('kelas') || `Kelas #${kelasId}`);
  let rombel = $derived($page.url.searchParams.get('rombel') || '__kosong__');
  let rombelText = $derived(rombel === '__kosong__' ? 'Tanpa Rombel' : `Rombel ${rombel}`);
  let sekolahId = $derived(
    $page.url.searchParams.get('sekolah_id') || String(guruState.activeSekolahId || '1')
  );
  let paramTaId = $derived(
    $page.url.searchParams.get('tahun_ajaran_id') || String(guruState.activeTahunId || '')
  );
  let paramSemId = $derived(
    $page.url.searchParams.get('semester_id') || String(guruState.activeSemesterId || '')
  );

  let loading = $state(false);
  let saving = $state(false);
  let rowBusyId = $state(null);
  let error = $state('');
  let tahap = $state(1);
  let previousTahap = 1;

  let siswaData = $state([]);
  let searchQuery = $state('');
  let filterOnlyScored = $state(false);
  let kriteriaPenilaian = $state([]);
  let cachedBankRules = $state(null);

  let activeJenisRapor = $derived(hasTahapSelector ? `tasmi_${tahap}` : jenisRapor);
  let dirtyRows = $derived(siswaData.filter((s) => (s.catatan || '') !== (s.savedCatatan || '')));
  let hasUnsavedChanges = $derived(dirtyRows.length > 0);

  let filteredSiswa = $derived(
    siswaData
      .filter((s) => (s.nama || '').toLowerCase().includes(searchQuery.trim().toLowerCase()))
      .filter((s) => (filterOnlyScored && mode !== 'kelulusan' ? s.hasScored : true))
  );

  onMount(loadData);

  async function loadData() {
    loading = true;
    error = '';
    previousTahap = tahap;
    try {
      const params = new SvelteURLSearchParams({ rombel });
      if (paramTaId) params.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.set('semester_id', paramSemId);
      if (hasTahapSelector) params.set('tahap', String(tahap));

      const paramsCatatan = new SvelteURLSearchParams({
        jenis_rapor: activeJenisRapor,
        sekolah_id: sekolahId,
        rombel
      });
      if (paramTaId) paramsCatatan.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) paramsCatatan.set('semester_id', paramSemId);

      const requests = [
        fetch(`${apiUrl}/api/guru/kelas/${kelasId}/${masalEndpoint}?${params.toString()}`, {
          credentials: 'include'
        }),
        fetch(`${apiUrl}/api/guru/kelas/${kelasId}/catatan-rapor?${paramsCatatan.toString()}`, {
          credentials: 'include'
        })
      ];

      if (mode !== 'kelulusan') {
        requests.push(
          fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/konfigurasi-nilai-tahfiz${paramTaId ? `?tahun_ajaran_id=${paramTaId}` : ''}`, {
            credentials: 'include'
          })
        );
      }

      const [resMain, resCatatan, resKonfig] = await Promise.all(requests);
      if (!resMain.ok) throw new Error(emptyEntityError);
      const rawBody = await resMain.json();

      let existingCatatan = [];
      if (resCatatan.ok) {
        const bodyCat = await resCatatan.json();
        existingCatatan = bodyCat.catatan || [];
      }

      if (resKonfig?.ok) {
        const cfg = await resKonfig.json();
        kriteriaPenilaian = cfg?.kriteria_penilaian || [];
      }

      const catMap = {};
      for (const c of existingCatatan) {
        catMap[c.siswa_id] = c.catatan;
      }

      if (mode === 'kelulusan') {
        const siswaList = Array.isArray(rawBody) ? rawBody : rawBody?.data || [];
        siswaData = siswaList
          .map((item) => {
            const initial = catMap[item.id] || '';
            return {
              siswa_id: item.id,
              nama: item.nama_lengkap,
              nisn: item.nisn,
              hasScored: true,
              nilaiAkhir: null,
              details: [],
              catatan: initial,
              savedCatatan: initial
            };
          })
          .sort((a, b) => (a.nama || '').localeCompare(b.nama || ''));
      } else {
        const raporList = Array.isArray(rawBody) ? rawBody : [];
        siswaData = raporList
          .map((item) => {
            const s = item.siswa || {};
            const details = item.details || [];
            const header = item.nilai || null;
            const aspects = computeAlquranAspectAverages(details, version);
            const hasScored = aspects.hasScored || hasScoredDetailRows(header, details);
            const initial = catMap[s.id] || '';
            return {
              siswa_id: s.id,
              nama: s.nama_lengkap,
              nisn: s.nisn,
              hasScored,
              nilaiAkhir: header?.nilai_akhir != null ? roundScore2(header.nilai_akhir) : null,
              details,
              nilaiHeader: header,
              aspects,
              catatan: initial,
              savedCatatan: initial
            };
          })
          .sort((a, b) => (a.nama || '').localeCompare(b.nama || ''));
      }
    } catch (err) {
      error = err.message || emptyEntityError;
    } finally {
      loading = false;
    }
  }

  async function generateForStudent(siswa) {
    if (mode !== 'kelulusan' && !siswa.hasScored) {
      toastStore.show(
        `${siswa.nama} belum memiliki nilai ujian untuk di-generate catatannya.`,
        'warning'
      );
      return;
    }

    rowBusyId = siswa.siswa_id;
    try {
      const result = await generateSingleStudentCatatan(apiUrl, {
        mode,
        version,
        sekolahId,
        tahunAjaranId: paramTaId,
        details: siswa.details,
        nilaiHeader: siswa.nilaiHeader,
        hasScored: siswa.hasScored,
        kriteriaPenilaian,
        bankRules: cachedBankRules,
        kelulusanTemplate: KELULUSAN_DEFAULT_CATATAN
      });

      if (result.bankRules) {
        cachedBankRules = result.bankRules;
      }

      if (!result.ok) {
        toastStore.show(result.message || 'Belum ada nilai ujian untuk siswa ini.', 'warning');
        return;
      }

      const currentTrimmed = (siswa.catatan || '').trim();
      const nextTrimmed = (result.catatan || '').trim();
      if (currentTrimmed && currentTrimmed !== nextTrimmed) {
        const ok = await modalStore.show({
          title: `Timpa Catatan ${siswa.nama}?`,
          message:
            'Siswa ini sudah memiliki catatan. Generate Otomatis akan mengganti catatan untuk siswa ini saja. Lanjutkan?',
          confirmText: 'Ya, Generate',
          cancelText: 'Batal',
          variant: 'warning'
        });
        if (!ok) return;
      }

      siswaData = siswaData.map((row) =>
        row.siswa_id === siswa.siswa_id ? { ...row, catatan: result.catatan } : row
      );
      toastStore.show(`Catatan ${siswa.nama} berhasil di-generate`, 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal men-generate catatan siswa.', 'error');
    } finally {
      rowBusyId = null;
    }
  }

  async function saveSingleStudent(siswa) {
    rowBusyId = siswa.siswa_id;
    try {
      const nextText = siswa.catatan || '';
      await saveCatatanRaporEntries(apiUrl, {
        sekolahId,
        tahunAjaranId: parseInt(paramTaId, 10) || Number(guruState.activeTahunId) || 0,
        semesterId: parseInt(paramSemId, 10) || Number(guruState.activeSemesterId) || 0,
        jenisRapor: activeJenisRapor,
        entries: [{ siswa_id: siswa.siswa_id, catatan: nextText }]
      });

      siswaData = siswaData.map((row) =>
        row.siswa_id === siswa.siswa_id
          ? { ...row, catatan: nextText, savedCatatan: nextText }
          : row
      );
      toastStore.show(`Catatan ${siswa.nama} berhasil disimpan`, 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal menyimpan catatan siswa', 'error');
    } finally {
      rowBusyId = null;
    }
  }

  async function simpanSemuaPerubahan() {
    if (dirtyRows.length === 0) return;
    saving = true;
    try {
      const updatedMap = new Map(dirtyRows.map((r) => [r.siswa_id, r.catatan || '']));
      await saveCatatanRaporEntries(apiUrl, {
        sekolahId,
        tahunAjaranId: parseInt(paramTaId, 10) || Number(guruState.activeTahunId) || 0,
        semesterId: parseInt(paramSemId, 10) || Number(guruState.activeSemesterId) || 0,
        jenisRapor: activeJenisRapor,
        entries: dirtyRows.map((r) => ({ siswa_id: r.siswa_id, catatan: r.catatan || '' }))
      });

      siswaData = siswaData.map((row) =>
        updatedMap.has(row.siswa_id)
          ? { ...row, savedCatatan: updatedMap.get(row.siswa_id) }
          : row
      );
      toastStore.show(`${updatedMap.size} catatan siswa berhasil disimpan`, 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal menyimpan perubahan catatan', 'error');
    } finally {
      saving = false;
    }
  }

  async function handleTahapChange() {
    if (hasUnsavedChanges) {
      const ok = await modalStore.show({
        title: 'Perubahan Belum Disimpan',
        message: `Anda memiliki ${dirtyRows.length} perubahan catatan pada Tahap ${previousTahap} yang belum disimpan. Pindah ke Tahap ${tahap} dan buang perubahan?`,
        confirmText: 'Ya, Pindah Tahap',
        cancelText: 'Batal',
        variant: 'warning'
      });
      if (!ok) {
        tahap = previousTahap;
        return;
      }
    }
    previousTahap = tahap;
    await loadData();
  }

  async function handleBack() {
    if (hasUnsavedChanges) {
      const ok = await modalStore.show({
        title: 'Perubahan Belum Disimpan',
        message: `Ada ${dirtyRows.length} catatan siswa yang belum disimpan. Kembali tanpa menyimpan?`,
        confirmText: 'Ya, Keluar',
        cancelText: 'Batal',
        variant: 'warning'
      });
      if (!ok) return;
    }
    goto(backPath);
  }
</script>

<svelte:head>
  <title>{headTitle} - {kelasLabel}</title>
</svelte:head>

<div class="page-container">
  <div class="page-header-actions">
    <div>
      <button type="button" class="back-link" onclick={handleBack}>
        <Icon name="arrowLeft" size={16} /> Kembali
      </button>
      <h1 class="page-title">{title}</h1>
      <p class="page-subtitle">{kelasLabel} · {rombelText} · {siswaData.length} siswa</p>
    </div>

    <div class="action-buttons">
      {#if hasTahapSelector}
        <div class="search-bar tahap-bar">
          <span class="tahap-label">Tahap:</span>
          <select
            bind:value={tahap}
            onchange={handleTahapChange}
            disabled={loading || saving}
            class="tahap-select"
          >
            <option value={1}>Tahap 1</option>
            <option value={2}>Tahap 2</option>
            <option value={3}>Tahap 3</option>
            <option value={4}>Tahap 4</option>
            <option value={5}>Tahap 5</option>
          </select>
        </div>
      {/if}

      <div class="search-bar">
        <Icon name="search" size={16} class="search-icon" />
        <input
          type="text"
          bind:value={searchQuery}
          placeholder="Cari nama siswa..."
          class="search-input"
        />
        {#if searchQuery}
          <button
            type="button"
            class="btn-clear-search"
            aria-label="Hapus pencarian"
            onclick={() => (searchQuery = '')}
          >
            ×
          </button>
        {/if}
      </div>

      <button
        type="button"
        class="btn-action-primary"
        onclick={simpanSemuaPerubahan}
        disabled={saving || loading || !hasUnsavedChanges}
      >
        <Icon name="save" size={16} />
        {saving
          ? 'Menyimpan...'
          : hasUnsavedChanges
            ? `Simpan Perubahan (${dirtyRows.length})`
            : 'Simpan Perubahan'}
      </button>
    </div>
  </div>

  <div class="info-banner">
    <Icon name="info" size={16} />
    <span>
      Catatan dibuat <strong>per masing-masing anak</strong> (atau langsung di halaman Rapor anak). Tombol <strong>Generate</strong> dan <strong>Simpan</strong> hanya memperbarui siswa tersebut agar tidak menimpa catatan penguji lain.
    </span>
  </div>

  {#if mode !== 'kelulusan'}
    <div class="filter-toolbar">
      <label class="toggle-scored">
        <input type="checkbox" bind:checked={filterOnlyScored} />
        <span>Hanya tampilkan siswa yang sudah dinilai</span>
      </label>
    </div>
  {/if}

  {#if error}
    <div class="alert-error">{error}</div>
  {/if}

  {#if loading}
    <div class="loading-state">Memuat data...</div>
  {:else if siswaData.length === 0}
    <div class="empty-state-feature">
      <Icon name="users" size={48} />
      <h3>Tidak Ada Siswa</h3>
      <p>Belum ada siswa atau data rapor di kelas ini.</p>
    </div>
  {:else if filteredSiswa.length === 0}
    <div class="empty-state-feature">
      <Icon name="search" size={40} />
      <h3>Tidak ada siswa yang sesuai filter</h3>
      <button
        type="button"
        class="btn-reset-filter"
        onclick={() => {
          searchQuery = '';
          filterOnlyScored = false;
        }}
      >
        Reset Filter
      </button>
    </div>
  {:else}
    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width: 5%;" class="text-center">No</th>
            <th style="width: 27%;">Nama Siswa</th>
            <th style="width: 68%;">Catatan Rapor (Per Anak)</th>
          </tr>
        </thead>
        <tbody>
          {#each filteredSiswa as siswa, index (siswa.siswa_id)}
            {@const isDirty = (siswa.catatan || '') !== (siswa.savedCatatan || '')}
            {@const isBusy = rowBusyId === siswa.siswa_id}
            <tr>
              <td class="text-center" data-label="No">{index + 1}</td>
              <td data-label="Nama Siswa">
                <div class="siswa-nama">{siswa.nama}</div>
                <div class="siswa-nisn">NISN: {siswa.nisn || '-'}</div>
                {#if mode !== 'kelulusan'}
                  <div class="siswa-score-meta">
                    {#if siswa.hasScored}
                      <span class="badge-scored">
                        Nilai: {siswa.nilaiAkhir != null ? siswa.nilaiAkhir : '-'}
                      </span>
                    {:else}
                      <span class="badge-unscored">Belum Dinilai</span>
                    {/if}
                  </div>
                {/if}
              </td>
              <td data-label="Catatan Rapor">
                <textarea
                  class="form-input catatan-textarea"
                  rows="2"
                  placeholder="Ketik catatan untuk siswa ini, atau klik Generate..."
                  bind:value={siswa.catatan}
                ></textarea>
                <div class="row-actions-bar">
                  <div class="row-status-text">
                    {#if isDirty}
                      <span class="status-dirty">Belum disimpan</span>
                    {:else if (siswa.savedCatatan || '').trim()}
                      <span class="status-saved">Tersimpan</span>
                    {/if}
                  </div>
                  <div class="row-buttons">
                    <button
                      type="button"
                      class="btn-row-generate"
                      onclick={() => generateForStudent(siswa)}
                      disabled={saving || isBusy || (mode !== 'kelulusan' && !siswa.hasScored)}
                      title={mode !== 'kelulusan' && !siswa.hasScored
                        ? 'Belum ada nilai ujian untuk siswa ini'
                        : 'Generate otomatis khusus untuk siswa ini'}
                    >
                      <Icon name="zap" size={14} />
                      {isBusy ? 'Memproses...' : 'Generate'}
                    </button>
                    <button
                      type="button"
                      class="btn-row-save"
                      onclick={() => saveSingleStudent(siswa)}
                      disabled={saving || isBusy || !isDirty}
                    >
                      <Icon name="save" size={14} /> Simpan
                    </button>
                  </div>
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</div>

<style>
  .page-container {
    display: flex;
    flex-direction: column;
    width: 100%;
    padding-bottom: 2rem;
    gap: 0.75rem;
  }

  .page-header-actions {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    gap: 1rem;
    flex-wrap: wrap;
    margin-bottom: 0.25rem;
  }

  .back-link {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    margin-bottom: 0.75rem;
    color: #475569;
    font-size: 0.85rem;
    font-weight: 800;
    text-decoration: none;
    background: none;
    border: none;
    padding: 0;
    cursor: pointer;
    font-family: inherit;
  }

  .back-link:hover {
    color: var(--color-primary, #4f46e5);
  }

  .page-title {
    margin: 0;
    font-size: 1.5rem;
    color: var(--color-text, #1e293b);
    font-weight: 800;
  }

  .page-subtitle {
    margin: 0.25rem 0 0;
    font-size: 0.9rem;
    color: var(--color-text-muted, #64748b);
    font-weight: 700;
  }

  .action-buttons {
    display: flex;
    gap: 0.6rem;
    flex-wrap: wrap;
    align-items: center;
  }

  .search-bar {
    display: inline-flex;
    align-items: center;
    background: #fff;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.5rem 0.85rem;
    gap: 0.5rem;
    width: 240px;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  }

  .tahap-bar {
    width: auto;
  }

  .tahap-label {
    font-weight: 600;
    font-size: 0.85rem;
    color: #475569;
  }

  .tahap-select {
    padding: 0.1rem 0.35rem;
    border: none;
    background: transparent;
    font-weight: 700;
    color: #4f46e5;
    outline: none;
    cursor: pointer;
    font-family: inherit;
    font-size: 0.9rem;
  }

  :global(.search-icon) {
    color: #94a3b8;
    flex-shrink: 0;
  }

  .search-input {
    border: none;
    background: transparent;
    font-size: 0.92rem;
    font-family: inherit;
    color: #1e293b;
    width: 100%;
    outline: none;
  }

  .btn-clear-search {
    background: #e2e8f0;
    color: #475569;
    border: none;
    border-radius: 50%;
    width: 20px;
    height: 20px;
    font-size: 0.85rem;
    line-height: 1;
    cursor: pointer;
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .btn-clear-search:hover {
    background: #cbd5e1;
  }

  .btn-action-primary {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.6rem 1.2rem;
    border-radius: 8px;
    border: none;
    font-weight: 800;
    font-size: 0.9rem;
    font-family: inherit;
    cursor: pointer;
    background: var(--color-primary, #4f46e5);
    color: #fff;
    transition: all 0.2s;
  }

  .btn-action-primary:disabled {
    background: #94a3b8;
    cursor: not-allowed;
  }

  .info-banner {
    display: flex;
    align-items: flex-start;
    gap: 0.55rem;
    background: #eef2ff;
    border: 1px solid #c7d2fe;
    color: #3730a3;
    padding: 0.75rem 1rem;
    border-radius: 10px;
    font-size: 0.86rem;
    line-height: 1.45;
  }

  .filter-toolbar {
    display: flex;
    align-items: center;
  }

  .toggle-scored {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    font-size: 0.86rem;
    font-weight: 600;
    color: #475569;
    cursor: pointer;
  }

  .alert-error {
    background: #fef2f2;
    color: #dc2626;
    border: 1px solid #fecaca;
    padding: 0.85rem 1rem;
    border-radius: 10px;
    font-weight: 600;
    font-size: 0.9rem;
  }

  .table-container {
    background: #fff;
    border-radius: 12px;
    border: 1px solid #e2e8f0;
    overflow-x: auto;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.02);
  }

  .data-table {
    width: 100%;
    border-collapse: collapse;
    text-align: left;
  }

  .data-table th,
  .data-table td {
    padding: 0.95rem 1.15rem;
    border-bottom: 1px solid #e2e8f0;
    vertical-align: top;
  }

  .data-table th {
    background: #f8fafc;
    font-size: 0.82rem;
    font-weight: 700;
    color: #475569;
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .text-center {
    text-align: center;
  }

  .siswa-nama {
    font-weight: 700;
    color: #0f172a;
    font-size: 0.96rem;
  }

  .siswa-nisn {
    font-size: 0.8rem;
    color: #64748b;
    margin-top: 0.15rem;
  }

  .siswa-score-meta {
    margin-top: 0.4rem;
  }

  .badge-scored,
  .badge-unscored {
    display: inline-block;
    font-size: 0.75rem;
    font-weight: 700;
    padding: 0.18rem 0.55rem;
    border-radius: 999px;
  }

  .badge-scored {
    background: #ecfdf5;
    color: #047857;
    border: 1px solid #a7f3d0;
  }

  .badge-unscored {
    background: #f1f5f9;
    color: #64748b;
    border: 1px solid #cbd5e1;
  }

  .catatan-textarea {
    width: 100%;
    box-sizing: border-box;
    resize: vertical;
    min-height: 62px;
    background-color: #f8fafc;
    border: 1px solid #cbd5e1;
    color: #1e293b;
    font-size: 0.9rem;
    border-radius: 8px;
    padding: 0.55rem 0.85rem;
    outline: none;
    font-family: inherit;
    transition: all 0.2s;
  }

  .catatan-textarea:focus {
    background-color: #fff;
    border-color: var(--color-primary, #4f46e5);
    box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
  }

  .row-actions-bar {
    margin-top: 0.5rem;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;
  }

  .row-status-text {
    font-size: 0.78rem;
    font-weight: 700;
  }

  .status-dirty {
    color: #d97706;
  }

  .status-saved {
    color: #059669;
  }

  .row-buttons {
    display: flex;
    gap: 0.45rem;
    flex-wrap: wrap;
  }

  .btn-row-generate,
  .btn-row-save {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.38rem 0.75rem;
    border-radius: 7px;
    font-size: 0.8rem;
    font-weight: 700;
    font-family: inherit;
    cursor: pointer;
    transition: all 0.18s;
  }

  .btn-row-generate {
    background: #fff;
    color: #4f46e5;
    border: 1px solid #c7d2fe;
  }

  .btn-row-generate:hover:not(:disabled) {
    background: #eef2ff;
    border-color: #4f46e5;
  }

  .btn-row-save {
    background: #059669;
    color: #fff;
    border: 1px solid #059669;
  }

  .btn-row-save:hover:not(:disabled) {
    background: #047857;
  }

  .btn-row-generate:disabled,
  .btn-row-save:disabled {
    opacity: 0.48;
    cursor: not-allowed;
  }

  .loading-state,
  .empty-state-feature {
    text-align: center;
    padding: 3rem 1.5rem;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    color: #64748b;
  }

  .empty-state-feature h3 {
    margin: 0.75rem 0 0.25rem;
    color: #0f172a;
  }

  .btn-reset-filter {
    margin-top: 0.75rem;
    background: #4f46e5;
    color: #fff;
    border: none;
    border-radius: 8px;
    padding: 0.55rem 1.1rem;
    font-weight: 700;
    font-size: 0.875rem;
    cursor: pointer;
    font-family: inherit;
  }

  @media (max-width: 720px) {
    .action-buttons {
      width: 100%;
    }
    .search-bar {
      flex: 1;
      width: 100%;
      min-width: 0;
    }
    .btn-action-primary {
      width: 100%;
      justify-content: center;
    }
    .data-table thead {
      display: none;
    }
    .data-table,
    .data-table tbody,
    .data-table tr,
    .data-table td {
      display: block;
      width: 100%;
      box-sizing: border-box;
    }
    .data-table tr {
      border-bottom: 1px solid #e2e8f0;
      padding: 0.75rem;
    }
    .data-table td {
      border-bottom: none;
      padding: 0.35rem 0;
      text-align: left;
    }
    .data-table td[data-label='No'] {
      display: none;
    }
  }
</style>
