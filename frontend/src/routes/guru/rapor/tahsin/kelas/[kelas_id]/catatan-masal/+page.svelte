<script>
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { goto } from '$app/navigation';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import { guruState } from '$lib/guruState.svelte.js';
  import { computeTahsinRaporSummary } from '$lib/components/rapor/raporUtils.js';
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

  let siswaData = $state([]);
  let searchQuery = $state('');
  let filterOnlyScored = $state(false);

  let dirtyRows = $derived(siswaData.filter((s) => (s.catatan || '') !== (s.savedCatatan || '')));
  let hasUnsavedChanges = $derived(dirtyRows.length > 0);

  let filteredSiswa = $derived(
    siswaData
      .filter((s) => (s.nama || '').toLowerCase().includes(searchQuery.toLowerCase()))
      .filter((s) => (filterOnlyScored ? s.hasNilai : true))
  );
  let hasAnyCatatan = $derived(siswaData.some((s) => (s.catatan || '').trim().length > 0));

  onMount(loadData);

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

      // 1. Ambil data rapor tahsin masal + konfigurasi skala unit
      const [resMasal, resCatatan, resKonfig] = await Promise.all([
        fetch(`${apiUrl}/api/guru/kelas/${kelasId}/tahsin-masal?${params.toString()}`, {
          credentials: 'include'
        }),
        (() => {
          const paramsCatatan = new SvelteURLSearchParams({
            jenis_rapor: 'tahsin',
            sekolah_id: sekolahId
          });
          if (rombel && rombel !== '__kosong__') paramsCatatan.append('rombel', rombel);
          if (paramTaId) paramsCatatan.set('tahun_ajaran_id', paramTaId);
          if (paramSemId) paramsCatatan.set('semester_id', paramSemId);
          return fetch(`${apiUrl}/api/guru/kelas/${kelasId}/catatan-rapor?${paramsCatatan.toString()}`, {
            credentials: 'include'
          });
        })(),
        fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/konfigurasi-nilai-tahfiz${paramTaId ? `?tahun_ajaran_id=${paramTaId}` : ''}`, {
          credentials: 'include'
        }).catch(() => null)
      ]);

      if (!resMasal.ok) throw new Error('Gagal memuat data ujian tahsin siswa');
      const rawData = await resMasal.json();

      let configTahsinMaks = null;
      let configKriteria = [];
      if (resKonfig && resKonfig.ok) {
        const kData = await resKonfig.json().catch(() => null);
        if (kData && Number(kData.tahsin_skor_maks) > 0) configTahsinMaks = Number(kData.tahsin_skor_maks);
        if (kData && Array.isArray(kData.kriteria_penilaian)) configKriteria = kData.kriteria_penilaian;
      }

      let catMap = {};
      if (resCatatan.ok) {
        const body = await resCatatan.json();
        (body.catatan || []).forEach((c) => {
          catMap[c.siswa_id] = c.catatan;
        });
      }

      // 3. Process siswa
      siswaData = (rawData || [])
        .map((item) => {
          const s = item.siswa || {};
          const header = item.nilai;
          const hasNilai = !!(
            header &&
            header.jilid &&
            item.details &&
            item.details.some((d) => d?.nilai !== null && d?.nilai !== undefined)
          );
          const jilid = header?.jilid || 1;
          const allInd = item.indikator_list || [];
          const currentInd = allInd.filter((ind) => ind.jilid === jilid);
          const skorMaks = Number(item.skor_maks ?? header?.skor_maks ?? configTahsinMaks ?? 100);
          const kriteria =
            Array.isArray(item.kriteria_penilaian) && item.kriteria_penilaian.length > 0
              ? item.kriteria_penilaian
              : configKriteria;

          const sum = computeTahsinRaporSummary({
            indikators: currentInd,
            details: item.details || [],
            nilaiHeader: header,
            kriteriaPenilaian: kriteria,
            skorMaks
          });

          const initialCatatan = catMap[s.id] || item.catatan || header?.catatan || '';
          return {
            siswa_id: s.id,
            nama: s.nama_lengkap,
            nisn: s.nisn,
            jilid,
            hasNilai,
            rata_rata: sum.nilaiAkhir,
            predikat: hasNilai ? sum.predikat : '-',
            catatan: initialCatatan,
            savedCatatan: initialCatatan
          };
        })
        .sort((a, b) => (a.nama || '').localeCompare(b.nama || ''));
    } catch (err) {
      error = err.message || 'Gagal memuat data';
    } finally {
      loading = false;
    }
  }

  async function kosongkanSemuaCatatan() {
    if (!hasAnyCatatan) return;

    const ok = await modalStore.show({
      title: 'Kosongkan Semua Catatan?',
      message:
        'Semua catatan evaluasi Tahsin pada halaman ini akan dikosongkan. Klik Simpan Perubahan untuk menerapkan ke rapor.',
      confirmText: 'Ya, Kosongkan',
      cancelText: 'Batal',
      variant: 'warning'
    });
    if (!ok) return;

    siswaData = siswaData.map((s) => ({
      ...s,
      catatan: ''
    }));

    toastStore.show('Semua catatan dikosongkan. Klik Simpan Perubahan untuk menyimpan ke rapor.', 'info');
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
    goto('/guru/rapor/tahsin');
  }

  async function saveSingleStudent(siswa) {
    rowBusyId = siswa.siswa_id;
    try {
      const nextText = siswa.catatan || '';
      await saveCatatanRaporEntries(apiUrl, {
        sekolahId,
        tahunAjaranId: parseInt(paramTaId, 10) || Number(guruState.activeTahunId) || 0,
        semesterId: parseInt(paramSemId, 10) || Number(guruState.activeSemesterId) || 0,
        jenisRapor: 'tahsin',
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
        jenisRapor: 'tahsin',
        entries: dirtyRows.map((r) => ({ siswa_id: r.siswa_id, catatan: r.catatan || '' }))
      });

      siswaData = siswaData.map((row) =>
        updatedMap.has(row.siswa_id)
          ? { ...row, savedCatatan: updatedMap.get(row.siswa_id) }
          : row
      );
      toastStore.show(`${updatedMap.size} catatan rapor ujian tahsin berhasil disimpan`, 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal menyimpan perubahan catatan', 'error');
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head>
  <title>Catatan Masal Rapor Tahsin - {kelasLabel}</title>
</svelte:head>

<div class="page-container">
  <div class="page-header">
    <button type="button" class="btn-back" onclick={handleBack}>
      <Icon name="chevronLeft" size={16} /> Kembali
    </button>
    <div>
      <p class="eyebrow">Rapor Ujian Tahsin</p>
      <h1>Isi Catatan Evaluasi Masal</h1>
      <p class="subtitle">{kelasLabel} • {rombelText}</p>
    </div>
  </div>

  {#if error}
    <div class="alert-error">{error}</div>
  {/if}

  <div class="info-banner">
    <Icon name="info" size={16} />
    <span>
      Catatan otomatis Tahsin sementara dinonaktifkan karena indikator tiap jilid berbeda. Biarkan kosong (tampil <code>-</code> di rapor) atau isi manual per anak — tombol <strong>Simpan</strong> &amp; <strong>Simpan Perubahan</strong> hanya menyimpan siswa yang diubah agar tidak menimpa catatan penguji lain.
    </span>
  </div>

  <div class="top-bar">
    <div class="search-bar">
      <Icon name="search" size={16} class="search-icon" />
      <input
        type="text"
        bind:value={searchQuery}
        placeholder="Cari nama siswa..."
        class="search-input"
      />
      {#if searchQuery}
        <button type="button" class="btn-clear-search" aria-label="Hapus pencarian" onclick={() => (searchQuery = '')}>
          ×
        </button>
      {/if}
    </div>

    <div class="action-buttons">
      <label class="toggle-scored">
        <input type="checkbox" bind:checked={filterOnlyScored} />
        <span>Hanya yang sudah dinilai</span>
      </label>

      <button
        class="btn-clear-notes"
        onclick={kosongkanSemuaCatatan}
        disabled={loading || saving || !hasAnyCatatan}
        type="button"
      >
        <Icon name="trash" size={16} /> Kosongkan Catatan
      </button>

      <button class="btn-save" onclick={simpanSemuaPerubahan} disabled={saving || loading || !hasUnsavedChanges} type="button">
        <Icon name="save" size={16} />
        {saving
          ? 'Menyimpan...'
          : hasUnsavedChanges
            ? `Simpan Perubahan (${dirtyRows.length})`
            : 'Simpan Perubahan'}
      </button>
    </div>
  </div>

  {#if loading}
    <div class="loading-box">Memuat data siswa...</div>
  {:else if siswaData.length === 0}
    <div class="empty-state">
      <Icon name="users" size={48} />
      <h3>Tidak ada siswa di rombel ini</h3>
    </div>
  {:else if filteredSiswa.length === 0}
    <div class="empty-state">
      <Icon name="search" size={40} />
      <h3>Tidak ada siswa yang sesuai dengan filter</h3>
      <button type="button" class="btn-reset-filter" onclick={() => { searchQuery = ''; filterOnlyScored = false; }}>
        Reset Filter
      </button>
    </div>
  {:else}
    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th class="w-12 text-center">No</th>
            <th>Siswa</th>
            <th class="w-32 text-center">Iqro</th>
            <th class="w-32 text-center">Nilai Akhir (0–100)</th>
            <th class="w-40 text-center">Predikat</th>
            <th>Catatan / Evaluasi Guru Pembimbing</th>
          </tr>
        </thead>
        <tbody>
          {#each filteredSiswa as item, idx (item.siswa_id)}
            {@const isDirty = (item.catatan || '') !== (item.savedCatatan || '')}
            {@const isBusy = rowBusyId === item.siswa_id}
            <tr class:row-unscored={!item.hasNilai}>
              <td class="text-center text-gray-500 font-semibold" data-label="No">{idx + 1}</td>
              <td data-label="Siswa">
                <div class="student-name">{item.nama}</div>
                <div class="student-nisn">NISN: {item.nisn || '-'}</div>
              </td>
              <td class="text-center" data-label="Iqro">
                {#if item.hasNilai}
                  <span class="badge-jilid">Jilid {item.jilid}</span>
                {:else}
                  <span class="badge-empty">Belum Dinilai</span>
                {/if}
              </td>
              <td class="text-center" data-label="Nilai">
                {#if item.hasNilai}
                  <span class="score-text">{item.rata_rata}</span>
                {:else}
                  <span class="text-gray-400">-</span>
                {/if}
              </td>
              <td class="text-center" data-label="Predikat">
                {#if item.hasNilai}
                  <span class="predikat-badge">{item.predikat}</span>
                {:else}
                  <span class="text-gray-400">-</span>
                {/if}
              </td>
              <td data-label="Catatan">
                <textarea
                  bind:value={item.catatan}
                  placeholder={item.hasNilai
                    ? 'Tulis evaluasi kemajuan bacaan Iqro siswa...'
                    : 'Siswa belum memiliki nilai ujian tahsin'}
                  rows="2"
                  class="catatan-textarea"
                ></textarea>
                <div class="row-actions-bar">
                  <div class="row-status-text">
                    {#if isDirty}
                      <span class="status-dirty">Belum disimpan</span>
                    {:else if (item.savedCatatan || '').trim()}
                      <span class="status-saved">Tersimpan</span>
                    {/if}
                  </div>
                  <button
                    type="button"
                    class="btn-row-save"
                    onclick={() => saveSingleStudent(item)}
                    disabled={saving || isBusy || !isDirty}
                  >
                    <Icon name="save" size={14} />
                    {isBusy ? 'Menyimpan...' : 'Simpan'}
                  </button>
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
    max-width: 1200px;
    margin: 0 auto;
    padding: 1.5rem;
  }

  .page-header {
    display: flex;
    align-items: flex-start;
    gap: 1rem;
    margin-bottom: 1.5rem;
  }

  .btn-back {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    background: #f1f5f9;
    color: #475569;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.5rem 0.9rem;
    font-size: 0.85rem;
    font-weight: 600;
    cursor: pointer;
    margin-top: 0.25rem;
    transition: all 0.15s;
  }

  .btn-back:hover {
    background: #e2e8f0;
    color: #1e293b;
  }

  .eyebrow {
    margin: 0 0 0.25rem;
    color: #0b7c3d;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    font-size: 0.75rem;
  }

  .page-header h1 {
    margin: 0;
    font-size: 1.5rem;
    color: #0f172a;
    font-weight: 800;
  }

  .subtitle {
    margin: 0.25rem 0 0;
    color: #64748b;
    font-size: 0.9rem;
  }

  .alert-error {
    background: #fef2f2;
    border: 1px solid #fecaca;
    color: #dc2626;
    padding: 0.75rem 1rem;
    border-radius: 8px;
    margin-bottom: 1rem;
  }

  .info-banner {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    background: #eff6ff;
    border: 1px solid #bfdbfe;
    color: #1e40af;
    padding: 0.7rem 1rem;
    border-radius: 8px;
    font-size: 0.85rem;
    margin-bottom: 1rem;
  }

  .info-banner code {
    background: rgba(255, 255, 255, 0.8);
    padding: 0.05rem 0.35rem;
    border-radius: 4px;
    font-weight: 700;
  }

  .top-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 1rem;
    margin-bottom: 1.25rem;
  }

  .search-bar {
    position: relative;
    display: flex;
    align-items: center;
    width: 280px;
  }

  :global(.search-icon) {
    position: absolute;
    left: 0.75rem;
    color: #94a3b8;
  }

  .search-input {
    width: 100%;
    padding: 0.5rem 2rem 0.5rem 2.25rem;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    font-size: 0.875rem;
    outline: none;
  }

  .btn-clear-search {
    position: absolute;
    right: 0.55rem;
    background: #e2e8f0;
    color: #475569;
    border: none;
    border-radius: 50%;
    width: 20px;
    height: 20px;
    font-size: 0.85rem;
    line-height: 1;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .btn-clear-search:hover {
    background: #cbd5e1;
  }

  .search-input:focus {
    border-color: #0b7c3d;
    box-shadow: 0 0 0 2px rgba(11, 124, 61, 0.15);
  }

  .action-buttons {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .toggle-scored {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.85rem;
    font-weight: 600;
    color: #475569;
    cursor: pointer;
  }

  .btn-clear-notes {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    background: #fff;
    color: #b91c1c;
    border: 1px solid #fecaca;
    border-radius: 8px;
    padding: 0.55rem 1rem;
    font-size: 0.85rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.15s;
  }

  .btn-clear-notes:hover:not(:disabled) {
    background: #fef2f2;
    border-color: #f87171;
  }

  .btn-save {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    background: #0b7c3d;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.55rem 1.25rem;
    font-size: 0.85rem;
    font-weight: 700;
    cursor: pointer;
    box-shadow: 0 2px 4px rgba(11, 124, 61, 0.2);
    transition: all 0.15s;
  }

  .btn-save:hover {
    background: #096330;
  }

  .btn-clear-notes:disabled,
  .btn-save:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .table-container {
    background: white;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    overflow-x: auto;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  }

  .data-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.875rem;
  }

  .data-table th {
    background: #f8fafc;
    color: #475569;
    font-weight: 700;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid #e2e8f0;
    text-align: left;
  }

  .data-table td {
    padding: 0.75rem 1rem;
    border-bottom: 1px solid #f1f5f9;
    vertical-align: middle;
  }

  .row-unscored {
    background: #fafafa;
    opacity: 0.8;
  }

  .student-name {
    font-weight: 700;
    color: #1e293b;
  }

  .student-nisn {
    font-size: 0.75rem;
    color: #64748b;
  }

  .badge-jilid {
    display: inline-block;
    padding: 0.2rem 0.6rem;
    background: #dbeafe;
    color: #1d4ed8;
    border-radius: 999px;
    font-size: 0.75rem;
    font-weight: 700;
  }

  .badge-empty {
    display: inline-block;
    padding: 0.2rem 0.6rem;
    background: #f1f5f9;
    color: #64748b;
    border-radius: 999px;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .score-text {
    font-weight: 800;
    font-size: 0.95rem;
    color: #0b7c3d;
  }

  .predikat-badge {
    font-weight: 600;
    font-size: 0.8rem;
    color: #334155;
  }

  .catatan-textarea {
    width: 100%;
    box-sizing: border-box;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    padding: 0.45rem 0.65rem;
    font-size: 0.825rem;
    line-height: 1.4;
    font-family: inherit;
    resize: vertical;
    outline: none;
  }

  .catatan-textarea:focus {
    border-color: #0b7c3d;
    box-shadow: 0 0 0 2px rgba(11, 124, 61, 0.15);
  }

  .row-actions-bar {
    margin-top: 0.45rem;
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

  .btn-row-save {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    background: #0b7c3d;
    color: #fff;
    border: 1px solid #0b7c3d;
    border-radius: 7px;
    padding: 0.36rem 0.78rem;
    font-size: 0.8rem;
    font-weight: 700;
    font-family: inherit;
    cursor: pointer;
    transition: all 0.15s;
  }

  .btn-row-save:hover:not(:disabled) {
    background: #096330;
    border-color: #096330;
  }

  .btn-row-save:disabled {
    opacity: 0.48;
    cursor: not-allowed;
  }

  .loading-box,
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.75rem;
    text-align: center;
    padding: 3rem 1rem;
    color: #64748b;
    background: white;
    border-radius: 12px;
    border: 1px dashed #cbd5e1;
  }

  .btn-reset-filter {
    background: #0b7c3d;
    color: #fff;
    border: none;
    border-radius: 8px;
    padding: 0.55rem 1.1rem;
    font-weight: 700;
    font-size: 0.875rem;
    cursor: pointer;
    font-family: inherit;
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

  @media (max-width: 768px) {
    .page-container {
      padding: 0.75rem;
    }

    .page-header {
      flex-direction: column;
      align-items: flex-start;
    }

    .top-bar,
    .action-buttons {
      flex-direction: column;
      align-items: stretch;
      width: 100%;
    }

    .search-bar,
    .btn-clear-notes,
    .btn-save {
      width: 100%;
      justify-content: center;
    }

    .table-container {
      background: transparent;
      border: none;
      box-shadow: none;
      overflow: visible;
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
      background: #ffffff;
      border: 1px solid #cbd5e1;
      border-radius: 12px;
      margin-bottom: 1rem;
      overflow: hidden;
      box-shadow: 0 2px 4px rgba(0, 0, 0, 0.04);
    }

    .data-table td {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 0.75rem;
      text-align: left !important;
      padding: 0.75rem 1rem;
      border-bottom: 1px solid #f1f5f9;
    }

    .data-table td::before {
      content: attr(data-label);
      font-size: 0.75rem;
      font-weight: 700;
      color: #64748b;
      text-transform: uppercase;
      flex-shrink: 0;
    }

    .data-table td:last-child {
      flex-direction: column;
      align-items: stretch;
      border-bottom: none;
      background: #f8fafc;
    }
  }
</style>
