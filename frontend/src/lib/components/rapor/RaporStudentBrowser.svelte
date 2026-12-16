<script>
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState } from '$lib/guruState.svelte.js';
  import { appendQueryParam, defaultKelasLabel, formatRombelLabel } from './raporBrowserUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let {
    headTitle,
    eyebrow = 'Rapor',
    title,
    subtitle,
    sessionKey,
    unscoredLabel = 'Belum Dinilai',
    kelasQueryParams = {},
    beforeLoadClasses = null,
    buildCatatanMasalHref = null,
    buildPrintMasalHref = null,
    buildSiswaHref,
    loadStatusMap = null,
    formatKelasLabelFn = defaultKelasLabel
  } = $props();

  let kelasList = $state([]);
  let selectedKelas = $state(null);
  let siswaList = $state([]);
  let statusMap = $state({});
  let searchQuery = $state('');
  let filterOnlyScored = $state(false);
  let loadingKelas = $state(false);
  let loadingSiswa = $state(false);
  let error = $state('');

  let effectSeq = 0;
  let selectionSeq = 0;

  let scoredCount = $derived(siswaList.filter((s) => Boolean(statusMap[s.id])).length);

  let filteredSiswa = $derived(
    siswaList
      .filter((s) => (s.nama_lengkap || '').toLowerCase().includes(searchQuery.toLowerCase()))
      .filter((s) => (filterOnlyScored ? Boolean(statusMap[s.id]) : true))
  );

  $effect(() => {
    const sekolahId = guruState.activeSekolahId;
    const taId = guruState.activeTahunId;
    const semId = guruState.activeSemesterId;
    if (!sekolahId || !taId || !semId) return;

    const currentEffectSeq = ++effectSeq;
    let cancelled = false;

    (async () => {
      if (beforeLoadClasses) {
        const shouldContinue = await beforeLoadClasses(sekolahId, guruState);
        if (cancelled || currentEffectSeq !== effectSeq || shouldContinue === false) return;
      }

      await loadKelas(sekolahId, taId, semId);
      if (cancelled || currentEffectSeq !== effectSeq) return;

      if (typeof window !== 'undefined') {
        const saved = sessionKey ? sessionStorage.getItem(sessionKey) : null;
        if (saved) {
          try {
            const k = JSON.parse(saved);
            const matched =
              k && kelasList.find((item) => item.id === k.id && (item.rombel || '') === (k.rombel || ''));
            if (matched) {
              await pilihKelas(matched);
              return;
            }
            if (sessionKey) sessionStorage.removeItem(sessionKey);
          } catch (e) {
            console.error('Gagal restore kelas:', e);
          }
        }

        const paramKelasId = new URLSearchParams(window.location.search).get('selectedKelasId');
        if (paramKelasId) {
          const matchedFromParam = kelasList.find((item) => String(item.id) === String(paramKelasId));
          if (matchedFromParam) {
            await pilihKelas(matchedFromParam);
            return;
          }
        }
      }

      selectedKelas = null;
      siswaList = [];
      statusMap = {};
    })();

    return () => {
      cancelled = true;
    };
  });

  async function loadKelas(sekolahId, taId, semId) {
    if (!sekolahId) return;
    loadingKelas = true;
    error = '';
    try {
      const params = new SvelteURLSearchParams();
      if (taId) params.set('tahun_ajaran_id', String(taId));
      if (semId) params.set('semester_id', String(semId));
      Object.entries(kelasQueryParams || {}).forEach(([key, value]) => {
        if (value !== undefined && value !== null && value !== '') {
          params.set(key, String(value));
        }
      });

      const res = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/kelas?${params.toString()}`, {
        credentials: 'include'
      });
      if (!res.ok) throw new Error('Gagal memuat data kelas.');
      kelasList = await res.json();
    } catch (err) {
      error = err.message;
    } finally {
      loadingKelas = false;
    }
  }

  async function pilihKelas(kelas) {
    const currentSelectionSeq = ++selectionSeq;
    selectedKelas = kelas;
    searchQuery = '';
    filterOnlyScored = false;
    error = '';
    statusMap = {};

    if (typeof window !== 'undefined' && sessionKey) {
      sessionStorage.setItem(sessionKey, JSON.stringify(kelas));
    }

    loadingSiswa = true;
    try {
      const params = new SvelteURLSearchParams({ rombel: kelas.rombel || '__kosong__' });
      if (guruState.activeTahunId) params.set('tahun_ajaran_id', String(guruState.activeTahunId));
      if (guruState.activeSemesterId) params.set('semester_id', String(guruState.activeSemesterId));

      const siswaPromise = fetch(`${apiUrl}/api/guru/kelas/${kelas.id}/siswa?${params.toString()}`, {
        credentials: 'include'
      }).then(async (res) => {
        if (!res.ok) throw new Error('Gagal memuat daftar siswa.');
        const data = await res.json();
        return data.data || data || [];
      });

      const statusPromise = loadStatusMap
        ? Promise.resolve()
            .then(() => loadStatusMap(apiUrl, kelas, guruState))
            .catch(() => ({}))
        : Promise.resolve({});

      const [loadedSiswa, loadedStatus] = await Promise.all([siswaPromise, statusPromise]);
      if (currentSelectionSeq !== selectionSeq) return;

      siswaList = loadedSiswa;
      statusMap = loadedStatus || {};
    } catch (err) {
      if (currentSelectionSeq !== selectionSeq) return;
      error = err.message;
    } finally {
      if (currentSelectionSeq === selectionSeq) {
        loadingSiswa = false;
      }
    }
  }

  function resetKelas() {
    selectionSeq++;
    selectedKelas = null;
    siswaList = [];
    statusMap = {};
    searchQuery = '';
    filterOnlyScored = false;
    error = '';
    if (typeof window !== 'undefined' && sessionKey) {
      sessionStorage.removeItem(sessionKey);
    }
  }

  function resetFilter() {
    searchQuery = '';
    filterOnlyScored = false;
  }
</script>

<svelte:head>
  <title>{headTitle}</title>
</svelte:head>

<div class="page-container">
  <div class="page-header">
    <a href="/guru/rapor" class="btn-back-rapor">
      <Icon name="chevronLeft" size={16} /> Daftar Rapor
    </a>
    <div>
      <p class="eyebrow">{eyebrow}</p>
      <h1>{title}</h1>
      <p class="subtitle">{subtitle}</p>
    </div>
  </div>

  {#if error}
    <div class="alert-error">{error}</div>
  {/if}

  {#if !guruState.activeSekolahId}
    <div class="empty-state">
      <Icon name="grid" size={48} />
      <h3>Pilih Jenjang Sekolah</h3>
      <p>Silakan pilih jenjang sekolah terlebih dahulu.</p>
      <button type="button" class="btn-pick-jenjang" onclick={() => (guruState.showJenjangModal = true)}>
        Pilih Jenjang
      </button>
    </div>
  {:else if !selectedKelas}
    {#if loadingKelas}
      <div class="loading-box">Memuat kelas...</div>
    {:else if kelasList.length === 0}
      <div class="empty-state">
        <Icon name="info" size={48} />
        <h3>Belum ada kelas</h3>
      </div>
    {:else}
      <div class="kelas-grid">
        {#each kelasList as kelas (`${kelas.id}-${kelas.rombel || ''}`)}
          <button type="button" class="kelas-card" onclick={() => pilihKelas(kelas)}>
            <div class="kelas-icon"><Icon name="book" size={20} /></div>
            <div class="kelas-card-text">
              <span class="kelas-name">{formatKelasLabelFn(kelas)}</span>
              <span class="kelas-rombel">{formatRombelLabel(kelas.rombel)}</span>
              <span class="kelas-count">{kelas.jumlah_siswa || 0} siswa</span>
            </div>
            <Icon name="chevronRight" size={18} />
          </button>
        {/each}
      </div>
    {/if}
  {:else}
    {@const catatanMasalHref = buildCatatanMasalHref ? buildCatatanMasalHref(selectedKelas, guruState) : null}
    {@const printMasalHref = buildPrintMasalHref ? buildPrintMasalHref(selectedKelas, guruState) : null}

    <div class="selected-header">
      <div class="header-left">
        <button type="button" class="btn-back" onclick={resetKelas}>
          <Icon name="chevronLeft" size={16} /> Ganti Kelas
        </button>
        <div class="selected-kelas">
          <Icon name="book" size={16} />
          <strong>{formatKelasLabelFn(selectedKelas)}</strong>
          <span class="badge">{formatRombelLabel(selectedKelas.rombel)}</span>
        </div>
      </div>
      {#if catatanMasalHref || printMasalHref}
        <div class="header-actions">
          {#if catatanMasalHref}
            <a href={catatanMasalHref} class="btn-catatan-masal">
              <Icon name="edit" size={16} /> Isi Catatan Masal
            </a>
          {/if}
          {#if printMasalHref}
            {@const printAllHref = appendQueryParam(printMasalHref, 'only_scored', '0')}
            {@const printScoredHref = appendQueryParam(printMasalHref, 'only_scored', '1')}
            <a href={printAllHref} class="btn-print-masal">
              <Icon name="printer" size={16} /> Cetak Rapor Masal (Semua)
            </a>
            <a
              href={scoredCount > 0 ? printScoredHref : '#'}
              class="btn-print-masal-scored"
              class:is-disabled={scoredCount === 0}
              aria-disabled={scoredCount === 0}
              onclick={(e) => {
                if (scoredCount === 0) e.preventDefault();
              }}
            >
              <Icon name="printer" size={16} /> Cetak Masal (Sudah Dinilai · {scoredCount})
            </a>
          {/if}
        </div>
      {/if}
    </div>

    <div class="filter-bar">
      <div class="search-bar">
        <Icon name="search" size={16} class="search-icon" />
        <input type="text" bind:value={searchQuery} placeholder="Cari nama siswa..." class="search-input" />
        {#if searchQuery}
          <button type="button" class="btn-clear-search" aria-label="Hapus pencarian" onclick={() => (searchQuery = '')}>
            ×
          </button>
        {/if}
      </div>
      <label class="toggle-scored">
        <input type="checkbox" bind:checked={filterOnlyScored} />
        <span>Hanya tampilkan siswa yang telah dinilai</span>
      </label>
    </div>

    {#if loadingSiswa}
      <div class="loading-box">Memuat siswa...</div>
    {:else if siswaList.length === 0}
      <div class="empty-state">
        <Icon name="users" size={48} />
        <h3>Belum ada siswa</h3>
      </div>
    {:else if filteredSiswa.length === 0}
      <div class="empty-state">
        <Icon name="search" size={40} />
        <h3>
          {#if searchQuery && filterOnlyScored}
            Tidak ada siswa telah dinilai yang cocok dengan "{searchQuery}"
          {:else if searchQuery}
            Tidak ada siswa yang cocok dengan "{searchQuery}"
          {:else}
            Belum ada siswa yang telah dinilai di kelas ini
          {/if}
        </h3>
        <button type="button" class="btn-reset-filter" onclick={resetFilter}>
          {filterOnlyScored ? 'Reset Filter' : 'Reset Pencarian'}
        </button>
      </div>
    {:else}
      <div class="siswa-grid">
        {#each filteredSiswa as siswa (siswa.id)}
          {@const status = statusMap[siswa.id]}
          <a class="siswa-card" href={buildSiswaHref(siswa, selectedKelas, guruState)}>
            <div class="siswa-info">
              <span class="siswa-nama">{siswa.nama_lengkap}</span>
              <span class="siswa-nisn">NISN: {siswa.nisn || '-'}</span>
              {#if status}
                <div class="status-badges">
                  <span class="badge-primary">{status.primary}</span>
                  {#if status.secondary}
                    <span class="badge-score">{status.secondary}</span>
                  {/if}
                </div>
              {:else}
                <div class="status-badges">
                  <span class="badge-unscored">{unscoredLabel}</span>
                </div>
              {/if}
            </div>
            <div class="card-arrow">
              <Icon name="chevronRight" size={18} />
            </div>
          </a>
        {/each}
      </div>
    {/if}
  {/if}
</div>

<style>
  .page-container {
    max-width: 1100px;
    margin: 0 auto;
    padding: 1.5rem 1rem;
  }
  .page-header {
    margin-bottom: 1.5rem;
  }
  .btn-back-rapor {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    color: #475569;
    text-decoration: none;
    font-weight: 600;
    font-size: 0.875rem;
    margin-bottom: 0.75rem;
  }
  .btn-back-rapor:hover {
    color: #0f172a;
  }
  .eyebrow {
    margin: 0 0 0.25rem;
    color: #d97706;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.12em;
    font-size: 0.75rem;
  }
  .page-header h1 {
    margin: 0;
    font-size: 2rem;
    color: #0f172a;
  }
  .subtitle {
    margin: 0.5rem 0 0;
    color: #475569;
    line-height: 1.6;
  }

  .alert-error {
    background: #fef2f2;
    border: 1px solid #fecaca;
    color: #b91c1c;
    padding: 0.85rem 1rem;
    border-radius: 10px;
    margin-bottom: 1rem;
    font-weight: 600;
  }

  .kelas-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 0.75rem;
  }
  .kelas-card {
    display: grid;
    grid-template-columns: 40px 1fr 18px;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    background: #fff;
    cursor: pointer;
    font-family: inherit;
    text-align: left;
    transition: all 0.2s;
    color: inherit;
    font-size: 1rem;
  }
  .kelas-card:hover {
    border-color: #fbbf24;
    box-shadow: 0 4px 12px rgba(245, 158, 11, 0.1);
  }
  .kelas-icon {
    width: 40px;
    height: 40px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #fef3c7;
    color: #d97706;
  }
  .kelas-card-text {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .kelas-name {
    font-weight: 800;
    color: #1e293b;
    font-size: 0.95rem;
  }
  .kelas-rombel {
    color: #d97706;
    font-weight: 700;
    font-size: 0.85rem;
  }
  .kelas-count {
    font-size: 0.8rem;
    color: #64748b;
    font-weight: 600;
  }

  .selected-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 1rem;
    margin-bottom: 1.5rem;
    background: #fff;
    padding: 1rem 1.25rem;
    border-radius: 12px;
    border: 1px solid #e2e8f0;
  }
  .header-left {
    display: flex;
    align-items: center;
    gap: 0.85rem;
    flex-wrap: wrap;
  }
  .header-actions {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    flex-wrap: wrap;
  }
  .btn-back {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    padding: 0.45rem 0.8rem;
    color: #475569;
    font-weight: 600;
    font-size: 0.85rem;
    cursor: pointer;
    font-family: inherit;
    transition: all 0.2s;
  }
  .btn-back:hover {
    background: #f1f5f9;
    color: #0f172a;
  }
  .selected-kelas {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.95rem;
    color: #1e293b;
  }
  .badge {
    background: #ecfdf5;
    color: #0b7c3d;
    padding: 0.15rem 0.55rem;
    border-radius: 999px;
    font-size: 0.75rem;
    font-weight: 600;
  }
  .btn-catatan-masal {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    background: #f8fafc;
    color: #4f46e5;
    border: 1px solid #c7d2fe;
    padding: 0.5rem 1rem;
    border-radius: 8px;
    font-weight: 600;
    font-size: 0.875rem;
    text-decoration: none;
    transition: all 0.2s;
  }
  .btn-catatan-masal:hover {
    background: #eef2ff;
    border-color: #a5b4fc;
  }
  .btn-print-masal {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    background: #0b7c3d;
    color: #fff;
    border: 1px solid #0b7c3d;
    padding: 0.5rem 1rem;
    border-radius: 8px;
    font-weight: 600;
    font-size: 0.875rem;
    text-decoration: none;
    transition: all 0.2s;
  }
  .btn-print-masal:hover {
    background: #096330;
    border-color: #096330;
  }
  .btn-print-masal-scored {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    background: #f0fdfa;
    color: #0f766e;
    border: 1px solid #99f6e4;
    padding: 0.5rem 1rem;
    border-radius: 8px;
    font-weight: 600;
    font-size: 0.875rem;
    text-decoration: none;
    transition: all 0.2s;
  }
  .btn-print-masal-scored:hover:not(.is-disabled) {
    background: #ccfbf1;
    border-color: #5eead4;
  }
  .btn-print-masal-scored.is-disabled {
    opacity: 0.55;
    cursor: not-allowed;
    background: #f8fafc;
    color: #64748b;
    border-color: #cbd5e1;
  }

  .filter-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 1.5rem;
    flex-wrap: wrap;
  }
  .search-bar {
    display: inline-flex;
    align-items: center;
    background: #fff;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.5rem 0.85rem;
    gap: 0.5rem;
    width: 100%;
    max-width: 340px;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
  }
  .search-bar:focus-within {
    border-color: #0b7c3d;
    box-shadow: 0 0 0 3px rgba(11, 124, 61, 0.12);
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
  .toggle-scored {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.875rem;
    font-weight: 600;
    color: #334155;
    cursor: pointer;
    user-select: none;
  }
  .toggle-scored input[type='checkbox'] {
    width: 16px;
    height: 16px;
    accent-color: #0b7c3d;
    cursor: pointer;
  }

  .siswa-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 1rem;
  }
  .siswa-card {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.15rem 1.25rem;
    text-decoration: none;
    color: inherit;
    transition: all 0.2s;
  }
  .siswa-card:hover {
    border-color: #0b7c3d;
    box-shadow: 0 4px 12px rgba(11, 124, 61, 0.08);
    transform: translateY(-1px);
  }
  .siswa-card:hover .card-arrow {
    color: #0b7c3d;
  }
  .siswa-info {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    min-width: 0;
  }
  .siswa-nama {
    font-weight: 700;
    color: #0f172a;
    font-size: 0.95rem;
  }
  .siswa-nisn {
    font-size: 0.8rem;
    color: #64748b;
  }
  .status-badges {
    margin-top: 0.35rem;
    display: flex;
    align-items: center;
    gap: 0.4rem;
    flex-wrap: wrap;
  }
  .badge-primary {
    background: #dbeafe;
    color: #1e40af;
    padding: 0.15rem 0.5rem;
    border-radius: 6px;
    font-size: 0.75rem;
    font-weight: 700;
  }
  .badge-score {
    background: #ecfdf5;
    color: #065f46;
    padding: 0.15rem 0.5rem;
    border-radius: 6px;
    font-size: 0.75rem;
    font-weight: 700;
  }
  .badge-unscored {
    background: #f1f5f9;
    color: #64748b;
    padding: 0.15rem 0.5rem;
    border-radius: 6px;
    font-size: 0.75rem;
    font-weight: 600;
  }
  .card-arrow {
    color: #94a3b8;
    flex-shrink: 0;
    transition: color 0.2s;
    display: flex;
    align-items: center;
  }

  .loading-box,
  .empty-state {
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 3rem 1.5rem;
    text-align: center;
    color: #64748b;
  }
  .empty-state h3 {
    margin: 0.75rem 0 0.25rem;
    color: #1e293b;
  }
  .btn-pick-jenjang,
  .btn-reset-filter {
    margin-top: 1rem;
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
  .btn-pick-jenjang:hover,
  .btn-reset-filter:hover {
    background: #096330;
  }

  @media (max-width: 640px) {
    .selected-header {
      align-items: stretch;
    }
    .header-actions {
      width: 100%;
    }
    .btn-catatan-masal,
    .btn-print-masal,
    .btn-print-masal-scored {
      flex: 1;
      justify-content: center;
    }
    .search-bar {
      max-width: none;
    }
  }
</style>
