<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import SyncIndicator from '$lib/components/ui/SyncIndicator.svelte';
  import PrecacheIndicator from '$lib/components/ui/PrecacheIndicator.svelte';

  let {
    title = 'Dashboard',
    activeTahun = '',
    userName = 'User',
    userRole = 'Pengguna',
    showJenjangSelector = undefined,
    activeJenjang = '',
    onGantiJenjang = null,
    onGantiTahun = null,
    onLogout,
    onToggleSidebar,
    onHelpClick = null
  } = $props();

  let showDropdown = $state(false);
  let canSelectJenjang = $derived(
    showJenjangSelector !== undefined ? showJenjangSelector : userRole === 'guru'
  );

  function handleKeydown(e) {
    if (showDropdown && e.key === 'Escape') {
      showDropdown = false;
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<header class="header">
  <div class="app-header-top">
    <div class="header-left">
      <button
        type="button"
        class="toggle-btn"
        onclick={onToggleSidebar}
        aria-label="Buka atau tutup menu navigasi"
      >
        <Icon name="bars" size={22} />
      </button>
      <h1 class="page-title">{title}</h1>
    </div>

    <div class="header-right">
      {#if onHelpClick}
        <button
          type="button"
          class="help-btn"
          onclick={onHelpClick}
          aria-label="Bantuan Kontekstual"
          title="Panduan Penggunaan"
        >
          <Icon name="helpCircle" size={20} />
        </button>
      {/if}
      <PrecacheIndicator />
      <SyncIndicator />
      {#if canSelectJenjang && onGantiJenjang}
        <button
          type="button"
          class="active-jenjang-badge desktop-badge"
          class:pulse={!activeJenjang}
          onclick={onGantiJenjang}
          aria-label="Ganti Jenjang"
        >
          <Icon name="grid" size={14} />
          <span>{activeJenjang ? `Jenjang: ${activeJenjang}` : 'Pilih Jenjang'}</span>
          <Icon name="chevronDown" size={14} />
        </button>
      {/if}
      {#if activeTahun}
        {#if onGantiTahun}
          <button
            type="button"
            class="active-jenjang-badge tahun-badge desktop-badge"
            onclick={onGantiTahun}
            aria-label="Ganti Tahun Ajaran"
          >
            <Icon name="calendar" size={14} />
            <span>{activeTahun}</span>
            <Icon name="chevronDown" size={14} />
          </button>
        {:else}
          <span class="active-jenjang-badge tahun-badge static desktop-badge" title="Tahun Ajaran Aktif">
            <Icon name="calendar" size={14} />
            <span>{activeTahun}</span>
          </span>
        {/if}
      {/if}

      <button
        type="button"
        class="user-profile"
        onclick={() => (showDropdown = !showDropdown)}
        aria-expanded={showDropdown}
        aria-haspopup="menu"
        aria-label="Menu akun pengguna"
      >
        <div class="avatar">{(userName || 'U').charAt(0).toUpperCase()}</div>
        <div class="user-info">
          <span class="user-name">{userName}</span>
          <span class="user-role">{userRole}</span>
        </div>
        <Icon name="chevronDown" size={14} class="dropdown-arrow desktop-only" />
      </button>

      {#if showDropdown}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="dropdown-backdrop" onclick={() => (showDropdown = false)}></div>
        <div class="dropdown-menu" role="menu">
          <div class="dropdown-user-header mobile-only-block">
            <strong>{userName}</strong>
            <span>{userRole}</span>
          </div>
          <button
            type="button"
            class="dropdown-item logout"
            onclick={() => {
              showDropdown = false;
              onLogout?.();
            }}
            role="menuitem"
          >
            <Icon name="logOut" size={16} />
            <span>Keluar</span>
          </button>
        </div>
      {/if}
    </div>
  </div>

  {#if (canSelectJenjang && onGantiJenjang) || activeTahun}
    <div class="chip-row mobile-only">
      {#if canSelectJenjang && onGantiJenjang}
        <button type="button" class="filter-chip a" onclick={onGantiJenjang}>
          <Icon name="grid" size={12} />
          {activeJenjang ? activeJenjang : 'Pilih Jenjang'}
        </button>
      {/if}
      {#if activeTahun}
        {#if onGantiTahun}
          <button type="button" class="filter-chip b" onclick={onGantiTahun}>
            <Icon name="calendar" size={12} />
            {activeTahun}
          </button>
        {:else}
          <span class="filter-chip b static">
            <Icon name="calendar" size={12} />
            {activeTahun}
          </span>
        {/if}
      {/if}
    </div>
  {/if}
</header>

<style>
  .header {
    background-color: var(--color-surface, #ffffff);
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    display: flex;
    flex-direction: column;
    padding: 0 2rem;
    position: sticky;
    top: 0;
    z-index: 50;
  }

  .app-header-top {
    height: var(--header-height, 70px);
    display: flex;
    justify-content: space-between;
    align-items: center;
    width: 100%;
    gap: 0.75rem;
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 1rem;
    min-width: 0;
  }

  .toggle-btn {
    color: var(--color-text-muted, #64748b);
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: 10px;
    flex-shrink: 0;
    transition: background 0.15s, color 0.15s;
  }

  .toggle-btn:hover {
    background: var(--color-surface-hover, #f1f5f9);
    color: var(--color-primary, #22c55e);
  }

  .page-title {
    font-size: 1.2rem;
    font-weight: 800;
    color: var(--color-text-main, #1e293b);
    margin: 0;
    letter-spacing: -0.01em;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .desktop-badge {
    display: flex;
  }

  .help-btn {
    background: transparent;
    border: none;
    color: #64748b;
    width: 38px;
    height: 38px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.2s;
  }

  .help-btn:hover {
    background: #f1f5f9;
    color: #2563eb;
  }

  .active-jenjang-badge {
    align-items: center;
    gap: 0.5rem;
    background-color: #eef2ff;
    color: #4338ca;
    padding: 0.35rem 0.85rem;
    border-radius: 9999px;
    font-size: 0.78rem;
    font-weight: 600;
    border: 1px solid transparent;
    cursor: pointer;
    transition: all 0.2s;
    white-space: nowrap;
  }

  .active-jenjang-badge:hover {
    background-color: #e0e7ff;
    border-color: #c7d2fe;
  }

  .active-jenjang-badge.pulse {
    animation: badge-pulse 2s infinite;
    border-color: #818cf8;
  }

  @keyframes badge-pulse {
    0%,
    100% {
      box-shadow: 0 0 0 0 rgba(79, 70, 229, 0.35);
    }
    50% {
      box-shadow: 0 0 0 6px rgba(79, 70, 229, 0);
    }
  }

  .tahun-badge {
    background-color: #dcfce7;
    color: #15803d;
  }

  .tahun-badge:hover {
    background-color: #bbf7d0;
    border-color: #86efac;
  }

  .tahun-badge.static {
    cursor: default;
  }

  .tahun-badge.static:hover {
    background-color: #dcfce7;
    border-color: transparent;
  }

  .header-right {
    position: relative;
    display: flex;
    align-items: center;
    gap: 0.75rem;
    flex-shrink: 0;
  }

  .user-profile {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    cursor: pointer;
    padding: 0.25rem 0.5rem;
    border-radius: 10px;
    transition: background 0.2s;
    text-align: left;
  }

  .user-profile:hover {
    background: var(--color-surface-hover, #f1f5f9);
  }

  .avatar {
    width: 38px;
    height: 38px;
    border-radius: 12px;
    background: linear-gradient(155deg, var(--color-primary, #22c55e), #15803d);
    color: #fff;
    display: flex;
    justify-content: center;
    align-items: center;
    font-weight: 800;
    font-size: 1.05rem;
    flex-shrink: 0;
  }

  .user-info {
    display: flex;
    flex-direction: column;
  }

  .user-name {
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--color-text-main, #1e293b);
  }

  .user-role {
    font-size: 0.75rem;
    color: var(--color-text-muted, #64748b);
    text-transform: capitalize;
  }

  :global(.dropdown-arrow) {
    color: var(--color-text-muted, #64748b);
    transition: transform 0.2s;
  }

  .dropdown-backdrop {
    position: fixed;
    inset: 0;
    z-index: 98;
  }

  .dropdown-menu {
    position: absolute;
    top: calc(100% + 8px);
    right: 0;
    background: var(--color-surface, #ffffff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 10px;
    box-shadow: var(--shadow-md, 0 4px 12px rgba(0, 0, 0, 0.1));
    min-width: 180px;
    z-index: 99;
    overflow: hidden;
  }

  .dropdown-user-header {
    display: none;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid #f1f5f9;
    flex-direction: column;
    font-size: 0.82rem;
    color: #1e293b;
  }

  .dropdown-user-header span {
    font-size: 0.75rem;
    color: #64748b;
    text-transform: capitalize;
  }

  .dropdown-item {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    width: 100%;
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--color-text, #1e293b);
    cursor: pointer;
    transition: background 0.15s;
    border: none;
    background: none;
    font-family: inherit;
  }

  .dropdown-item:hover {
    background: var(--color-surface-hover, #f1f5f9);
  }

  .dropdown-item.logout {
    color: var(--color-error, #dc2626);
  }

  .dropdown-item.logout:hover {
    background: #fef2f2;
  }

  .mobile-only {
    display: none;
  }

  @media (max-width: 768px) {
    .desktop-badge {
      display: none !important;
    }
    .mobile-only {
      display: flex;
    }
    .mobile-only-block {
      display: flex;
    }
    .user-info {
      display: none;
    }
    .header {
      padding: 0.45rem 0.9rem;
      border-bottom: 1px solid rgba(226, 232, 240, 0.8);
      background: rgba(255, 255, 255, 0.95);
      backdrop-filter: blur(8px);
    }
    .app-header-top {
      height: auto;
      min-height: 52px;
      padding: 0.25rem 0;
    }
    .page-title {
      font-size: 1.08rem;
    }
    .header-left {
      gap: 0.5rem;
    }
    .header-right {
      gap: 0.35rem;
    }

    .chip-row {
      display: flex;
      gap: 8px;
      overflow-x: auto;
      scrollbar-width: none;
      padding-bottom: 4px;
      margin-top: 0.2rem;
    }
    .chip-row::-webkit-scrollbar {
      display: none;
    }
    .filter-chip {
      flex-shrink: 0;
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 6px 12px;
      border-radius: 999px;
      font-family: inherit;
      font-weight: 600;
      font-size: 0.78rem;
      white-space: nowrap;
      border: none;
      cursor: pointer;
    }
    .filter-chip.static {
      cursor: default;
    }
    .filter-chip.a {
      background: #eef2ff;
      color: #4338ca;
    }
    .filter-chip.b {
      background: var(--color-surface, #fff);
      color: var(--color-text-main, #1e293b);
      border: 1px solid var(--color-border, #e2e8f0);
    }
  }
</style>
