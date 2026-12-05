<script>
  import { onMount } from 'svelte';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import Icon from '$lib/components/ui/Icon.svelte';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  // State Tabs: 'siswa' or 'guru'
  let activeTab = $state('siswa');

  // Untuk Filter Sekolah (Siswa butuh X-Sekolah-ID)
  /** @type {any[]} */
  let sekolahList = $state([]);
  let selectedSekolahId = $state('');

  // Data table
  /** @type {any[]} */
  let trashData = $state([]);
  let searchQuery = $state('');
  let loading = $state(false);
  let bulkBusy = $state(false);
  let busyId = $state(null);
  let errorMessage = $state('');

  let filteredTrash = $derived.by(() => {
    const q = searchQuery.toLowerCase().trim();
    if (!q) return trashData;
    return trashData.filter((item) => {
      const nama = (item.nama_lengkap || '').toLowerCase();
      const idNum = (item.nisn || item.nik || '').toLowerCase();
      const email = (item.user?.email || '').toLowerCase();
      return nama.includes(q) || idNum.includes(q) || email.includes(q);
    });
  });

  // Bulk action state
  let selectedItems = $state([]);
  let isAllSelected = $derived(
    filteredTrash.length > 0 && filteredTrash.every((item) => selectedItems.includes(item.id))
  );

  function formatDeletedAt(val) {
    if (!val) return '-';
    const raw = typeof val === 'object' ? (val.Valid ? val.Time : null) : val;
    if (!raw) return '-';
    const parsed = new Date(raw);
    return Number.isNaN(parsed.getTime()) ? '-' : parsed.toLocaleString('id-ID');
  }

  onMount(async () => {
    await fetchSekolah();
  });

  async function fetchSekolah() {
    try {
      const res = await fetch(`${apiUrl}/api/sekolah`, { credentials: 'include' });
      if (res.ok) {
        const body = await res.json();
        sekolahList = body.data || [];
        if (sekolahList.length > 0) {
          selectedSekolahId = sekolahList[0].id.toString();
        }
      }
    } catch (err) {
      console.error('Gagal mengambil data sekolah', err);
    }
  }

  $effect(() => {
    // Reload data if activeTab or selectedSekolahId changes
    if (activeTab === 'siswa' && !selectedSekolahId) return;
    loadData();
  });

  async function loadData() {
    loading = true;
    errorMessage = '';
    selectedItems = [];
    try {
      let url = `${apiUrl}/api/trash/${activeTab}`;
      let headers = {};
      
      if (activeTab === 'siswa') {
        headers['X-Sekolah-ID'] = selectedSekolahId;
      }

      const res = await fetch(url, { headers, credentials: 'include' });
      if (res.ok) {
        const body = await res.json();
        trashData = body.data || [];
      } else {
        errorMessage = `Gagal memuat data bak sampah ${activeTab}.`;
      }
    } catch (err) {
      errorMessage = `Koneksi error: ${err.message}`;
    } finally {
      loading = false;
    }
  }

  function toggleSelectAll(e) {
    if (e.target.checked) {
      const ids = filteredTrash.map((item) => item.id);
      selectedItems = Array.from(new Set([...selectedItems, ...ids]));
    } else {
      const filteredIds = new Set(filteredTrash.map((item) => item.id));
      selectedItems = selectedItems.filter((id) => !filteredIds.has(id));
    }
  }

  async function bulkRestore() {
    if (selectedItems.length === 0 || bulkBusy) return;
    if (
      !(await modalStore.show({
        title: 'Pulihkan Data Terpilih?',
        message: `Pulihkan ${selectedItems.length} data terpilih ke daftar aktif?`,
        confirmText: 'Ya, Pulihkan'
      }))
    )
      return;

    bulkBusy = true;
    try {
      let headers = { 'Content-Type': 'application/json' };
      if (activeTab === 'siswa') {
        headers['X-Sekolah-ID'] = selectedSekolahId;
      }

      const res = await fetch(`${apiUrl}/api/trash/${activeTab}/restore`, {
        method: 'POST',
        headers,
        body: JSON.stringify({ ids: selectedItems }),
        credentials: 'include'
      });

      if (res.ok) {
        toastStore.show(`${activeTab} terpilih berhasil dipulihkan`, 'success');
        await loadData();
      } else {
        const body = await res.json().catch(() => ({}));
        toastStore.show(body.message || 'Gagal memulihkan data', 'error');
      }
    } catch (err) {
      toastStore.show(`Error: ${err.message}`, 'error');
    } finally {
      bulkBusy = false;
    }
  }

  async function bulkHardDelete() {
    if (selectedItems.length === 0 || bulkBusy) return;
    if (
      !(await modalStore.show({
        title: 'Hapus Permanen?',
        message: `PERINGATAN: Hapus permanen ${selectedItems.length} data terpilih? Data tidak bisa dikembalikan lagi.`,
        confirmText: 'Ya, Hapus Permanen',
        variant: 'danger'
      }))
    )
      return;

    bulkBusy = true;
    try {
      let headers = { 'Content-Type': 'application/json' };
      if (activeTab === 'siswa') {
        headers['X-Sekolah-ID'] = selectedSekolahId;
      }

      const res = await fetch(`${apiUrl}/api/trash/${activeTab}/bulk`, {
        method: 'DELETE',
        headers,
        body: JSON.stringify({ ids: selectedItems }),
        credentials: 'include'
      });

      if (res.ok) {
        toastStore.show(`Data ${activeTab} terpilih berhasil dihapus permanen`, 'success');
        await loadData();
      } else {
        const body = await res.json().catch(() => ({}));
        toastStore.show(body.message || 'Gagal menghapus data', 'error');
      }
    } catch (err) {
      toastStore.show(`Error: ${err.message}`, 'error');
    } finally {
      bulkBusy = false;
    }
  }

  async function restoreItem(id, nama) {
    if (busyId || bulkBusy) return;
    if (
      !(await modalStore.show({
        title: 'Pulihkan Data?',
        message: `Pulihkan data "${nama}"?`,
        confirmText: 'Ya, Pulihkan'
      }))
    )
      return;

    busyId = id;
    try {
      let headers = { 'Content-Type': 'application/json' };
      if (activeTab === 'siswa') headers['X-Sekolah-ID'] = selectedSekolahId;

      const res = await fetch(`${apiUrl}/api/trash/${activeTab}/restore`, {
        method: 'POST',
        headers,
        body: JSON.stringify({ ids: [id] }),
        credentials: 'include'
      });

      if (res.ok) {
        toastStore.show(`Data "${nama}" berhasil dipulihkan`, 'success');
        await loadData();
      } else {
        const body = await res.json().catch(() => ({}));
        toastStore.show(body.message || 'Gagal memulihkan data', 'error');
      }
    } catch (err) {
      toastStore.show(`Error: ${err.message}`, 'error');
    } finally {
      busyId = null;
    }
  }

  async function hardDeleteItem(id, nama) {
    if (busyId || bulkBusy) return;
    if (
      !(await modalStore.show({
        title: 'Hapus Permanen?',
        message: `PERINGATAN: Hapus permanen "${nama}"? Data tidak bisa dikembalikan lagi.`,
        confirmText: 'Ya, Hapus Permanen',
        variant: 'danger'
      }))
    )
      return;

    busyId = id;
    try {
      let headers = { 'Content-Type': 'application/json' };
      if (activeTab === 'siswa') headers['X-Sekolah-ID'] = selectedSekolahId;

      const res = await fetch(`${apiUrl}/api/trash/${activeTab}/bulk`, {
        method: 'DELETE',
        headers,
        body: JSON.stringify({ ids: [id] }),
        credentials: 'include'
      });

      if (res.ok) {
        toastStore.show(`Data "${nama}" berhasil dihapus permanen`, 'success');
        await loadData();
      } else {
        const body = await res.json().catch(() => ({}));
        toastStore.show(body.message || 'Gagal menghapus data', 'error');
      }
    } catch (err) {
      toastStore.show(`Error: ${err.message}`, 'error');
    } finally {
      busyId = null;
    }
  }

</script>

<div class="page-container">
  <div class="header-action">
    <div>
      <h2 class="page-title">Bak Sampah (Trash Bin)</h2>
      <p class="page-subtitle">Kelola data siswa dan guru yang telah dihapus (soft-delete).</p>
    </div>
  </div>

  <!-- Tabs Navigation -->
  <div class="tabs" role="tablist">
    <button
      type="button"
      role="tab"
      aria-selected={activeTab === 'siswa'}
      class="tab-btn {activeTab === 'siswa' ? 'active' : ''}"
      onclick={() => {
        activeTab = 'siswa';
        searchQuery = '';
      }}
    >
      Siswa
    </button>
    <button
      type="button"
      role="tab"
      aria-selected={activeTab === 'guru'}
      class="tab-btn {activeTab === 'guru' ? 'active' : ''}"
      onclick={() => {
        activeTab = 'guru';
        searchQuery = '';
      }}
    >
      Guru
    </button>
  </div>

  <div class="content-wrapper">
    <!-- Filter Bar -->
    <div class="filter-bar">
      {#if activeTab === 'siswa'}
        <select
          class="form-input"
          style="min-width: 210px;"
          bind:value={selectedSekolahId}
          aria-label="Filter unit sekolah"
        >
          {#each sekolahList as sek}
            <option value={sek.id.toString()}>{sek.nama_sekolah}</option>
          {/each}
        </select>
      {/if}

      <div class="search-wrap">
        <span class="search-icon"><Icon name="search" size={16} /></span>
        <input
          type="text"
          class="form-input search-input"
          placeholder="Cari nama atau NISN/NIK..."
          bind:value={searchQuery}
        />
      </div>

      <div style="flex: 1;"></div> <!-- spacer -->

      {#if selectedItems.length > 0}
        <button type="button" class="btn-primary" onclick={bulkRestore} disabled={bulkBusy}>
          <Icon name="refreshCw" size={16} /> {bulkBusy ? 'Proses...' : `Restore ${selectedItems.length}`}
        </button>
        <button type="button" class="btn-danger" onclick={bulkHardDelete} disabled={bulkBusy}>
          <Icon name="trash" size={16} /> Hapus Permanen {selectedItems.length}
        </button>
      {/if}
    </div>

    <!-- Table Data -->
    {#if loading}
      <div class="loading-state">Memuat data bak sampah...</div>
    {:else if errorMessage}
      <div class="error-message">{errorMessage}</div>
    {:else}
      <div class="table-wrapper">
        <table class="table">
          <thead>
            <tr>
              <th style="width: 40px; text-align: center;">
                <input type="checkbox" checked={isAllSelected} onchange={toggleSelectAll} style="cursor: pointer;" />
              </th>
              {#if activeTab === 'siswa'}
                <th>NISN</th>
                <th>Nama Lengkap</th>
                <th>L/P</th>
                <th>Tanggal Dihapus</th>
              {:else}
                <th>NUPTK / NIK</th>
                <th>Nama Lengkap</th>
                <th>Email Akun</th>
                <th>Tanggal Dihapus</th>
              {/if}
              <th style="width: 150px; text-align: center;">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {#each filteredTrash as item (item.id)}
              <tr>
                <td style="text-align: center;">
                  <input type="checkbox" value={item.id} bind:group={selectedItems} aria-label="Pilih {item.nama_lengkap}" style="cursor: pointer;" />
                </td>
                {#if activeTab === 'siswa'}
                  <td><strong>{item.nisn || '-'}</strong></td>
                  <td>{item.nama_lengkap}</td>
                  <td>{item.jenis_kelamin}</td>
                  <td style="color: #ef4444;">{formatDeletedAt(item.deleted_at)}</td>
                {:else}
                  <td><strong>{item.nik || '-'}</strong></td>
                  <td>{item.nama_lengkap}</td>
                  <td>{item.user ? item.user.email : '-'}</td>
                  <td style="color: #ef4444;">{formatDeletedAt(item.deleted_at)}</td>
                {/if}
                <td>
                  <div class="action-col">
                    <button
                      type="button"
                      class="btn-icon text-green"
                      title="Restore"
                      disabled={busyId === item.id || bulkBusy}
                      onclick={() => restoreItem(item.id, item.nama_lengkap)}
                    >
                      <Icon name="refreshCw" size={16} /> {busyId === item.id ? 'Proses...' : 'Restore'}
                    </button>
                    <button
                      type="button"
                      class="btn-icon text-red"
                      title="Hapus Permanen"
                      disabled={busyId === item.id || bulkBusy}
                      onclick={() => hardDeleteItem(item.id, item.nama_lengkap)}
                    >
                      <Icon name="trash" size={16} /> Hapus
                    </button>
                  </div>
                </td>
              </tr>
            {/each}
            {#if filteredTrash.length === 0}
              <tr>
                <td colspan="6" style="text-align: center; padding: 2rem; color: #64748b;">
                  {searchQuery ? `Data "${searchQuery}" tidak ditemukan.` : `Bak sampah ${activeTab} kosong.`}
                </td>
              </tr>
            {/if}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
</div>

<style>
  .page-container {
    padding: 1.5rem;
    max-width: 1200px;
    margin: 0 auto;
  }
  .header-action {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    margin-bottom: 1.5rem;
  }
  .page-title {
    font-size: 1.5rem;
    font-weight: 700;
    color: var(--color-text-main, #1e293b);
    margin: 0 0 0.25rem 0;
  }
  .page-subtitle {
    color: var(--color-text-muted, #64748b);
    margin: 0;
  }

  .tabs {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1rem;
    border-bottom: 2px solid var(--color-border, #e2e8f0);
  }
  .tab-btn {
    background: none;
    border: none;
    padding: 0.75rem 1.5rem;
    font-size: 1rem;
    font-weight: 600;
    color: var(--color-text-muted, #64748b);
    cursor: pointer;
    border-bottom: 3px solid transparent;
    transition: all 0.2s;
    margin-bottom: -2px; /* overlap border */
  }
  .tab-btn:hover {
    color: var(--color-primary, #22c55e);
  }
  .tab-btn.active {
    color: var(--color-primary, #22c55e);
    border-bottom-color: var(--color-primary, #22c55e);
  }

  .content-wrapper {
    background: white;
    border-radius: 1rem;
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05);
    padding: 1.5rem;
  }
  .filter-bar {
    display: flex;
    flex-wrap: wrap;
    gap: 0.75rem;
    margin-bottom: 1.5rem;
    align-items: center;
  }
  .search-wrap {
    position: relative;
    display: flex;
    align-items: center;
    flex: 1 1 220px;
    max-width: 300px;
  }
  .search-icon {
    position: absolute;
    left: 0.75rem;
    color: #94a3b8;
    display: flex;
    pointer-events: none;
  }
  .search-input {
    width: 100%;
    padding-left: 2.25rem !important;
  }
  .form-input {
    padding: 0.625rem 0.875rem;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.5rem;
    font-size: 0.875rem;
  }

  .loading-state,
  .error-message {
    text-align: center;
    padding: 3rem;
    color: var(--color-text-muted, #64748b);
  }
  .error-message {
    color: var(--color-error, #ef4444);
  }

  .table-wrapper {
    overflow-x: auto;
  }
  .table {
    width: 100%;
    border-collapse: collapse;
    text-align: left;
  }
  .table th {
    background-color: var(--color-surface-hover, #f8fafc);
    color: var(--color-text-muted, #64748b);
    font-weight: 600;
    font-size: 0.75rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
  }
  .table td {
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    color: var(--color-text-main, #1e293b);
    font-size: 0.9rem;
  }
  .table tr:hover {
    background-color: var(--color-surface-hover, #f8fafc);
  }

  /* Buttons */
  .btn-primary {
    background-color: var(--color-primary, #22c55e);
    color: white;
    border: none;
    padding: 0.625rem 1.25rem;
    border-radius: 0.5rem;
    font-weight: 600;
    font-size: 0.875rem;
    cursor: pointer;
    transition: all 0.2s;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
  }
  .btn-primary:hover:not(:disabled) {
    transform: translateY(-1px);
    opacity: 0.9;
  }
  .btn-primary:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }
  .btn-danger {
    background-color: var(--color-error, #ef4444);
    color: white;
    border: none;
    padding: 0.625rem 1.25rem;
    border-radius: 0.5rem;
    font-weight: 600;
    font-size: 0.875rem;
    cursor: pointer;
    transition: all 0.2s;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
  }
  .btn-danger:hover:not(:disabled) {
    transform: translateY(-1px);
    opacity: 0.9;
  }
  .btn-danger:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }
  
  .btn-icon {
    background: none;
    border: none;
    cursor: pointer;
    padding: 0.375rem;
    border-radius: 0.375rem;
    transition: all 0.2s;
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    font-size: 0.875rem;
    font-weight: 500;
  }
  .btn-icon:hover {
    background-color: var(--color-surface-hover, #e2e8f0);
  }
  .text-green {
    color: #16a34a;
  }
  .text-red {
    color: #ef4444;
  }
  
  .action-col {
    display: flex;
    gap: 0.5rem;
    justify-content: center;
    align-items: center;
  }
</style>
