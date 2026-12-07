<script>
  import { onMount } from 'svelte';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { syncManager } from '$lib/syncManager.svelte.js';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import { guruState } from '$lib/guruState.svelte.js';
  import {
    buildLocalBackupSnapshot,
    buildQueueRequestsFromOfflineCache,
    inspectLocalBackup,
    parseLocalBackupSnapshot,
    restoreLocalBackupSnapshot,
    triggerJsonDownload
  } from '$lib/localBackupRecovery.js';

  let { email = '', nama = '' } = $props();

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
  let summary = $state({
    queueCount: 0,
    offlineKeyCount: 0,
    scoreSheetCount: 0,
    filledEntriesCount: 0,
    hasSignatureCache: false,
    modules: []
  });
  let fileInput = $state(null);
  let busyAction = $state('');
  let statusNotice = $state('');

  function refreshStats() {
    if (typeof window === 'undefined') return;
    summary = inspectLocalBackup(window.localStorage);
  }

  onMount(() => {
    refreshStats();
    const unsub = syncManager.subscribeAck(() => refreshStats());
    const timer = setInterval(refreshStats, 5000);
    return () => {
      unsub();
      clearInterval(timer);
    };
  });

  function formatFilenameTimestamp() {
    const now = new Date();
    const pad = (n) => String(n).padStart(2, '0');
    return `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}-${pad(now.getHours())}${pad(now.getMinutes())}`;
  }

  function handleDownloadJson() {
    if (typeof window === 'undefined') return;
    busyAction = 'download';
    try {
      const snapshot = buildLocalBackupSnapshot(window.localStorage, {
        apiUrl,
        origin: window.location.origin,
        email,
        nama
      });
      const filename = `siakad-cadangan-hp-${formatFilenameTimestamp()}.json`;
      triggerJsonDownload(filename, snapshot);
      statusNotice = `File cadangan berhasil diunduh (${summary.queueCount} antrean, ${summary.filledEntriesCount} baris nilai tersimpan).`;
      toastStore.show('File cadangan nilai HP berhasil diunduh', 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal mengunduh cadangan lokal', 'error');
    } finally {
      busyAction = '';
      refreshStats();
    }
  }

  async function handleImportFile(event) {
    const file = event.target?.files?.[0];
    if (!file || typeof window === 'undefined') return;
    busyAction = 'import';
    try {
      const rawText = await file.text();
      const snapshot = parseLocalBackupSnapshot(rawText);
      const qLen = snapshot.sync_queue?.length || 0;
      const cacheLen = Object.keys(snapshot.offline_cache || {}).length;

      const confirmed = await modalStore.show({
        title: 'Pulihkan Cadangan Nilai HP?',
        message:
          `Arsip ini berisi ${qLen} antrean kirim dan ${cacheLen} brankas data offline` +
          (snapshot.exported_at ? ` (dibuat ${new Date(snapshot.exported_at).toLocaleString('id-ID')})` : '') +
          '.\n\nData antrean yang belum terkirim akan digabungkan ke antrean aktif.',
        confirmText: 'Ya, Pulihkan Data',
        cancelText: 'Batal'
      });
      if (!confirmed) return;

      const result = restoreLocalBackupSnapshot(window.localStorage, snapshot, { apiUrl });
      syncManager.reloadFromStorage();
      refreshStats();
      statusNotice = `Berhasil memulihkan ${result.restoredOfflineKeys} brankas offline & ${result.mergedQueueItems} antrean kirim.`;
      toastStore.show('Cadangan nilai berhasil dipulihkan ke perangkat ini', 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal membaca file cadangan', 'error');
    } finally {
      if (fileInput) fileInput.value = '';
      busyAction = '';
    }
  }

  async function handlePushCacheToServer() {
    if (typeof window === 'undefined') return;
    busyAction = 'push';
    try {
      const requests = buildQueueRequestsFromOfflineCache(window.localStorage, {
        apiUrl,
        fallbackSekolahId: guruState.activeSekolahId || 0
      });
      if (requests.length === 0) {
        toastStore.show('Tidak ada nilai terisi di cache offline yang dapat dikirim.', 'info');
        return;
      }

      const confirmed = await modalStore.show({
        title: 'Kirim Ulang Cache Nilai HP ke Server?',
        message:
          `Ditemukan ${requests.length} permintaan pembaruan nilai dari cache perangkat ini.\n\n` +
          'PERINGATAN: Gunakan tombol ini HANYA saat darurat jika server cadangan tertinggal dari input terakhir Anda, agar perubahan guru lain/admin tidak tertimpa.',
        confirmText: `Kirim ${requests.length} Data Sekarang`,
        cancelText: 'Batal',
        variant: 'danger'
      });
      if (!confirmed) return;

      const added = syncManager.enqueueBatch(requests);
      refreshStats();
      statusNotice = `${added} pembaruan nilai dari cache lokal dimasukkan ke antrean pengiriman.`;
      toastStore.show(`${added} pembaruan nilai dimasukkan ke antrean sync`, 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal menyiapkan pengiriman ulang cache', 'error');
    } finally {
      busyAction = '';
    }
  }
</script>

<section id="brankas-lokal" class="backup-card">
  <div class="backup-head">
    <div class="backup-icon">
      <Icon name="smartphone" size={18} />
    </div>
    <div>
      <h2>Brankas Data HP (Darurat Server Mati)</h2>
      <p>
        Simpan atau tarik seluruh antrean nilai & cache lokal dari browser/HP ini agar data aman meski VPS mendadak bermasalah.
      </p>
    </div>
  </div>

  <div class="stats-grid">
    <div class="stat-pill" class:warn={summary.queueCount > 0}>
      <span class="stat-num">{summary.queueCount}</span>
      <span class="stat-lbl">Antrean Belum Terkirim</span>
    </div>
    <div class="stat-pill">
      <span class="stat-num">{summary.scoreSheetCount}</span>
      <span class="stat-lbl">Lembar Nilai di Cache</span>
    </div>
    <div class="stat-pill">
      <span class="stat-num">{summary.filledEntriesCount}</span>
      <span class="stat-lbl">Baris Nilai Tersimpan</span>
    </div>
  </div>

  {#if summary.modules.length > 0}
    <div class="module-tags">
      {#each summary.modules as mod (mod.moduleName)}
        <span class="module-tag">
          {mod.moduleName}: {mod.sheets} lembar ({mod.filledRows} baris)
        </span>
      {/each}
    </div>
  {/if}

  {#if statusNotice}
    <div class="notice-box" role="status">{statusNotice}</div>
  {/if}

  <div class="backup-actions">
    <button
      type="button"
      class="btn-backup primary"
      onclick={handleDownloadJson}
      disabled={busyAction !== ''}
    >
      <Icon name="download" size={16} />
      <span>Unduh Cadangan Nilai HP (.json)</span>
    </button>

    <button
      type="button"
      class="btn-backup secondary"
      onclick={() => fileInput?.click()}
      disabled={busyAction !== ''}
    >
      <Icon name="upload" size={16} />
      <span>Pulihkan dari File (.json)</span>
    </button>

    <button
      type="button"
      class="btn-backup danger-outline"
      onclick={handlePushCacheToServer}
      disabled={busyAction !== '' || summary.filledEntriesCount === 0}
      title="Gunakan hanya saat darurat setelah server dipulihkan dari backup yang lebih lama"
    >
      <Icon name="uploadCloud" size={16} />
      <span>Dorong Ulang Cache HP ke Server</span>
    </button>
  </div>

  <input
    bind:this={fileInput}
    type="file"
    accept="application/json,.json"
    onchange={handleImportFile}
    hidden
  />
</section>

<style>
  .backup-card {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 1rem;
    padding: 1.5rem;
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05);
  }
  @media (max-width: 768px) {
    .backup-card {
      padding: 1rem;
      border-radius: 12px;
    }
  }
  .backup-head {
    display: flex;
    align-items: flex-start;
    gap: 0.85rem;
    margin-bottom: 1rem;
  }
  .backup-icon {
    width: 36px;
    height: 36px;
    border-radius: 10px;
    background: #fef3c7;
    color: #b45309;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }
  .backup-head h2 {
    margin: 0 0 0.25rem;
    font-size: 1.05rem;
    font-weight: 700;
    color: #0f172a;
    border: none;
    padding: 0;
  }
  .backup-head p {
    margin: 0;
    font-size: 0.82rem;
    line-height: 1.45;
    color: #64748b;
  }
  .stats-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 0.6rem;
    margin-bottom: 0.9rem;
  }
  .stat-pill {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 0.75rem;
    padding: 0.65rem 0.5rem;
    text-align: center;
  }
  .stat-pill.warn {
    background: #fffbeb;
    border-color: #fde68a;
  }
  .stat-num {
    display: block;
    font-size: 1.2rem;
    font-weight: 800;
    color: #0f172a;
  }
  .stat-pill.warn .stat-num {
    color: #b45309;
  }
  .stat-lbl {
    display: block;
    font-size: 0.7rem;
    font-weight: 600;
    color: #64748b;
    margin-top: 2px;
  }
  .module-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
    margin-bottom: 0.9rem;
  }
  .module-tag {
    font-size: 0.72rem;
    font-weight: 600;
    background: #f1f5f9;
    color: #334155;
    padding: 0.25rem 0.6rem;
    border-radius: 9999px;
  }
  .notice-box {
    background: #ecfdf5;
    border: 1px solid #a7f3d0;
    color: #065f46;
    font-size: 0.8rem;
    font-weight: 600;
    padding: 0.65rem 0.8rem;
    border-radius: 0.6rem;
    margin-bottom: 0.9rem;
  }
  .backup-actions {
    display: flex;
    flex-direction: column;
    gap: 0.55rem;
  }
  .btn-backup {
    width: 100%;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    padding: 0.7rem 0.9rem;
    border-radius: 0.6rem;
    font-size: 0.86rem;
    font-weight: 700;
    cursor: pointer;
    border: 1px solid transparent;
    transition: all 0.15s ease;
  }
  .btn-backup:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  .btn-backup.primary {
    background: #4f46e5;
    color: #ffffff;
  }
  .btn-backup.primary:hover:not(:disabled) {
    background: #4338ca;
  }
  .btn-backup.secondary {
    background: #f1f5f9;
    color: #1e293b;
    border-color: #cbd5e1;
  }
  .btn-backup.secondary:hover:not(:disabled) {
    background: #e2e8f0;
  }
  .btn-backup.danger-outline {
    background: #fff7ed;
    color: #c2410c;
    border-color: #fed7aa;
  }
  .btn-backup.danger-outline:hover:not(:disabled) {
    background: #ffedd5;
  }
</style>
