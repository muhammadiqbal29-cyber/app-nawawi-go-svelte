<script>
  import { onMount } from 'svelte';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import { page } from '$app/stores';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { goto } from '$app/navigation';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import { guruState } from '$lib/guruState.svelte.js';
  import {
    generateDiniyahCatatanForStudent,
    summarizeSiswaDiniyahScores
  } from '$lib/components/rapor/diniyahCatatanUtils.js';
  import { saveCatatanRaporEntries } from '$lib/components/rapor/alquranCatatanUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let kelasId = $derived($page.params.kelas_id);
  let kelasLabel = $derived($page.url.searchParams.get('kelas') || `Kelas #${kelasId}`);
  let rombel = $derived($page.url.searchParams.get('rombel') || '__kosong__');
  let rombelText = $derived(rombel === '__kosong__' ? 'Tanpa Rombel' : `Rombel ${rombel}`);
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || String(guruState.activeSekolahId || '1'));
  let paramTaId = $derived($page.url.searchParams.get('tahun_ajaran_id') || String(guruState.activeTahunId || ''));
  let paramSemId = $derived($page.url.searchParams.get('semester_id') || String(guruState.activeSemesterId || ''));

  let loading = $state(false);
  let saving = $state(false);
  let rowBusyId = $state(null);
  let error = $state('');

  // data = [{ siswa_id, nama, nisn, hasNilai, jumlahMapel, rata_rata, predikat, mapelTertinggi, mapelTerendah, catatan, savedCatatan }]
  let siswaData = $state([]);
  let bankCatatanList = $state([]);
  let kriteriaPenilaian = $state([]);
  let searchQuery = $state('');
  let filterOnlyScored = $state(false);

  let dirtyRows = $derived(siswaData.filter((s) => (s.catatan || '') !== (s.savedCatatan || '')));
  let hasUnsavedChanges = $derived(dirtyRows.length > 0);
  let filteredSiswa = $derived(
    siswaData
      .filter((s) => (s.nama || '').toLowerCase().includes(searchQuery.trim().toLowerCase()))
      .filter((s) => (filterOnlyScored ? s.hasNilai : true))
  );

  onMount(loadData);

  async function loadData() {
    loading = true;
    error = '';
    try {
      // 1. Ambil data rapor diniyah masal untuk kalkulasi rata-rata
      const params = new SvelteURLSearchParams({ rombel });
      if (paramTaId) params.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.set('semester_id', paramSemId);
      const resRapor = await fetch(`${apiUrl}/api/guru/kelas/${kelasId}/rapor-diniyah-masal?${params.toString()}`, {
        credentials: 'include'
      });
      if (!resRapor.ok) throw new Error('Gagal memuat data rapor diniyah');
      const raporData = await resRapor.json();

      // 2. Ambil catatan rapor yang sudah ada
      const paramsCatatan = new SvelteURLSearchParams({
        jenis_rapor: 'diniyah',
        sekolah_id: sekolahId,
        rombel
      });
      if (paramTaId) paramsCatatan.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) paramsCatatan.set('semester_id', paramSemId);
      const resCatatan = await fetch(`${apiUrl}/api/guru/kelas/${kelasId}/catatan-rapor?${paramsCatatan.toString()}`, {
        credentials: 'include'
      });
      let existingCatatan = [];
      if (resCatatan.ok) {
        const body = await resCatatan.json();
        existingCatatan = body.catatan || [];
      }

      // 3. Ambil kriteria penilaian diniyah & bank catatan diniyah
      let loadedKriteria = [];
      try {
        const [resKriteria, resBank] = await Promise.all([
          fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/konfigurasi-nilai-diniyah`, { credentials: 'include' }),
          fetch(`${apiUrl}/api/guru/bank-catatan-diniyah`, { credentials: 'include' })
        ]);
        if (resKriteria.ok) {
          const konfigBody = await resKriteria.json();
          loadedKriteria = konfigBody.kriteria_penilaian || [];
        }
        if (resBank.ok) {
          bankCatatanList = (await resBank.json()) || [];
        }
      } catch (err) {
        console.warn("Gagal mengambil kriteria/bank catatan diniyah, menggunakan fallback.", err);
      }
      kriteriaPenilaian = loadedKriteria;

      // Map catatan
      const map = {};
      existingCatatan.forEach(c => {
        map[c.siswa_id] = c.catatan;
      });

      // Process data siswa & hitung rata-rata
      siswaData = (raporData || [])
        .map((item) => summarizeSiswaDiniyahScores(item, loadedKriteria, map))
        .sort((a, b) => a.nama.localeCompare(b.nama));

    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  async function generateForStudent(siswa) {
    if (!siswa.hasNilai) {
      toastStore.show(`${siswa.nama} belum memiliki nilai Diniyah untuk di-generate catatannya.`, 'warning');
      return;
    }

    rowBusyId = siswa.siswa_id;
    try {
      if (bankCatatanList.length === 0) {
        const resBank = await fetch(`${apiUrl}/api/guru/bank-catatan-diniyah`, { credentials: 'include' });
        if (resBank.ok) {
          bankCatatanList = (await resBank.json()) || [];
        }
      }

      const res = generateDiniyahCatatanForStudent(siswa, bankCatatanList, {
        kriteriaPenilaian
      });
      if (!res.updated) {
        toastStore.show(`${siswa.nama} belum memiliki nilai Diniyah yang dapat di-generate.`, 'warning');
        return;
      }

      const currentTrimmed = (siswa.catatan || '').trim();
      const nextTrimmed = (res.catatan || '').trim();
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
        row.siswa_id === siswa.siswa_id ? { ...row, catatan: res.catatan } : row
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
        jenisRapor: 'diniyah',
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
    goto('/guru/rapor/diniyah');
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
        jenisRapor: 'diniyah',
        entries: dirtyRows.map((r) => ({ siswa_id: r.siswa_id, catatan: r.catatan || '' }))
      });

      siswaData = siswaData.map((row) =>
        updatedMap.has(row.siswa_id)
          ? { ...row, savedCatatan: updatedMap.get(row.siswa_id) }
          : row
      );
      toastStore.show(`${updatedMap.size} catatan Diniyah berhasil disimpan`, 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal menyimpan perubahan catatan', 'error');
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head>
  <title>Catatan Masal Diniyah - {kelasLabel}</title>
</svelte:head>

<div class="page-container">
  <div class="page-header-actions">
    <div>
      <button
        type="button"
        class="back-link"
        onclick={handleBack}
      >
        <Icon name="arrowLeft" size={16} /> Kembali
      </button>
      <h1 class="page-title">Catatan Rapor Diniyah</h1>
      <p class="page-subtitle">{kelasLabel} · {rombelText} · {siswaData.length} siswa</p>
    </div>

    <div class="action-buttons">
      <div class="search-bar">
        <Icon name="search" size={16} class="search-icon" />
        <input type="text" bind:value={searchQuery} placeholder="Cari nama siswa..." class="search-input" />
        {#if searchQuery}
          <button type="button" class="btn-clear-search" aria-label="Hapus pencarian" onclick={() => (searchQuery = '')}>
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
      Catatan dibuat <strong>per masing-masing anak</strong>. Tombol <strong>Generate</strong> dan <strong>Simpan</strong> hanya memperbarui siswa tersebut agar tidak menimpa catatan guru atau wali kelas lain.
    </span>
  </div>

  <div class="filter-toolbar">
    <label class="toggle-scored">
      <input type="checkbox" bind:checked={filterOnlyScored} />
      <span>Hanya tampilkan siswa yang sudah dinilai</span>
    </label>
  </div>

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
            <th style="width: 25%;">Nama Siswa</th>
            <th style="width: 12%; text-align: center;">Rata-rata Nilai</th>
            <th style="width: 58%;">Catatan Rapor (Per Anak)</th>
          </tr>
        </thead>
        <tbody>
          {#each filteredSiswa as siswa, index (siswa.siswa_id)}
            {@const isDirty = (siswa.catatan || '') !== (siswa.savedCatatan || '')}
            {@const isBusy = rowBusyId === siswa.siswa_id}
            <tr>
              <td class="text-center">{index + 1}</td>
              <td>
                <div class="siswa-nama">{siswa.nama}</div>
                <div class="siswa-nisn">NISN: {siswa.nisn || '-'}</div>
              </td>
              <td class="text-center">
                {#if siswa.hasNilai}
                  <span class="badge {siswa.rata_rata >= 70 ? 'badge-success' : 'badge-warning'}">
                    {siswa.rata_rata.toFixed(1)}
                  </span>
                {:else}
                  <span class="badge badge-muted">-</span>
                {/if}
              </td>
              <td>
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
                      disabled={saving || isBusy || !siswa.hasNilai}
                      title={!siswa.hasNilai
                        ? 'Belum ada nilai Diniyah untuk siswa ini'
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
  }

  .page-header-actions {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    gap: 1rem;
    margin-bottom: 1.5rem;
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
    color: #6366f1;
  }

  .search-bar {
    display: inline-flex;
    align-items: center;
    background: #fff;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.5rem 0.85rem;
    gap: 0.5rem;
    width: 250px;
    box-shadow: 0 1px 2px rgba(0,0,0,0.05);
  }
  :global(.search-icon) {
    color: #94a3b8;
    flex-shrink: 0;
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
  .search-input {
    border: none;
    background: transparent;
    font-size: 0.95rem;
    font-family: inherit;
    color: #1e293b;
    width: 100%;
    outline: none;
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
    gap: 0.5rem;
  }

  .btn-action-primary {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.6rem 1.25rem;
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
    margin-bottom: 0.75rem;
  }

  .filter-toolbar {
    display: flex;
    align-items: center;
    margin-bottom: 0.75rem;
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

  .catatan-textarea {
    width: 100%;
    box-sizing: border-box;
    resize: vertical;
    min-height: 60px;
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

  .form-input {
    background-color: var(--color-background, #f8fafc);
    border: 1px solid var(--color-border, #e2e8f0);
    color: var(--color-text, #1e293b);
    font-size: 0.9rem;
    border-radius: 8px;
    padding: 0.55rem 0.9rem;
    outline: none;
    transition: all 0.2s;
    font-family: inherit;
  }

  .form-input:focus {
    border-color: var(--color-primary, #4f46e5);
    box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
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
    padding: 1rem 1.25rem;
    border-bottom: 1px solid #e2e8f0;
  }

  .data-table th {
    background: #f8fafc;
    font-weight: 800;
    color: #475569;
    font-size: 0.85rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .data-table tbody tr:hover {
    background: #f8fafc;
  }

  .siswa-nama {
    font-weight: 800;
    color: #1e293b;
    font-size: 0.95rem;
    margin-bottom: 0.2rem;
  }

  .siswa-nisn {
    font-size: 0.8rem;
    color: #64748b;
    font-weight: 600;
  }

  .text-center {
    text-align: center;
  }
  
  .badge {
    display: inline-block;
    padding: 0.25rem 0.6rem;
    border-radius: 9999px;
    font-size: 0.85rem;
    font-weight: 800;
  }
  
  .badge-success {
    background-color: #dcfce7;
    color: #166534;
  }
  
  .badge-warning {
    background-color: #fef9c3;
    color: #854d0e;
  }

  .badge-muted {
    background-color: #f1f5f9;
    color: #64748b;
  }

  .loading-state,
  .empty-state-feature {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 260px;
    text-align: center;
    color: #64748b;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 2rem;
    font-weight: 700;
  }

  .empty-state-feature h3 {
    margin: 1rem 0 0.35rem;
    color: #1e293b;
  }

  .alert-error {
    margin-bottom: 1rem;
    padding: 0.75rem 1rem;
    border-radius: 8px;
    font-size: 0.875rem;
    font-weight: 700;
    background: #fef2f2;
    color: #dc2626;
    border: 1px solid #fecaca;
  }

  @media (max-width: 720px) {
    .page-header-actions {
      flex-direction: column;
      align-items: stretch;
    }
    
    .action-buttons {
      width: 100%;
      flex-direction: column;
    }
    
    .btn-action-primary {
      width: 100%;
      justify-content: center;
    }
  }

  /* --- Mobile Card Layout Injected --- */
  @media (max-width: 768px) {
    .table-container {
      background: transparent !important;
      border: none !important;
      box-shadow: none !important;
      padding: 0 !important;
    }
    .data-table, .data-table tbody, .data-table tr, .data-table td {
      display: block;
      width: 100%;
    }
    .data-table thead {
      display: none;
    }
    .data-table tr {
      margin-bottom: 1.25rem;
      border: 1px solid #cbd5e1;
      border-radius: 12px;
      background: #fff;
      box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05);
      overflow: hidden;
    }
    .data-table td {
      padding: 1rem;
      border-bottom: 1px solid #f1f5f9;
      text-align: left !important;
    }
    .data-table td:last-child {
      border-bottom: none;
      background-color: #f8fafc;
    }
    .siswa-nama {
      font-size: 1.1rem;
      color: #0f172a;
    }
    .search-bar {
      width: 100%;
    }
    textarea, .form-input {
      width: 100% !important;
      min-width: 0 !important;
    }
  }
</style>

