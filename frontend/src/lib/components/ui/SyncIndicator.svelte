<script>
  import { syncManager } from '$lib/syncManager.svelte.js';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { toastStore } from '$lib/toast.svelte.js';
  import { buildLocalBackupSnapshot, triggerJsonDownload } from '$lib/localBackupRecovery.js';

  let showHelpPopover = $state(false);
  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  function quickDownloadBackup() {
    if (typeof window === 'undefined') return;
    try {
      const snap = buildLocalBackupSnapshot(window.localStorage, {
        apiUrl,
        origin: window.location.origin
      });
      const now = new Date();
      const pad = (n) => String(n).padStart(2, '0');
      const stamp = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}-${pad(now.getHours())}${pad(now.getMinutes())}`;
      triggerJsonDownload(`siakad-cadangan-hp-${stamp}.json`, snap);
      toastStore.show('Cadangan data HP berhasil diunduh', 'success');
    } catch {
      toastStore.show('Gagal mengunduh cadangan lokal', 'error');
    }
  }
</script>

{#if syncManager.queue.length > 0 || syncManager.isOffline || syncManager.isUnauthorized || syncManager.consecutiveErrors > 0}
  <div class="sync-wrapper">
    {#if syncManager.isUnauthorized}
      <button
        type="button"
        class="sync-indicator unauthorized"
        onclick={() => (showHelpPopover = !showHelpPopover)}
        aria-expanded={showHelpPopover}
        aria-label="Sesi berakhir, ketuk untuk info pemulihan"
      >
        <Icon name="alertTriangle" size={14} color="#dc2626" />
        <span>Sesi Berakhir ({syncManager.queue.length})</span>
      </button>

      {#if showHelpPopover}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="popover-backdrop" onclick={() => (showHelpPopover = false)}></div>
        <div class="sync-popover" role="dialog" aria-label="Info Pemulihan Sesi">
          <p class="popover-title">Sesi Login Kedaluwarsa</p>
          <p class="popover-desc">
            {syncManager.queue.length} perubahan nilai Anda tetap aman di penyimpanan lokal perangkat.
            Silakan login kembali di tab baru, lalu tekan tombol Coba Sinkronkan di bawah.
          </p>
          <div class="popover-actions">
            <a href="/login" target="_blank" rel="noopener noreferrer" class="btn-popover secondary">
              Login Tab Baru
            </a>
            <button
              type="button"
              class="btn-popover primary"
              onclick={() => {
                syncManager.retrySync();
                showHelpPopover = false;
              }}
            >
              Coba Sinkronkan
            </button>
          </div>
          <button
            type="button"
            class="btn-popover backup-link"
            onclick={quickDownloadBackup}
          >
            <Icon name="download" size={13} />
            <span>Unduh Cadangan Nilai HP (.json)</span>
          </button>
        </div>
      {/if}
    {:else if syncManager.isOffline}
      <div class="sync-indicator offline" role="status" aria-live="polite">
        <Icon name="cloudOff" size={14} color="#b91c1c" />
        <span>Offline{syncManager.queue.length > 0 ? `: ${syncManager.queue.length} antrean` : ''}</span>
      </div>
    {:else if syncManager.isSyncing}
      <div class="sync-indicator syncing" role="status" aria-live="polite">
        <div class="spinner" aria-hidden="true"></div>
        <span>Mengirim {syncManager.queue.length}...</span>
      </div>
    {:else if syncManager.consecutiveErrors > 0}
      <button
        type="button"
        class="sync-indicator retrying"
        onclick={() => syncManager.retrySync()}
        title={syncManager.lastError || 'Koneksi lambat, klik untuk mencoba kirim ulang sekarang'}
      >
        <Icon name="alertTriangle" size={14} color="#c2410c" />
        <span>Tunggu Jaringan ({syncManager.queue.length}) · Coba Lagi</span>
      </button>
    {:else}
      <button
        type="button"
        class="sync-indicator"
        onclick={() => syncManager.retrySync()}
        title="Klik untuk mencoba sinkronisasi sekarang"
      >
        <Icon name="cloud" size={14} color="#b45309" />
        <span>{syncManager.queue.length} antrean</span>
      </button>
    {/if}

    {#if syncManager.queue.length > 0 || syncManager.isOffline || syncManager.consecutiveErrors > 0}
      <button
        type="button"
        class="sync-rescue-btn"
        onclick={quickDownloadBackup}
        title="Unduh cadangan lokal (.json) dari HP ini sebagai pengaman darurat"
        aria-label="Unduh cadangan lokal (.json)"
      >
        <Icon name="download" size={13} />
      </button>
    {/if}
  </div>
{/if}

<style>
  .sync-wrapper {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
  }

  .sync-rescue-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 26px;
    height: 26px;
    border-radius: 9999px;
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #334155;
    cursor: pointer;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.06);
  }
  .sync-rescue-btn:hover {
    background: #f1f5f9;
  }

  .btn-popover.backup-link {
    width: 100%;
    margin-top: 8px;
    gap: 6px;
    background: #eff6ff;
    color: #1d4ed8;
    border: 1px solid #bfdbfe;
  }

  .sync-indicator {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.3rem 0.75rem;
    background: #fef3c7;
    border: 1px solid #fde68a;
    color: #92400e;
    border-radius: 9999px;
    font-size: 0.75rem;
    font-weight: 600;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
    transition: all 0.2s ease;
    white-space: nowrap;
  }

  button.sync-indicator {
    cursor: pointer;
  }

  button.sync-indicator:hover {
    filter: brightness(0.97);
  }

  .sync-indicator.unauthorized {
    background: #fee2e2;
    border-color: #ef4444;
    color: #991b1b;
    animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
  }

  @keyframes pulse {
    0%,
    100% {
      opacity: 1;
    }
    50% {
      opacity: 0.75;
    }
  }

  .sync-indicator.offline {
    background: #fee2e2;
    border-color: #fecaca;
    color: #b91c1c;
  }

  .sync-indicator.syncing {
    background: #e0f2fe;
    border-color: #bae6fd;
    color: #0369a1;
  }

  .sync-indicator.retrying {
    background: #ffedd5;
    border-color: #fdba74;
    color: #9a3412;
  }

  .popover-backdrop {
    position: fixed;
    inset: 0;
    z-index: 190;
  }

  .sync-popover {
    position: absolute;
    top: calc(100% + 8px);
    right: 0;
    width: 280px;
    max-width: 85vw;
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 14px;
    box-shadow: 0 10px 25px rgba(15, 23, 42, 0.16);
    z-index: 200;
    text-align: left;
  }

  .popover-title {
    font-size: 0.85rem;
    font-weight: 700;
    color: #991b1b;
    margin: 0 0 6px;
  }

  .popover-desc {
    font-size: 0.78rem;
    line-height: 1.45;
    color: #475569;
    margin: 0 0 12px;
  }

  .popover-actions {
    display: flex;
    gap: 8px;
  }

  .btn-popover {
    flex: 1;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 7px 10px;
    border-radius: 8px;
    font-size: 0.75rem;
    font-weight: 600;
    text-align: center;
    cursor: pointer;
    border: none;
  }

  .btn-popover.primary {
    background: #16a34a;
    color: #ffffff;
  }

  .btn-popover.secondary {
    background: #f1f5f9;
    color: #1e293b;
  }

  .spinner {
    width: 12px;
    height: 12px;
    border: 2px solid #bae6fd;
    border-top-color: #0284c7;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
