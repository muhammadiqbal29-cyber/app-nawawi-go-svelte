<script>
  import { goto } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState } from '$lib/guruState.svelte.js';
  import {
    hasInputNilaiAccess,
    resolveDefaultInputNilaiTarget
  } from '$lib/inputNilaiRouteUtils.js';

  let { currentPath = '/guru', fiturGuru = [] } = $props();

  let hasRapor = $derived(fiturGuru.includes('cetak_rapor'));
  let hasDiniyah = $derived(fiturGuru.includes('input_diniyah'));
  let hasInputNilai = $derived(hasInputNilaiAccess(fiturGuru));
  let inputNilaiHref = $derived.by(() => {
    const resolved = resolveDefaultInputNilaiTarget(
      guruState.aksesMap,
      guruState.sekolahList,
      guruState.activeSekolahId
    );
    return resolved && resolved.href !== '/guru' ? resolved.href : '/guru/input-nilai';
  });

  function navigate(path) {
    goto(path);
  }
</script>

<nav class="bottom-nav-container" aria-label="Navigasi Cepat Mobile">
  <div class="bottom-nav">
    <button
      type="button"
      class="nav-item"
      class:active={currentPath === '/guru'}
      onclick={() => navigate('/guru')}
      aria-current={currentPath === '/guru' ? 'page' : undefined}
    >
      <Icon name="grid" size={20} class="nav-icon" />
      <span>Beranda</span>
    </button>

    <button
      type="button"
      class="nav-item"
      class:active={currentPath.startsWith('/guru/presensi')}
      onclick={() => navigate('/guru/presensi')}
      aria-current={currentPath.startsWith('/guru/presensi') ? 'page' : undefined}
    >
      <Icon name="clock" size={20} class="nav-icon" />
      <span>Presensi</span>
    </button>

    {#if hasInputNilai}
      <button
        type="button"
        class="nav-item"
        class:active={currentPath.startsWith('/guru/input-nilai')}
        onclick={() => navigate(inputNilaiHref)}
        aria-current={currentPath.startsWith('/guru/input-nilai') ? 'page' : undefined}
      >
        <Icon name="edit" size={20} class="nav-icon" />
        <span>Input</span>
      </button>
    {/if}

    {#if hasDiniyah}
      <button
        type="button"
        class="nav-item"
        class:active={currentPath.startsWith('/guru/analitik')}
        onclick={() => navigate('/guru/analitik')}
        aria-current={currentPath.startsWith('/guru/analitik') ? 'page' : undefined}
      >
        <Icon name="barChart2" size={20} class="nav-icon" />
        <span>Analitik</span>
      </button>
    {/if}

    {#if hasRapor}
      <button
        type="button"
        class="nav-item"
        class:active={currentPath.startsWith('/guru/rapor')}
        onclick={() => navigate('/guru/rapor')}
        aria-current={currentPath.startsWith('/guru/rapor') ? 'page' : undefined}
      >
        <Icon name="fileText" size={20} class="nav-icon" />
        <span>Rapor</span>
      </button>
    {/if}

    <button
      type="button"
      class="nav-item"
      class:active={currentPath.startsWith('/guru/profil')}
      onclick={() => navigate('/guru/profil')}
      aria-current={currentPath.startsWith('/guru/profil') ? 'page' : undefined}
    >
      <Icon name="user" size={20} class="nav-icon" />
      <span>Profil</span>
    </button>
  </div>
</nav>

<style>
  .bottom-nav-container {
    display: none;
  }

  @media (max-width: 768px) {
    .bottom-nav-container {
      display: block;
      position: fixed;
      left: 0;
      right: 0;
      bottom: 0;
      padding: 0 12px 12px;
      z-index: 90;
      pointer-events: none;
    }

    .bottom-nav {
      pointer-events: auto;
      background: rgba(255, 255, 255, 0.96);
      backdrop-filter: blur(14px);
      -webkit-backdrop-filter: blur(14px);
      border: 1px solid var(--color-border, #e2e8f0);
      border-radius: 20px;
      display: flex;
      padding: 6px;
      box-shadow: 0 18px 40px -18px rgba(0, 0, 0, 0.18);
    }

    .nav-item {
      flex: 1;
      min-width: 0;
      min-height: 44px;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 3px;
      padding: 6px 2px;
      border-radius: 14px;
      color: var(--color-text-muted, #64748b);
      background: transparent;
      border: none;
      cursor: pointer;
      transition: all 0.2s ease;
    }

    .nav-item span {
      font-weight: 700;
      font-size: 10px;
      font-family: inherit;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
      max-width: 100%;
    }

    .nav-item.active {
      background: #16a34a;
      color: #fff;
    }

    .nav-item.active span {
      color: #fff;
    }
  }
</style>
