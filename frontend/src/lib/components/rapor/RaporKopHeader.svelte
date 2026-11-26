<script>
  import { normalizeKopLine } from './raporUtils.js';

  let {
    logoUrl = '',
    logoX = 600,
    logoY = 20,
    logoSize = 80,
    kopLines = [],
    dividerThickness = 3,
    spacingTop = 0,
    spacingBottom = 16,
    dividerSpacingBottom = 24,
    editableLogo = false,
    isDragging = false,
    onLogoPointerDown = undefined
  } = $props();

  function toPixel(val, fallback) {
    if (val === null || val === '') return 0;
    if (val === undefined) return fallback;
    const num = Number(val);
    return Number.isFinite(num) ? num : fallback;
  }

  let normalizedLines = $derived((kopLines || []).map(normalizeKopLine));
  let resolvedTop = $derived(toPixel(spacingTop, 0));
  let resolvedBottom = $derived(toPixel(spacingBottom, 16));
  let resolvedDividerBottom = $derived(toPixel(dividerSpacingBottom, 24));
</script>

<div
  class="header-section"
  style="position: relative; text-align: center; margin-top: {resolvedTop}px; margin-bottom: {resolvedBottom}px;"
>
  {#if logoUrl}
    {#if editableLogo}
      <img
        src={logoUrl}
        alt="Logo"
        style="position: absolute; left: {logoX}px; top: {logoY}px; width: {logoSize}px; cursor: move; touch-action: none; z-index: 50; border: {isDragging
          ? '1px dashed #3b82f6'
          : '1px transparent solid'};"
        onpointerdown={onLogoPointerDown}
      />
    {:else}
      <img
        src={logoUrl}
        alt="Logo"
        style="position: absolute; left: {logoX}px; top: {logoY}px; width: {logoSize}px; z-index: 50;"
      />
    {/if}
  {/if}
  <div class="kop-lines-stack" style="display: flex; flex-direction: column;">
    {#each normalizedLines as line, i (i)}
      <div
        class="kop-line"
        style="color: {line.color}; font-size: {line.size}px; font-weight: {line.bold
          ? 'bold'
          : 'normal'}; font-style: {line.italic
          ? 'italic'
          : 'normal'}; margin-top: {line.margin_top}px; margin-bottom: {line.margin_bottom}px; letter-spacing: 1px;"
      >
        {line.text}
      </div>
    {/each}
  </div>
</div>

<div
  class="kop-divider"
  style="border-top: {dividerThickness}px double black; border-bottom: none; height: 0; margin-bottom: {resolvedDividerBottom}px;"
></div>
