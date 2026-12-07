<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import {
    generateSingleStudentCatatan,
    saveCatatanRaporEntries
  } from './alquranCatatanUtils.js';

  let {
    value = $bindable(''),
    savedValue = '',
    apiUrl,
    sekolahId,
    tahunAjaranId = '',
    semesterId = '',
    jenisRapor,
    siswaId,
    mode = 'tahfiz',
    version = 'v2',
    details = [],
    nilaiHeader = null,
    hasScored = undefined,
    kriteriaPenilaian = null,
    disabled = false,
    onSaved = null
  } = $props();

  let generating = $state(false);
  let saving = $state(false);
  let cachedBankRules = $state(null);
  let cachedBankSekolahId = $state('');

  let hasChanges = $derived((value || '') !== (savedValue || ''));

  async function handleGenerate() {
    generating = true;
    try {
      const activeSekolah = String(sekolahId || '');
      const reusableBank = cachedBankSekolahId === activeSekolah ? cachedBankRules : null;

      const result = await generateSingleStudentCatatan(apiUrl, {
        mode,
        version,
        sekolahId,
        tahunAjaranId,
        details,
        nilaiHeader,
        hasScored,
        kriteriaPenilaian,
        bankRules: reusableBank
      });

      if (result.bankRules) {
        cachedBankRules = result.bankRules;
        cachedBankSekolahId = activeSekolah;
      }

      if (!result.ok) {
        toastStore.show(result.message || 'Belum ada nilai ujian untuk siswa ini.', 'warning');
        return;
      }

      const currentTrimmed = (value || '').trim();
      const nextTrimmed = (result.catatan || '').trim();
      if (currentTrimmed && currentTrimmed !== nextTrimmed) {
        const ok = await modalStore.show({
          title: 'Timpa Catatan Siswa?',
          message:
            'Siswa ini sudah memiliki catatan. Ganti dengan hasil Generate Otomatis?',
          confirmText: 'Ya, Ganti',
          cancelText: 'Batal',
          variant: 'warning'
        });
        if (!ok) return;
      }

      value = result.catatan;
      toastStore.show(
        'Catatan siswa berhasil di-generate. Klik Simpan Catatan untuk menyimpan ke server.',
        'success'
      );
    } catch (err) {
      toastStore.show(err.message || 'Gagal men-generate catatan siswa.', 'error');
    } finally {
      generating = false;
    }
  }

  async function handleSave() {
    saving = true;
    try {
      await saveCatatanRaporEntries(apiUrl, {
        sekolahId,
        tahunAjaranId,
        semesterId,
        jenisRapor,
        entries: [{ siswa_id: Number(siswaId), catatan: value || '' }]
      });
      onSaved?.(value || '');
      toastStore.show('Catatan rapor siswa berhasil disimpan', 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal menyimpan catatan rapor.', 'error');
    } finally {
      saving = false;
    }
  }
</script>

<div class="catatan-editor-panel">
  <div class="catatan-editor-header">
    <div>
      <label class="catatan-editor-label" for="single-rapor-catatan-input">
        Catatan Evaluasi Rapor Siswa
      </label>
      <p class="catatan-editor-hint">
        Perubahan langsung tampil di pratinjau rapor. Klik Simpan Catatan agar tersimpan permanen.
      </p>
    </div>
    <div class="catatan-editor-actions">
      <button
        type="button"
        class="btn-catatan-generate"
        onclick={handleGenerate}
        disabled={disabled || generating || saving}
      >
        <Icon name="zap" size={14} />
        {generating ? 'Memproses...' : 'Generate Catatan'}
      </button>
      <button
        type="button"
        class="btn-catatan-save"
        onclick={handleSave}
        disabled={disabled || saving || generating}
      >
        <Icon name="save" size={14} />
        {saving ? 'Menyimpan...' : hasChanges ? 'Simpan Catatan*' : 'Simpan Catatan'}
      </button>
    </div>
  </div>

  <textarea
    id="single-rapor-catatan-input"
    class="catatan-editor-textarea"
    rows="3"
    placeholder="Ketik catatan rapor untuk siswa ini, atau klik Generate Catatan..."
    bind:value
    disabled={disabled || saving}
  ></textarea>
</div>

<style>
  .catatan-editor-panel {
    margin-top: 1rem;
    padding-top: 1rem;
    border-top: 1px dashed #cbd5e1;
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
  }

  .catatan-editor-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 0.75rem;
    flex-wrap: wrap;
  }

  .catatan-editor-label {
    display: block;
    font-size: 0.85rem;
    font-weight: 700;
    color: #1e293b;
  }

  .catatan-editor-hint {
    margin: 0.15rem 0 0;
    font-size: 0.78rem;
    color: #64748b;
  }

  .catatan-editor-actions {
    display: flex;
    gap: 0.5rem;
    flex-wrap: wrap;
  }

  .btn-catatan-generate,
  .btn-catatan-save {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.45rem 0.85rem;
    border-radius: 7px;
    font-size: 0.82rem;
    font-weight: 700;
    font-family: inherit;
    cursor: pointer;
    transition: all 0.18s;
  }

  .btn-catatan-generate {
    background: #ffffff;
    color: #4f46e5;
    border: 1px solid #c7d2fe;
  }

  .btn-catatan-generate:hover:not(:disabled) {
    background: #eef2ff;
    border-color: #4f46e5;
  }

  .btn-catatan-save {
    background: #4f46e5;
    color: #ffffff;
    border: 1px solid #4f46e5;
  }

  .btn-catatan-save:hover:not(:disabled) {
    background: #4338ca;
  }

  .btn-catatan-generate:disabled,
  .btn-catatan-save:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }

  .catatan-editor-textarea {
    width: 100%;
    box-sizing: border-box;
    padding: 0.6rem 0.85rem;
    border-radius: 8px;
    border: 1px solid #cbd5e1;
    background: #f8fafc;
    color: #0f172a;
    font-size: 0.88rem;
    font-family: inherit;
    resize: vertical;
    min-height: 70px;
    outline: none;
  }

  .catatan-editor-textarea:focus {
    background: #ffffff;
    border-color: #4f46e5;
    box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.12);
  }
</style>
