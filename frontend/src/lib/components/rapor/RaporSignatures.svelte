<script>
  import { onMount, tick } from 'svelte';

  /**
   * Komponen tanda tangan rapor 2 kolom dengan jalur baris tersinkronisasi.
   * Menjaga kolom simetris 50/50 serta memastikan kota, tanggal, jabatan, dan nama tetap 1 baris
   * (tanpa wrap) meski input sangat panjang dengan penyesuaian ukuran font otomatis bila melebihi lebar kolom.
   */
  let {
    variant = 'full', // 'full' | 'footer'
    leftTopLabel = '',
    leftPreTitle = '',
    leftTitle = '',
    leftName = '',
    leftTtd = '',
    leftTtdAlt = 'Ttd Kiri',
    leftTtdSize = 100,
    rightKota = '',
    rightTanggal = '',
    rightPreTitle = '',
    rightTitle = '',
    rightName = '',
    rightTtd = '',
    rightTtdAlt = 'Ttd Kanan',
    rightTtdSize = 100,
    dateElementId = undefined,
    fontSize = undefined,
    paddingX = undefined,
    marginTop = undefined,
    cellPaddingX = undefined,
    sigSpaceHeight = undefined
  } = $props();

  const formattedDate = $derived.by(() => {
    const kota = (rightKota || '').trim();
    const tanggal = (rightTanggal || '').trim();
    if (kota && tanggal) return `${kota}, ${tanggal}`;
    return kota || tanggal || '\u00A0';
  });

  const resolvedFontSize = $derived(fontSize ?? (variant === 'footer' ? '13.5px' : '14px'));
  const resolvedPaddingX = $derived(paddingX ?? '12px');
  const resolvedMarginTop = $derived(marginTop ?? (variant === 'footer' ? '0px' : '32px'));
  const resolvedCellPaddingX = $derived(cellPaddingX ?? '10px');
  const resolvedSpaceHeight = $derived(
    sigSpaceHeight ?? (variant === 'footer' ? '72px' : '80px')
  );

  let rootEl = $state(null);

  /** Memastikan setiap teks bertanda data-fit-line muat dalam 1 baris tanpa meluap dari sel 50%-nya. */
  function fitAllLines() {
    if (!rootEl) return;
    const nodes = rootEl.querySelectorAll('[data-fit-line]');
    for (const node of nodes) {
      node.style.fontSize = '';
      const cell = node.closest('.sig-cell');
      if (!cell) continue;

      const cellStyle = getComputedStyle(cell);
      const padL = parseFloat(cellStyle.paddingLeft) || 0;
      const padR = parseFloat(cellStyle.paddingRight) || 0;
      const maxWidth = cell.clientWidth - padL - padR;
      if (maxWidth <= 0) continue;

      const currentWidth = Math.max(node.scrollWidth, node.getBoundingClientRect().width);
      if (currentWidth > maxWidth) {
        const basePx = parseFloat(getComputedStyle(node).fontSize) || 14;
        let nextPx = Math.max(7.5, Math.floor(basePx * (maxWidth / currentWidth) * 10) / 10);
        node.style.fontSize = `${nextPx}px`;

        const afterWidth = Math.max(node.scrollWidth, node.getBoundingClientRect().width);
        if (afterWidth > maxWidth && nextPx > 7.5) {
          nextPx = Math.max(7.5, Math.floor(nextPx * (maxWidth / afterWidth) * 10) / 10);
          node.style.fontSize = `${nextPx}px`;
        }
      }
    }
  }

  $effect(() => {
    void [
      leftTopLabel,
      leftPreTitle,
      leftTitle,
      leftName,
      rightPreTitle,
      rightTitle,
      rightName,
      formattedDate,
      resolvedFontSize,
      resolvedPaddingX,
      resolvedCellPaddingX
    ];
    if (!rootEl) return;
    tick().then(fitAllLines);
  });

  onMount(() => {
    fitAllLines();
    if (document.fonts?.ready) {
      document.fonts.ready.then(fitAllLines);
    }

    const ro = typeof ResizeObserver !== 'undefined' && rootEl ? new ResizeObserver(fitAllLines) : null;
    if (ro && rootEl) ro.observe(rootEl);

    window.addEventListener('beforeprint', fitAllLines);
    return () => {
      ro?.disconnect();
      window.removeEventListener('beforeprint', fitAllLines);
    };
  });
</script>

<div
  bind:this={rootEl}
  class="rapor-sig rapor-sig--{variant}"
  style="margin-top: {resolvedMarginTop}; padding: 0 {resolvedPaddingX}; font-size: {resolvedFontSize};"
>
  <!-- Row 1: Top label / City & Date -->
  <div class="sig-row sig-row-date">
    <div class="sig-cell" style="padding: 0 {resolvedCellPaddingX};">
      {#if leftTopLabel}
        <p class="sig-text" data-fit-line>{leftTopLabel}</p>
      {:else}
        <p class="sig-text sig-placeholder" aria-hidden="true">&nbsp;</p>
      {/if}
    </div>
    <div class="sig-cell" style="padding: 0 {resolvedCellPaddingX};">
      <p class="sig-text" id={dateElementId} data-fit-line>{formattedDate}</p>
    </div>
  </div>

  <!-- Row 2: Role Titles -->
  <div class="sig-row sig-row-title">
    <div class="sig-cell sig-cell--bottom" style="padding: 0 {resolvedCellPaddingX};">
      {#if leftPreTitle}
        <p class="sig-text sig-pretitle" data-fit-line>{leftPreTitle}</p>
      {/if}
      <p
        class="sig-text sig-title"
        class:sig-title--semibold={variant === 'footer'}
        data-fit-line
      >
        {leftTitle}
      </p>
    </div>
    <div class="sig-cell sig-cell--bottom" style="padding: 0 {resolvedCellPaddingX};">
      {#if rightPreTitle}
        <p class="sig-text sig-pretitle" data-fit-line>{rightPreTitle}</p>
      {/if}
      <p
        class="sig-text sig-title"
        class:sig-title--semibold={variant === 'footer'}
        data-fit-line
      >
        {rightTitle}
      </p>
    </div>
  </div>

  <!-- Row 3: Signature Image Area -->
  <div class="sig-row sig-row-space" class:sig-row-space--footer={variant === 'footer'}>
    <div
      class="sig-cell sig-space-cell"
      style="padding: 0 {resolvedCellPaddingX}; height: {resolvedSpaceHeight};"
    >
      {#if leftTtd}
        <img
          src={leftTtd}
          alt={leftTtdAlt}
          class="sig-img"
          style="transform: scale({(Number(leftTtdSize) || 100) / 100}); transform-origin: center center;"
        />
      {/if}
    </div>
    <div
      class="sig-cell sig-space-cell"
      style="padding: 0 {resolvedCellPaddingX}; height: {resolvedSpaceHeight};"
    >
      {#if rightTtd}
        <img
          src={rightTtd}
          alt={rightTtdAlt}
          class="sig-img"
          style="transform: scale({(Number(rightTtdSize) || 100) / 100}); transform-origin: center center;"
        />
      {/if}
    </div>
  </div>

  <!-- Row 4: Signatory Names / Signature Lines -->
  <div class="sig-row sig-row-name" class:sig-row-name--stretch={variant === 'footer'}>
    <div
      class="sig-cell"
      class:sig-cell--bottom={variant === 'footer'}
      style="padding: 0 {resolvedCellPaddingX};"
    >
      {#if variant === 'footer'}
        <div class="signature-line signature-line--left" data-fit-line>{leftName}</div>
      {:else}
        <p class="sig-text sig-name" data-fit-line>{leftName}</p>
      {/if}
    </div>
    <div
      class="sig-cell"
      class:sig-cell--bottom={variant === 'footer'}
      style="padding: 0 {resolvedCellPaddingX};"
    >
      {#if variant === 'footer'}
        <div class="signature-line signature-line--right" data-fit-line>{rightName}</div>
      {:else}
        <p class="sig-text sig-name" data-fit-line>{rightName}</p>
      {/if}
    </div>
  </div>
</div>

<style>
  .rapor-sig {
    width: 100%;
    box-sizing: border-box;
    text-align: center;
    color: #000;
    line-height: 1.4;
    page-break-inside: avoid;
    break-inside: avoid;
  }

  .sig-row {
    display: flex;
    width: 100%;
    box-sizing: border-box;
  }

  .sig-row-date,
  .sig-row-title {
    align-items: flex-end;
  }

  .sig-row-space {
    align-items: center;
  }

  .sig-row-space--footer {
    margin: 0.25rem 0;
  }

  .sig-row-name {
    align-items: flex-start;
  }

  .sig-row-name--stretch {
    align-items: stretch;
  }

  /* Fixed 50/50 column tracks prevent asymmetric long input text from shifting centers */
  .sig-cell {
    flex: 0 0 50%;
    width: 50%;
    max-width: 50%;
    min-width: 0;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
  }

  .sig-cell--bottom {
    justify-content: flex-end;
  }

  /* Keep dates, roles, and names on a single line centered symmetrically around each 50% midpoint */
  .sig-text,
  .sig-name {
    width: auto;
    max-width: none;
    margin: 0;
    white-space: nowrap;
    text-align: center;
  }

  .sig-placeholder {
    visibility: hidden;
    user-select: none;
  }

  .sig-pretitle {
    font-weight: 400;
  }

  .sig-title--semibold {
    font-weight: 600;
    color: #000;
  }

  .sig-space-cell {
    display: flex;
    flex-direction: row;
    justify-content: center;
    align-items: center;
    position: relative;
    overflow: visible;
  }

  .sig-img {
    display: block;
    width: auto;
    height: auto;
    max-height: 100%;
    max-width: 100%;
    object-fit: contain;
    pointer-events: none;
    position: relative;
    z-index: 1;
  }

  .sig-name {
    font-weight: 700;
    text-decoration: underline;
    text-underline-offset: 2px;
  }

  .signature-line {
    width: auto;
    min-width: 14rem;
    max-width: none;
    margin: 0;
    white-space: nowrap;
    border-bottom: 1px solid #000;
    padding: 0 0.5rem 0.25rem;
    box-sizing: border-box;
    text-align: center;
    color: #000;
  }

  .signature-line--left {
    font-weight: 500;
  }

  .signature-line--right {
    font-weight: 700;
  }
</style>
