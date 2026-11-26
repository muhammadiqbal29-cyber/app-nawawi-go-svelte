<script>
  import { toastStore } from '$lib/toast.svelte.js';
  import { fade, slide } from 'svelte/transition';
  import Icon from '$lib/components/ui/Icon.svelte';
</script>

<div class="toast-container" aria-live="polite" aria-atomic="false">
  {#each toastStore.messages as toast (toast.id)}
    <div
      class="toast {toast.type}"
      role={toast.type === 'error' ? 'alert' : 'status'}
      in:slide={{ duration: 250 }}
      out:fade={{ duration: 200 }}
    >
      <div class="toast-icon">
        {#if toast.type === 'success'}
          <Icon name="checkCircle" size={18} />
        {:else if toast.type === 'error'}
          <Icon name="alertCircle" size={18} />
        {:else if toast.type === 'warning'}
          <Icon name="alertTriangle" size={18} />
        {:else}
          <Icon name="info" size={18} />
        {/if}
      </div>
      <div class="toast-content">
        {toast.text}
      </div>
      <button
        type="button"
        class="toast-close"
        onclick={() => toastStore.dismiss(toast.id)}
        aria-label="Tutup notifikasi"
      >
        <Icon name="x" size={15} />
      </button>
    </div>
  {/each}
</div>

<style>
  .toast-container {
    position: fixed;
    top: 20px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 10500;
    display: flex;
    flex-direction: column;
    gap: 10px;
    pointer-events: none;
    width: calc(100% - 2rem);
    max-width: 420px;
  }

  .toast {
    display: flex;
    align-items: flex-start;
    padding: 12px 14px;
    border-radius: 12px;
    box-shadow: 0 10px 25px rgba(0, 0, 0, 0.18);
    color: white;
    font-weight: 500;
    font-size: 14px;
    backdrop-filter: blur(10px);
    -webkit-backdrop-filter: blur(10px);
    pointer-events: auto;
    gap: 10px;
  }

  .toast-icon {
    display: flex;
    align-items: center;
    flex-shrink: 0;
    margin-top: 1px;
  }

  .toast-content {
    flex: 1;
    line-height: 1.45;
    white-space: pre-line;
    word-break: break-word;
  }

  .toast-close {
    background: rgba(255, 255, 255, 0.18);
    color: white;
    border: none;
    border-radius: 6px;
    width: 26px;
    height: 26px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    cursor: pointer;
    transition: background 0.15s;
  }

  .toast-close:hover {
    background: rgba(255, 255, 255, 0.3);
  }

  .toast.success {
    background: rgba(5, 150, 105, 0.96);
    border: 1px solid #047857;
  }

  .toast.error {
    background: rgba(220, 38, 38, 0.96);
    border: 1px solid #b91c1c;
  }

  .toast.warning {
    background: rgba(217, 119, 6, 0.96);
    border: 1px solid #b45309;
  }

  .toast.info {
    background: rgba(37, 99, 235, 0.96);
    border: 1px solid #1d4ed8;
  }
</style>
