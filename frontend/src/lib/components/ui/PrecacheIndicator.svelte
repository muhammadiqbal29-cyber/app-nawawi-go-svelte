<script>
  import { precacheState } from '$lib/offlinePrecacher.svelte.js';
  import Icon from '$lib/components/ui/Icon.svelte';

  let isError = $derived(
    (precacheState.label || '').toLowerCase().includes('gagal') ||
      (precacheState.label || '').toLowerCase().includes('error')
  );
  let percent = $derived(
    precacheState.total
      ? Math.min(100, Math.round((precacheState.progress / precacheState.total) * 100))
      : 0
  );
</script>

{#if precacheState.isPrecaching}
  <div class="precache-indicator" class:is-error={isError} role="status" aria-live="polite" title={precacheState.label}>
    <div class:icon-spin={!isError}>
      <Icon name={isError ? 'alertTriangle' : 'refreshCw'} size={14} />
    </div>
    <span class="label">{precacheState.label}</span>
    {#if !isError}
      <div class="progress-bar-container" aria-hidden="true">
        <div class="progress-bar-fill" style="width: {percent}%"></div>
      </div>
    {/if}
  </div>
{/if}

<style>
  .precache-indicator {
    display: flex;
    align-items: center;
    gap: 0.45rem;
    background: #f0fdf4;
    border: 1px solid #bbf7d0;
    padding: 0.35rem 0.7rem;
    border-radius: 20px;
    font-size: 0.78rem;
    color: #166534;
    font-weight: 600;
  }

  .precache-indicator.is-error {
    background: #fef2f2;
    border-color: #fecaca;
    color: #b91c1c;
  }

  .icon-spin {
    display: flex;
    animation: spin 1.5s linear infinite;
  }

  @keyframes spin {
    100% {
      transform: rotate(360deg);
    }
  }

  .label {
    white-space: nowrap;
    max-width: 150px;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .progress-bar-container {
    width: 56px;
    height: 6px;
    background: #dcfce7;
    border-radius: 3px;
    overflow: hidden;
  }

  .progress-bar-fill {
    height: 100%;
    background: #22c55e;
    transition: width 0.3s ease;
  }

  @media (max-width: 768px) {
    .precache-indicator {
      padding: 0.3rem 0.5rem;
    }
    .label {
      display: none;
    }
    .progress-bar-container {
      width: 34px;
    }
  }
</style>
