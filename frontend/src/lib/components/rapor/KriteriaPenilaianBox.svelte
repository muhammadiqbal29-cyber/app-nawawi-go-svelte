<script>
  /**
   * Kotak kriteria penilaian rapor dalam satu tabel terpadu bergaya Excel:
   * baris judul digabung (colspan penuh, rata kiri) dan nilai kriteria disusun memanjang di baris bawahnya.
   */
  let { kriteriaPenilaian = [] } = $props();

  const DEFAULT_KRITERIA = [
    { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
    { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
    { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
    { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
    { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
  ];

  const items = $derived(
    kriteriaPenilaian && kriteriaPenilaian.length > 0 ? kriteriaPenilaian : DEFAULT_KRITERIA
  );

  const colsPerRow = $derived(
    items.length <= 5 ? items.length : Math.ceil(items.length / Math.ceil(items.length / 5))
  );

  const rows = $derived.by(() => {
    const chunked = [];
    for (let i = 0; i < items.length; i += colsPerRow) {
      chunked.push(items.slice(i, i + colsPerRow));
    }
    return chunked;
  });

  function formatRange(k) {
    return k.min === 0 ? `< ${k.max + 1}` : `${k.min} - ${k.max}`;
  }

  function formatLabel(k) {
    const arab = k.arab || '';
    const indo = k.indo ? `(${k.indo})` : '';
    return [arab, indo].filter(Boolean).join(' ');
  }
</script>

<div class="note-box">
  <table class="note-table">
    <thead>
      <tr>
        <th colspan={colsPerRow * 2} class="kriteria-header">Kriteria Penilaian Rapor</th>
      </tr>
    </thead>
    <tbody>
      {#each rows as row, rowIdx (rowIdx)}
        <tr>
          {#each row as k, colIdx (colIdx)}
            <td class="kriteria-range">{formatRange(k)}</td>
            <td class="kriteria-label">{formatLabel(k)}</td>
          {/each}
          {#if row.length < colsPerRow}
            <td class="kriteria-empty" colspan={(colsPerRow - row.length) * 2}></td>
          {/if}
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  .note-box {
    width: 100%;
    box-sizing: border-box;
    page-break-inside: avoid;
    break-inside: avoid;
  }

  .note-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 7.5pt;
    color: #000;
  }

  .kriteria-header {
    border: 1px solid #000;
    background: #f9fafb;
    padding: 4px 8px;
    text-align: left;
    font-weight: 700;
    font-size: 8pt;
    color: #000;
  }

  .note-table td {
    border: 1px solid #000;
    padding: 4px 5px;
    text-align: center;
    vertical-align: middle;
  }

  .kriteria-range {
    font-weight: 700;
    white-space: nowrap;
    background: #fff;
  }

  .kriteria-label {
    font-weight: 400;
    background: #fff;
  }

  .kriteria-empty {
    background: transparent;
  }
</style>
