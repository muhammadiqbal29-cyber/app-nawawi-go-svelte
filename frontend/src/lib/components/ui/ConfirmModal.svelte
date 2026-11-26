<script>
  import { modalStore } from '$lib/modal.svelte.js';
  import { fade, scale } from 'svelte/transition';
  import Icon from '$lib/components/ui/Icon.svelte';

  let confirmButton = $state(null);

  $effect(() => {
    if (modalStore.isOpen && confirmButton) {
      confirmButton.focus();
    }
  });

  function handleKeydown(e) {
    if (!modalStore.isOpen) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      modalStore.handleCancel();
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if modalStore.isOpen}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="modal-overlay" transition:fade={{ duration: 180 }} onclick={modalStore.handleCancel}>
    <div
      class="modal-content"
      role="dialog"
      aria-modal="true"
      aria-labelledby="confirm-modal-title"
      tabindex="-1"
      transition:scale={{ duration: 180, start: 0.95 }}
      onclick={(e) => e.stopPropagation()}
    >
      <div class="modal-header">
        <div class="modal-title-row">
          {#if modalStore.variant === 'danger'}
            <span class="modal-badge danger">
              <Icon name="alertTriangle" size={18} />
            </span>
          {:else if modalStore.variant === 'warning'}
            <span class="modal-badge warning">
              <Icon name="alertCircle" size={18} />
            </span>
          {/if}
          <h3 id="confirm-modal-title">{modalStore.title}</h3>
        </div>
      </div>
      <div class="modal-body">
        <p>{modalStore.message}</p>
      </div>
      <div class="modal-footer">
        {#if !modalStore.hideCancel}
          <button type="button" class="btn-cancel" onclick={modalStore.handleCancel}>
            {modalStore.cancelText}
          </button>
        {/if}
        <button
          type="button"
          bind:this={confirmButton}
          class="btn-confirm variant-{modalStore.variant}"
          onclick={modalStore.handleConfirm}
        >
          {modalStore.confirmText}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.55);
    backdrop-filter: blur(5px);
    -webkit-backdrop-filter: blur(5px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 10000;
    padding: 20px;
  }

  .modal-content {
    background: #ffffff;
    border-radius: 16px;
    width: 100%;
    max-width: 420px;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.22);
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  .modal-header {
    padding: 20px 20px 10px;
  }

  .modal-title-row {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .modal-badge {
    width: 34px;
    height: 34px;
    border-radius: 10px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .modal-badge.danger {
    background: #fee2e2;
    color: #dc2626;
  }

  .modal-badge.warning {
    background: #fef3c7;
    color: #d97706;
  }

  .modal-header h3 {
    margin: 0;
    font-size: 18px;
    color: #1f2937;
    font-weight: 700;
  }

  .modal-body {
    padding: 0 20px 20px;
    color: #4b5563;
    font-size: 15px;
    line-height: 1.5;
  }

  .modal-body p {
    margin: 0;
    white-space: pre-line;
  }

  .modal-footer {
    display: flex;
    padding: 12px 20px 20px;
    gap: 12px;
    justify-content: flex-end;
  }

  .modal-footer button {
    padding: 10px 18px;
    border-radius: 10px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    border: none;
    min-height: 40px;
    transition: all 0.2s;
  }

  .btn-cancel {
    background: #f3f4f6;
    color: #374151;
  }

  .btn-cancel:hover {
    background: #e5e7eb;
  }

  .btn-confirm {
    background: #0ea5e9;
    color: white;
  }

  .btn-confirm:hover {
    background: #0284c7;
  }

  .btn-confirm.variant-danger {
    background: #dc2626;
    color: white;
  }

  .btn-confirm.variant-danger:hover {
    background: #b91c1c;
  }

  .btn-confirm.variant-warning {
    background: #d97706;
    color: white;
  }

  .btn-confirm.variant-warning:hover {
    background: #b45309;
  }
</style>
