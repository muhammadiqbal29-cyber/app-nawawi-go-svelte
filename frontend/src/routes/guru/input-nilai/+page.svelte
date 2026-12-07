<script>
  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState } from '$lib/guruState.svelte.js';
  import { resolveDefaultInputNilaiTarget } from '$lib/inputNilaiRouteUtils.js';

  const REDIRECT_STALL_MS = 4000;

  let targetRoute = $derived(
    resolveDefaultInputNilaiTarget(
      guruState.aksesMap,
      guruState.sekolahList,
      guruState.activeSekolahId
    )
  );
  let needsJenjangSelection = $derived(
    !guruState.activeSekolahId && guruState.sekolahList.length > 0
  );

  let redirectStalled = $state(false);
  let redirectError = $state(false);
  let attemptNonce = $state(0);

  async function performRedirect(href) {
    redirectStalled = false;
    redirectError = false;
    try {
      await goto(href, { replaceState: true });
    } catch {
      redirectError = true;
    }
  }

  $effect(() => {
    const target = targetRoute;
    void attemptNonce;
    if (!target?.href) return;

    let cancelled = false;
    const timer = setTimeout(() => {
      if (!cancelled) {
        redirectStalled = true;
      }
    }, REDIRECT_STALL_MS);

    untrack(() => {
      performRedirect(target.href).finally(() => {
        clearTimeout(timer);
        if (!cancelled && typeof window !== 'undefined' && window.location.pathname === '/guru/input-nilai') {
          redirectStalled = true;
        }
      });
    });

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  });

  function retryRedirect() {
    if (!targetRoute?.href) return;
    attemptNonce += 1;
  }
</script>

{#if needsJenjangSelection}
  <div class="redirect-card" data-testid="input-nilai-select-jenjang">
    <Icon name="grid" size={40} />
    <h3>Pilih Jenjang Sekolah</h3>
    <p>Silakan pilih jenjang sekolah terlebih dahulu untuk membuka menu Input Nilai.</p>
    <button type="button" class="btn-primary" onclick={() => (guruState.showJenjangModal = true)}>
      Pilih Jenjang Sekarang
    </button>
  </div>
{:else if (redirectError || redirectStalled) && targetRoute}
  <div class="redirect-card" role="status" data-testid="input-nilai-redirect-fallback">
    <Icon name="alertTriangle" size={36} />
    <h3>Pengalihan Halaman Tertunda</h3>
    <p>
      Halaman gagal berpindah otomatis ke <strong>{targetRoute.label}</strong>. Hal ini dapat
      terjadi saat koneksi/server lambat, cache browser belum diperbarui, atau browser menunggu
      restart pembaruan.
    </p>
    <div class="redirect-actions">
      <button type="button" class="btn-secondary" onclick={retryRedirect}>
        Coba Lagi
      </button>
      <a href={targetRoute.href} data-sveltekit-reload class="btn-primary">
        Buka {targetRoute.label}
      </a>
    </div>
  </div>
{:else}
  <div class="redirect-loading" data-testid="input-nilai-redirect-loading">
    Mengalihkan halaman...
  </div>
{/if}

<style>
  .redirect-loading {
    padding: 2rem;
    text-align: center;
    color: #64748b;
  }

  .redirect-card {
    max-width: 480px;
    margin: 2rem auto;
    padding: 2rem 1.5rem;
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 1rem;
    box-shadow: 0 4px 12px rgba(15, 23, 42, 0.05);
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 0.75rem;
    color: #475569;
  }

  .redirect-card h3 {
    margin: 0;
    color: #0f172a;
    font-size: 1.1rem;
  }

  .redirect-card p {
    margin: 0;
    font-size: 0.92rem;
    line-height: 1.5;
  }

  .redirect-actions {
    margin-top: 0.5rem;
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 0.75rem;
  }

  .btn-primary,
  .btn-secondary {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0.6rem 1.1rem;
    border-radius: 0.6rem;
    font-weight: 600;
    font-size: 0.9rem;
    text-decoration: none;
    cursor: pointer;
    border: 1px solid transparent;
  }

  .btn-primary {
    background: #059669;
    color: #ffffff;
  }

  .btn-primary:hover {
    background: #047857;
  }

  .btn-secondary {
    background: #f8fafc;
    color: #0f172a;
    border-color: #cbd5e1;
  }

  .btn-secondary:hover {
    background: #f1f5f9;
  }
</style>
