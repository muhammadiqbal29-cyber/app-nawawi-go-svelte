<script>
  let { data = [], color = '#0ea5e9', max = 100, labelFormat = (val) => val, onBarClick = null } = $props();

  let animationTriggered = $state(false);

  $effect(() => {
    void data;
    animationTriggered = false;
    const t = setTimeout(() => {
      animationTriggered = true;
    }, 50);
    return () => clearTimeout(t);
  });
</script>

<div class="bar-chart-container">
  <div class="y-axis" aria-hidden="true">
    {#each [4, 3, 2, 1, 0] as i (i)}
      <div class="grid-line" style="bottom: {i * 25}%">
        <span class="y-label">{Math.round((max * i) / 4)}</span>
      </div>
    {/each}
  </div>

  <div class="bars-scroll">
    <div class="bars-wrapper" class:bars-wide={data.length > 6}>
      {#each data as item (item.label)}
        {@const pct = max > 0 ? Math.min(100, Math.max(0, (item.value / max) * 100)) : 0}
        <div class="bar-group">
          <div class="bar-track">
            {#if onBarClick}
              <button
                type="button"
                class="bar-fill bar-interactive"
                onclick={() => onBarClick(item)}
                aria-label={`${item.label}: ${labelFormat(item.value)}`}
                style="height: {animationTriggered ? pct : 0}%; background-color: {item.color || color};"
              >
                <span class="bar-val">{item.value}</span>
                <div class="bar-tooltip">
                  <span style="font-weight: 700; font-size: 13px;">{item.label}</span>
                  <span style="font-size: 12px; opacity: 0.9;">{labelFormat(item.value)}</span>
                </div>
              </button>
            {:else}
              <div
                class="bar-fill"
                role="img"
                aria-label={`${item.label}: ${labelFormat(item.value)}`}
                style="height: {animationTriggered ? pct : 0}%; background-color: {item.color || color};"
              >
                <span class="bar-val">{item.value}</span>
                <div class="bar-tooltip">
                  <span style="font-weight: 700; font-size: 13px;">{item.label}</span>
                  <span style="font-size: 12px; opacity: 0.9;">{labelFormat(item.value)}</span>
                </div>
              </div>
            {/if}
          </div>
          <span class="x-label" title={item.label}>
            {item.label}
          </span>
        </div>
      {/each}
    </div>
  </div>
</div>

<style>
  .bar-chart-container {
    position: relative;
    width: 100%;
    height: 360px;
    display: flex;
    padding-left: 34px;
    box-sizing: border-box;
  }

  .y-axis {
    position: absolute;
    top: 32px;
    bottom: 42px;
    left: 0;
    right: 0;
    pointer-events: none;
  }

  .grid-line {
    position: absolute;
    left: 0;
    right: 0;
    border-bottom: 1px dashed rgba(0, 0, 0, 0.08);
    display: flex;
    align-items: center;
  }

  .y-label {
    position: absolute;
    left: 0;
    transform: translateY(50%);
    font-size: 11px;
    color: #64748b;
    font-family: 'Inter', sans-serif;
  }

  .bars-scroll {
    position: relative;
    flex-grow: 1;
    overflow-x: auto;
    overflow-y: hidden;
    height: 100%;
    margin-left: 12px;
    box-sizing: border-box;
  }

  .bars-wrapper {
    position: relative;
    width: 100%;
    height: 100%;
    padding-top: 32px;
    box-sizing: border-box;
    display: flex;
    justify-content: space-around;
    align-items: stretch;
    gap: 8px;
  }

  .bars-wrapper.bars-wide {
    justify-content: flex-start;
    width: max-content;
    min-width: 100%;
  }

  .bar-group {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    height: 100%;
    flex: 1 1 0;
    min-width: 70px;
    max-width: 112px;
  }

  .bars-wide .bar-group {
    flex: 0 0 84px;
  }

  .bar-track {
    flex-grow: 1;
    width: 100%;
    max-width: 44px;
    display: flex;
    align-items: flex-end;
    position: relative;
    border-radius: 6px;
  }

  .bar-fill {
    width: 100%;
    min-height: 2px;
    border-radius: 6px 6px 2px 2px;
    border: none;
    padding: 0;
    transition:
      height 0.9s cubic-bezier(0.16, 1, 0.3, 1),
      filter 0.2s;
    position: relative;
  }

  .bar-interactive {
    cursor: pointer;
  }

  .bar-interactive:hover,
  .bar-interactive:focus-visible {
    filter: brightness(0.88);
    outline: 2px solid #0f172a;
    outline-offset: 2px;
  }

  .bar-val {
    position: absolute;
    bottom: calc(100% + 4px);
    left: 50%;
    transform: translateX(-50%);
    font-size: 11px;
    font-weight: 700;
    color: #334155;
    white-space: nowrap;
    pointer-events: none;
  }

  .x-label {
    margin-top: 8px;
    height: 34px;
    flex-shrink: 0;
    font-size: 11.5px;
    font-weight: 600;
    line-height: 1.25;
    color: #475569;
    font-family: 'Inter', sans-serif;
    width: 100%;
    text-align: center;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    word-break: break-word;
  }

  .bar-tooltip {
    position: absolute;
    top: 8px;
    left: 50%;
    transform: translateX(-50%);
    background: #0f172a;
    color: white;
    padding: 6px 10px;
    border-radius: 6px;
    font-family: inherit;
    white-space: nowrap;
    opacity: 0;
    pointer-events: none;
    transition:
      opacity 0.2s,
      transform 0.2s;
    z-index: 20;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.3);
  }

  .bar-fill:hover .bar-tooltip,
  .bar-fill:focus-visible .bar-tooltip {
    opacity: 1;
    transform: translateX(-50%) translateY(-2px);
  }
</style>
