<script>
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import { onMount } from 'svelte';
  import Icon from '$lib/components/ui/Icon.svelte';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
  let guruList = $state([]);
  let sekolahList = $state([]);
  let searchQuery = $state('');
  let loading = $state(true);
  let deletingId = $state(null);
  let error = $state('');

  let filteredGuru = $derived.by(() => {
    const q = searchQuery.toLowerCase().trim();
    if (!q) return guruList;
    return guruList.filter((g) => {
      const nama = (g.nama_lengkap || '').toLowerCase();
      const email = (g.user?.email || '').toLowerCase();
      const jenjangs = getJenjangList(g.akses_sekolah).join(' ').toLowerCase();
      return nama.includes(q) || email.includes(q) || jenjangs.includes(q);
    });
  });

  onMount(async () => {
    await Promise.all([loadGuru(), loadSekolah()]);
  });

  async function loadSekolah() {
    try {
      const res = await fetch(`${apiUrl}/api/sekolah?limit=100`, { credentials: 'include' });
      if (res.ok) {
        const body = await res.json();
        sekolahList = body.data || [];
      }
    } catch (e) {
      console.error('Gagal memuat data sekolah:', e);
    }
  }

  async function loadGuru() {
    try {
      const res = await fetch(`${apiUrl}/api/guru`, { credentials: 'include' });
      if (res.ok) {
        guruList = (await res.json()) || [];
      } else {
        error = 'Gagal memuat data guru';
      }
    } catch (e) {
      error = e.message || 'Terjadi kesalahan jaringan';
    } finally {
      loading = false;
    }
  }

  function getJenjangList(aksesSekolahStr) {
    if (!aksesSekolahStr || aksesSekolahStr === '[]') return [];
    try {
      const aksesMap = JSON.parse(aksesSekolahStr);
      // aksesMap is usually { "1": ["fitur1", "fitur2"], "2": [] }
      const sekolahIds = Object.keys(aksesMap).map(id => parseInt(id, 10));
      const jenjangSet = new Set();
      
      for (const sId of sekolahIds) {
        const sekolah = sekolahList.find(s => s.id === sId);
        if (sekolah && sekolah.jenjang) {
          jenjangSet.add(sekolah.jenjang);
        }
      }
      return Array.from(jenjangSet);
    } catch (e) {
      return [];
    }
  }

  async function deleteGuru(guru) {
    if (deletingId) return;
    if (
      !(await modalStore.show({
        title: 'Hapus Data Guru?',
        message: `Apakah Anda yakin ingin menghapus data "${guru.nama_lengkap}"? Data dipindahkan ke Bak Sampah.`,
        confirmText: 'Ya, Hapus',
        variant: 'danger'
      }))
    )
      return;
    deletingId = guru.id;
    try {
      const res = await fetch(`${apiUrl}/api/guru/${guru.id}`, {
        method: 'DELETE',
        credentials: 'include'
      });
      if (res.ok) {
        toastStore.show('Data guru berhasil dihapus', 'success');
        await loadGuru();
      } else {
        const body = await res.json().catch(() => ({}));
        toastStore.show('Gagal: ' + (body.message || res.statusText), 'error');
      }
    } catch {
      toastStore.show('Terjadi kesalahan jaringan', 'error');
    } finally {
      deletingId = null;
    }
  }

  async function downloadTemplate() {
    try {
      const res = await fetch(`${apiUrl}/api/guru/template-import`, { credentials: 'include' });
      if (!res.ok) throw new Error('Gagal mengunduh template');
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'template_import_guru.xlsx';
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    } catch (e) {
      toastStore.show(e.message || 'Gagal mengunduh template', 'error');
    }
  }

  let fileInput;
  let isImporting = $state(false);

  async function handleImport(event) {
    const file = event.target.files[0];
    if (!file) return;

    if (!file.name.endsWith('.xlsx')) {
      toastStore.show('Hanya mendukung file Excel (.xlsx)', 'warning');
      if (fileInput) fileInput.value = '';
      return;
    }

    isImporting = true;
    error = '';
    const formData = new FormData();
    formData.append('excel_file', file);

    try {
      const res = await fetch(`${apiUrl}/api/guru/import`, {
        method: 'POST',
        credentials: 'include',
        body: formData
      });
      const data = await res.json();
      if (res.ok) {
        let msg = `Import Selesai!\nBerhasil: ${data.data.berhasil}\nDilewati: ${data.data.dilewati}\nGagal: ${data.data.gagal}`;
        if (data.data.errors && data.data.errors.length > 0) {
          msg += `\n\nDetail Error:\n${data.data.errors.slice(0, 5).join('\n')}`;
        }
        toastStore.show(msg, data.data.gagal > 0 ? 'warning' : 'success', 6000);
        loadGuru();
      } else {
        error = data.message || 'Gagal melakukan import';
        toastStore.show(error, 'error');
      }
    } catch {
      error = 'Terjadi kesalahan saat mengunggah file';
      toastStore.show(error, 'error');
    } finally {
      isImporting = false;
      if (fileInput) fileInput.value = '';
    }
  }
</script>

<div class="page-container">
  <div class="header">
    <div class="title-group">
      <div class="icon-wrapper">
        <Icon name="users" size={28} />
      </div>
      <div>
        <h1>Manajemen Guru</h1>
        <p>Kelola data guru, jadwal masuk, dan hak akses fitur sistem.</p>
      </div>
    </div>
    <div class="header-actions">
      <button type="button" class="btn-outline" onclick={downloadTemplate}>
        <Icon name="download" size={18} /> Template
      </button>
      <button
        type="button"
        class="btn-secondary"
        onclick={() => fileInput.click()}
        disabled={isImporting}
      >
        <Icon name="import" size={18} />
        {isImporting ? 'Mengimport...' : 'Import Excel'}
      </button>
      <input
        type="file"
        accept=".xlsx"
        style="display: none;"
        bind:this={fileInput}
        onchange={handleImport}
      />
      <a href="/admin/guru/tambah" class="btn-primary">
        <Icon name="plus" size={18} /> Tambah Guru
      </a>
    </div>
  </div>

  {#if error}
    <div class="alert alert-error" role="alert">{error}</div>
  {/if}

  <div class="card">
    <div class="table-toolbar">
      <div class="search-box">
        <span class="search-icon"><Icon name="search" size={16} /></span>
        <input
          type="text"
          class="search-input"
          placeholder="Cari nama guru, email, atau jenjang..."
          bind:value={searchQuery}
        />
        {#if searchQuery}
          <button
            type="button"
            class="search-clear"
            onclick={() => (searchQuery = '')}
            aria-label="Hapus pencarian"
          >
            <Icon name="x" size={14} />
          </button>
        {/if}
      </div>
      <span class="count-meta">{filteredGuru.length} guru</span>
    </div>

    {#if loading}
      <div class="loading">Memuat data guru...</div>
    {:else if guruList.length === 0}
      <div class="empty-state">Belum ada data guru yang terdaftar.</div>
    {:else if filteredGuru.length === 0}
      <div class="empty-state">Tidak ada guru yang cocok dengan "{searchQuery}".</div>
    {:else}
      <div class="table-container">
        <table>
          <thead>
            <tr>
              <th>No</th>
              <th>Nama Lengkap</th>
              <th>Email</th>
              <th>Jenjang yang Diakses</th>
              <th>Jam Kerja</th>
              <th>Status</th>
              <th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            {#each filteredGuru as guru, index (guru.id || index)}
              <tr>
                <td>{index + 1}</td>
                <td class="font-bold">{guru.nama_lengkap}</td>
                <td>{guru.user?.email || '-'}</td>
                <td>
                  <div class="jenjang-badges">
                    {#each getJenjangList(guru.akses_sekolah) as jenjang}
                      <span class="badge badge-jenjang">{jenjang}</span>
                    {:else}
                      <span class="text-muted">-</span>
                    {/each}
                  </div>
                </td>
                <td>
                  <span class="badge badge-gray"
                    >{guru.jam_masuk || '-'} - {guru.jam_pulang || '-'}</span
                  >
                </td>
                <td>
                  {#if guru.status_aktif}
                    <span class="badge badge-success">Aktif</span>
                  {:else}
                    <span class="badge badge-error">Nonaktif</span>
                  {/if}
                </td>
                <td>
                  <div class="action-buttons">
                    <a
                      href={`/admin/guru/${guru.id}`}
                      class="btn-icon btn-edit"
                      title="Edit Guru"
                      aria-label="Edit {guru.nama_lengkap}"
                    >
                      <Icon name="edit" size={16} />
                    </a>
                    <button
                      type="button"
                      class="btn-icon btn-delete"
                      title="Hapus Guru"
                      aria-label="Hapus {guru.nama_lengkap}"
                      disabled={deletingId === guru.id}
                      onclick={() => deleteGuru(guru)}
                    >
                      <Icon name="trash" size={16} />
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
</div>

<style>
  .page-container {
    padding: 1.5rem;
    max-width: 1200px;
    margin: 0 auto;
  }
  .header {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
    margin-bottom: 1.5rem;
  }
  .title-group {
    display: flex;
    align-items: center;
    gap: 1rem;
  }
  .icon-wrapper {
    background: #e0e7ff;
    color: #4f46e5;
    padding: 1rem;
    border-radius: 1rem;
    display: flex;
  }
  .header h1 {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 700;
    color: #1e293b;
  }
  .header p {
    margin: 0.25rem 0 0;
    color: #64748b;
  }
  .btn-primary {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    background: #4f46e5;
    color: white;
    padding: 0.75rem 1.25rem;
    border-radius: 0.5rem;
    font-weight: 600;
    text-decoration: none;
    transition: background 0.2s;
  }
  .btn-primary:hover {
    background: #4338ca;
  }

  .btn-outline {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    background: transparent;
    color: #4f46e5;
    padding: 0.75rem 1.25rem;
    border: 1px solid #4f46e5;
    border-radius: 0.5rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }
  .btn-outline:hover {
    background: #e0e7ff;
  }

  .btn-secondary {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    background: #f8fafc;
    color: #475569;
    padding: 0.75rem 1.25rem;
    border: 1px solid #cbd5e1;
    border-radius: 0.5rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }
  .btn-secondary:hover {
    background: #f1f5f9;
    color: #1e293b;
  }
  .btn-secondary:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }
  .card {
    background: white;
    border-radius: 1rem;
    border: 1px solid #e2e8f0;
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05);
    overflow: hidden;
  }
  .table-container {
    overflow-x: auto;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    text-align: left;
  }
  th,
  td {
    padding: 1rem;
    border-bottom: 1px solid #f1f5f9;
    font-size: 0.9rem;
  }
  th {
    background: #f8fafc;
    font-weight: 600;
    color: #475569;
    text-transform: uppercase;
    font-size: 0.75rem;
    letter-spacing: 0.05em;
  }
  .font-bold {
    font-weight: 600;
    color: #1e293b;
  }

  .table-toolbar {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid #f1f5f9;
    background: #ffffff;
  }
  .search-box {
    position: relative;
    display: flex;
    align-items: center;
    flex: 1 1 240px;
    max-width: 360px;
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
    padding: 0.55rem 2rem 0.55rem 2.25rem;
    border: 1px solid #cbd5e1;
    border-radius: 0.5rem;
    font-size: 0.875rem;
  }
  .search-clear {
    position: absolute;
    right: 0.45rem;
    width: 24px;
    height: 24px;
    border-radius: 4px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #64748b;
  }
  .count-meta {
    font-size: 0.85rem;
    color: #64748b;
    font-weight: 600;
  }
  .badge {
    padding: 0.25rem 0.5rem;
    border-radius: 999px;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .header-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.65rem;
    align-items: center;
  }
  .badge-gray {
    background: #f1f5f9;
    color: #475569;
  }
  .badge-success {
    background: #dcfce3;
    color: #166534;
  }
  .badge-error {
    background: #fee2e2;
    color: #991b1b;
  }
  .badge-jenjang {
    background: #eef2ff;
    color: #4f46e5;
    border: 1px solid #c7d2fe;
  }
  .jenjang-badges {
    display: flex;
    flex-wrap: wrap;
    gap: 0.35rem;
  }
  .text-muted {
    color: #94a3b8;
    font-size: 0.85rem;
  }

  .action-buttons {
    display: flex;
    gap: 0.5rem;
  }
  .btn-icon {
    display: inline-flex;
    padding: 0.5rem;
    border-radius: 0.375rem;
    border: none;
    cursor: pointer;
    transition: background 0.2s;
  }
  .btn-edit {
    background: #f1f5f9;
    color: #3b82f6;
    text-decoration: none;
  }
  .btn-edit:hover {
    background: #e0f2fe;
  }
  .btn-delete {
    background: #fef2f2;
    color: #ef4444;
  }
  .btn-delete:hover {
    background: #fee2e2;
  }

  .loading,
  .empty-state {
    padding: 3rem;
    text-align: center;
    color: #64748b;
  }
  .alert {
    padding: 1rem;
    border-radius: 0.5rem;
    margin-bottom: 1rem;
  }
  .alert-error {
    background: #fee2e2;
    color: #991b1b;
    border: 1px solid #fecaca;
  }
</style>
