<script>
  import { onMount } from 'svelte';
  import Icon from '$lib/components/ui/Icon.svelte';

  let deferredPrompt = $state(null);
  let showInstallButton = $state(false);

  onMount(() => {
    const isDismissed =
      typeof sessionStorage !== 'undefined' &&
      sessionStorage.getItem('pwa_install_dismissed') === '1';

    const handleBeforeInstall = (e) => {
      e.preventDefault();
      deferredPrompt = e;
      if (!isDismissed) {
        showInstallButton = true;
      }
    };

    const handleInstalled = () => {
      showInstallButton = false;
      deferredPrompt = null;
    };

    window.addEventListener('beforeinstallprompt', handleBeforeInstall);
    window.addEventListener('appinstalled', handleInstalled);

    return () => {
      window.removeEventListener('beforeinstallprompt', handleBeforeInstall);
      window.removeEventListener('appinstalled', handleInstalled);
    };
  });

  async function installApp() {
    if (!deferredPrompt) return;
    deferredPrompt.prompt();
    await deferredPrompt.userChoice;
    deferredPrompt = null;
    showInstallButton = false;
  }

  function dismissInstall() {
    showInstallButton = false;
    if (typeof sessionStorage !== 'undefined') {
      sessionStorage.setItem('pwa_install_dismissed', '1');
    }
  }
</script>

{#if showInstallButton}
  <div class="pwa-install-pill">
    <button type="button" class="pwa-install-btn" onclick={installApp} aria-label="Install Aplikasi">
      <Icon name="download" size={18} />
      <span>Install App</span>
    </button>
    <button
      type="button"
      class="pwa-dismiss-btn"
      onclick={dismissInstall}
      aria-label="Tutup tawaran install aplikasi"
      title="Sembunyikan"
    >
      <Icon name="x" size={15} />
    </button>
  </div>
{/if}

<style>
  .pwa-install-pill {
    position: fixed;
    bottom: 20px;
    right: 20px;
    z-index: 9900;
    background: linear-gradient(135deg, #0284c7, #2563eb);
    color: white;
    border-radius: 999px;
    display: inline-flex;
    align-items: center;
    box-shadow: 0 6px 20px rgba(37, 99, 235, 0.35);
    overflow: hidden;
  }

  .pwa-install-btn {
    color: white;
    padding: 0.65rem 0.9rem 0.65rem 1.1rem;
    font-weight: 700;
    font-size: 0.85rem;
    display: flex;
    align-items: center;
    gap: 0.45rem;
    transition: background 0.2s;
  }

  .pwa-install-btn:hover {
    background: rgba(255, 255, 255, 0.12);
  }

  .pwa-dismiss-btn {
    color: rgba(255, 255, 255, 0.85);
    padding: 0.65rem 0.85rem 0.65rem 0.5rem;
    border-left: 1px solid rgba(255, 255, 255, 0.22);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .pwa-dismiss-btn:hover {
    background: rgba(255, 255, 255, 0.15);
    color: #ffffff;
  }

  @media (max-width: 768px) {
    .pwa-install-pill {
      bottom: 88px;
      right: 16px;
    }
  }
</style>
