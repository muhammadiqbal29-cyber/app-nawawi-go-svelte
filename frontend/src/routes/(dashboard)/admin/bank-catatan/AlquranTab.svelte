<script>
  import { onMount } from 'svelte';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import Icon from '$lib/components/ui/Icon.svelte';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let catatanList = $state([]);
  let loading = $state(true);
  let error = $state('');

  let showModal = $state(false);
  let isEditing = $state(false);
  let editId = $state(null);
  let saving = $state(false);
  let deletingId = $state(null);

  let formData = $state({
    kelancaran: 'Semua Kriteria',
    tajwid: 'Semua Kriteria',
    makharij: 'Semua Kriteria',
    teks_catatan: ''
  });

  const kriteriaOptions = [
    'Semua Kriteria',
    'Mumtaz',
    'Jayyid Jiddan',
    'Jayyid',
    'Maqbul',
    "Dha'if"
  ];

  onMount(async () => {
    await loadData();
  });

  async function loadData() {
    loading = true;
    error = '';
    try {
      const res = await fetch(`${apiUrl}/api/bank-catatan-tahfiz-v2`, {
        credentials: 'include'
      });
      if (res.ok) {
        catatanList = await res.json() || [];
      } else {
        const body = await res.json();
        throw new Error(body.error || 'Gagal memuat data bank catatan');
      }
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  function openCreateModal() {
    isEditing = false;
    editId = null;
    formData = {
      kelancaran: 'Semua Kriteria',
      tajwid: 'Semua Kriteria',
      makharij: 'Semua Kriteria',
      teks_catatan: ''
    };
    showModal = true;
  }

  function openEditModal(catatan) {
    isEditing = true;
    editId = catatan.id;
    formData = {
      kelancaran: catatan.kelancaran,
      tajwid: catatan.tajwid,
      makharij: catatan.makharij,
      teks_catatan: catatan.teks_catatan
    };
    showModal = true;
  }

  function closeModal() {
    showModal = false;
  }

  async function handleSubmit() {
    if (!formData.teks_catatan.trim()) {
      toastStore.show('Teks catatan tidak boleh kosong', 'error');
      return;
    }

    saving = true;
    try {
      const url = isEditing 
        ? `${apiUrl}/api/bank-catatan-tahfiz-v2/${editId}`
        : `${apiUrl}/api/bank-catatan-tahfiz-v2`;
      
      const res = await fetch(url, {
        method: isEditing ? 'PUT' : 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify(formData)
      });

      if (res.ok) {
        toastStore.show(`Catatan berhasil ${isEditing ? 'diperbarui' : 'ditambahkan'}`, 'success');
        closeModal();
        await loadData();
      } else {
        const body = await res.json();
        throw new Error(body.error || 'Gagal menyimpan catatan');
      }
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      saving = false;
    }
  }

  async function deleteCatatan(id) {
    if (deletingId) return;
    if (
      !(await modalStore.show({
        title: 'Hapus Catatan?',
        message: 'Apakah Anda yakin ingin menghapus template catatan ini?',
        confirmText: 'Ya, Hapus',
        variant: 'danger'
      }))
    )
      return;

    deletingId = id;
    try {
      const res = await fetch(`${apiUrl}/api/bank-catatan-tahfiz-v2/${id}`, {
        method: 'DELETE',
        credentials: 'include'
      });

      if (res.ok) {
        toastStore.show('Catatan berhasil dihapus', 'success');
        await loadData();
      } else {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.error || 'Gagal menghapus catatan');
      }
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      deletingId = null;
    }
  }
</script>


<div>
  <div class="header-actions" style="display: flex; justify-content: flex-end; margin-bottom: 1rem;">
    <button type="button" class="btn-primary" onclick={openCreateModal}>
      <Icon name="plus" size={18} />
      Tambah Catatan
    </button>
  </div>

  {#if error}
    <div class="alert-error">{error}</div>
  {/if}

  {#if loading}
    <div class="loading-state">Memuat data...</div>
  {:else}
    <div class="card table-card">
      <div class="table-responsive">
        <table class="data-table">
          <thead>
            <tr>
              <th style="width: 5%;">No</th>
              <th style="width: 15%;">Kelancaran</th>
              <th style="width: 15%;">Tajwid</th>
              <th style="width: 15%;">Makharijul Huruf</th>
              <th style="width: 40%;">Teks Catatan</th>
              <th style="width: 10%;" class="text-center">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {#if catatanList.length === 0}
              <tr>
                <td colspan="6" class="text-center py-4">Belum ada data bank catatan.</td>
              </tr>
            {:else}
              {#each catatanList as c, i}
                <tr>
                  <td>{i + 1}</td>
                  <td><span class="badge {c.kelancaran === 'Semua Kriteria' ? 'badge-neutral' : 'badge-primary'}">{c.kelancaran}</span></td>
                  <td><span class="badge {c.tajwid === 'Semua Kriteria' ? 'badge-neutral' : 'badge-primary'}">{c.tajwid}</span></td>
                  <td><span class="badge {c.makharij === 'Semua Kriteria' ? 'badge-neutral' : 'badge-primary'}">{c.makharij}</span></td>
                  <td class="text-catatan">{c.teks_catatan}</td>
                  <td>
                    <div class="action-buttons justify-center">
                      <button type="button" class="btn-icon" title="Edit" aria-label="Edit catatan" onclick={() => openEditModal(c)}>
                        <Icon name="edit2" size={16} />
                      </button>
                      <button type="button" class="btn-icon text-error" title="Hapus" aria-label="Hapus catatan" disabled={deletingId === c.id} onclick={() => deleteCatatan(c.id)}>
                        <Icon name="trash" size={16} />
                      </button>
                    </div>
                  </td>
                </tr>
              {/each}
            {/if}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
</div>

{#if showModal}
  <div class="modal-backdrop" onclick={(e) => { if (e.target === e.currentTarget) closeModal(); }} role="presentation">
    <div class="modal-content" role="dialog" aria-modal="true" tabindex="-1">
      <div class="modal-header">
        <h2>{isEditing ? 'Edit' : 'Tambah'} Bank Catatan</h2>
        <button type="button" class="close-btn" onclick={closeModal} aria-label="Tutup modal">
          <Icon name="x" size={20} />
        </button>
      </div>
      
      <div class="modal-body">
        <form id="catatanForm" onsubmit={(e) => { e.preventDefault(); handleSubmit(); }}>
          
          <div class="alert-info mb-4">
            Pilih <strong>Semua Kriteria</strong> jika kriteria tersebut diabaikan (cocok untuk apa saja).
          </div>

          <div class="form-group">
            <label for="kelancaran">Predikat Kelancaran</label>
            <select id="kelancaran" class="form-input" bind:value={formData.kelancaran}>
              {#each kriteriaOptions as option}
                <option value={option}>{option}</option>
              {/each}
            </select>
          </div>

          <div class="form-group">
            <label for="tajwid">Predikat Tajwid</label>
            <select id="tajwid" class="form-input" bind:value={formData.tajwid}>
              {#each kriteriaOptions as option}
                <option value={option}>{option}</option>
              {/each}
            </select>
          </div>

          <div class="form-group">
            <label for="makharij">Predikat Makharijul Huruf</label>
            <select id="makharij" class="form-input" bind:value={formData.makharij}>
              {#each kriteriaOptions as option}
                <option value={option}>{option}</option>
              {/each}
            </select>
          </div>

          <div class="form-group">
            <label for="teks_catatan">Teks Catatan <span class="required">*</span></label>
            <textarea 
              id="teks_catatan" 
              class="form-input" 
              bind:value={formData.teks_catatan} 
              rows="4" 
              placeholder="Masukkan teks catatan rapor yang akan digenerate"
              required
            ></textarea>
          </div>
        </form>
      </div>

      <div class="modal-footer">
        <button class="btn-outline" onclick={closeModal} type="button">Batal</button>
        <button class="btn-primary" type="submit" form="catatanForm" disabled={saving}>
          {#if saving}
            <span class="spinner-small"></span> Menyimpan...
          {:else}
            Simpan
          {/if}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .page-container {
    padding: 2rem;
    max-width: 1200px;
    margin: 0 auto;
  }

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 2rem;
  }

  .page-title {
    font-size: 1.5rem;
    font-weight: 700;
    color: var(--color-text, #1e293b);
    margin: 0 0 0.5rem 0;
  }

  .page-subtitle {
    color: var(--color-text-muted, #64748b);
    margin: 0;
  }

  .card {
    background: white;
    border-radius: 12px;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1);
    overflow: hidden;
  }

  .table-responsive {
    overflow-x: auto;
  }

  .data-table {
    width: 100%;
    border-collapse: collapse;
  }

  .data-table th, .data-table td {
    padding: 1rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    text-align: left;
  }

  .data-table th {
    background: var(--color-surface-hover, #f8fafc);
    font-weight: 600;
    color: var(--color-text-muted, #64748b);
    font-size: 0.875rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .text-center {
    text-align: center !important;
  }

  .action-buttons {
    display: flex;
    gap: 0.5rem;
  }

  .justify-center {
    justify-content: center;
  }

  .btn-icon {
    background: none;
    border: none;
    padding: 0.5rem;
    border-radius: 6px;
    cursor: pointer;
    color: var(--color-text-muted, #64748b);
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .btn-icon:hover {
    background: var(--color-surface-hover, #f1f5f9);
    color: var(--color-primary, #22c55e);
  }

  .text-error { color: var(--color-error, #ef4444); }
  .text-error:hover {
    color: var(--color-error, #ef4444);
    background: #fef2f2;
  }

  .badge {
    display: inline-block;
    padding: 0.25rem 0.75rem;
    border-radius: 9999px;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .badge-primary {
    background: #dcfce7;
    color: #166534;
  }

  .badge-neutral {
    background: #f1f5f9;
    color: #64748b;
  }

  .text-catatan {
    font-size: 0.875rem;
    line-height: 1.5;
    color: var(--color-text, #334155);
  }

  /* Form & Modal Styles */
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-content {
    background: white;
    width: 100%;
    max-width: 500px;
    border-radius: 12px;
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
    display: flex;
    flex-direction: column;
    max-height: 90vh;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.25rem 1.5rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
  }

  .modal-header h2 {
    margin: 0;
    font-size: 1.25rem;
    color: var(--color-text, #1e293b);
  }

  .close-btn {
    background: none;
    border: none;
    cursor: pointer;
    color: var(--color-text-muted, #64748b);
    padding: 0.25rem;
    border-radius: 4px;
  }

  .close-btn:hover {
    background: var(--color-surface-hover, #f1f5f9);
  }

  .modal-body {
    padding: 1.5rem;
    overflow-y: auto;
  }

  .modal-footer {
    padding: 1.25rem 1.5rem;
    border-top: 1px solid var(--color-border, #e2e8f0);
    display: flex;
    justify-content: flex-end;
    gap: 1rem;
  }

  .form-group {
    margin-bottom: 1.25rem;
  }

  .form-group label {
    display: block;
    margin-bottom: 0.5rem;
    font-weight: 500;
    color: var(--color-text, #1e293b);
  }

  .required {
    color: var(--color-error, #ef4444);
  }

  .form-input {
    width: 100%;
    box-sizing: border-box;
    padding: 0.625rem;
    border: 1px solid var(--color-border, #cbd5e1);
    border-radius: 6px;
    font-family: inherit;
    font-size: 0.875rem;
  }

  .form-input:focus {
    outline: none;
    border-color: var(--color-primary, #22c55e);
    box-shadow: 0 0 0 2px rgba(34, 197, 94, 0.2);
  }

  textarea.form-input {
    resize: vertical;
  }

  .btn-primary {
    background: var(--color-primary, #22c55e);
    color: white;
    border: none;
    padding: 0.625rem 1.25rem;
    border-radius: 6px;
    font-weight: 600;
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    transition: background 0.2s;
  }

  .btn-primary:hover:not(:disabled) {
    background: var(--color-primary-hover, #16a34a);
  }

  .btn-primary:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .btn-outline {
    background: white;
    color: var(--color-text, #334155);
    border: 1px solid var(--color-border, #cbd5e1);
    padding: 0.625rem 1.25rem;
    border-radius: 6px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .btn-outline:hover {
    background: var(--color-surface-hover, #f8fafc);
  }

  .alert-info {
    background: #eff6ff;
    color: #1e3a8a;
    padding: 1rem;
    border-radius: 6px;
    font-size: 0.875rem;
    border-left: 4px solid #3b82f6;
  }

  .mb-4 {
    margin-bottom: 1rem;
  }

  .alert-error {
    background: #fef2f2;
    color: #991b1b;
    padding: 1rem;
    border-radius: 8px;
    margin-bottom: 1.5rem;
    border: 1px solid #fecaca;
  }
</style>
