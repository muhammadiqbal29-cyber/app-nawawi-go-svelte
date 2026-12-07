<script>
  import {
    buildDynamicRaporTable,
    filterScoredSambungAyat,
    formatSambungAyatValue,
    hasScoredSambungAyat
  } from './raporUtils.js';

  let {
    details = [],
    indikators = [],
    nilaiHeader = null,
    sambungAyat = [],
    aktifSambungAyat = false,
    divisor = null,
    showDashForMissing = false,
    emptyMessage = 'Belum ada data nilai untuk siswa ini.'
  } = $props();

  let table = $derived(
    buildDynamicRaporTable(details, indikators, nilaiHeader, {
      divisor,
      showDashForMissing
    })
  );

  let scoredSambungList = $derived(filterScoredSambungAyat(sambungAyat));
  let showSambung = $derived(
    scoredSambungList.length > 0 && (aktifSambungAyat || hasScoredSambungAyat(sambungAyat))
  );
</script>

{#if table.rows.length > 0}
  <table class="unified-rapor-table" id="tahfiz-table">
    <thead>
      <tr>
        <th rowspan="2">No</th>
        <th rowspan="2" class="text-left">Nama Surah</th>
        <th colspan={Math.max(1, table.columns.length)}>Kategori Penilaian</th>
        <th rowspan="2">{table.hasMixedBuckets ? 'Total / Maks' : 'Total Poin'}</th>
      </tr>
      <tr>
        {#each table.columns as col (col.kode)}
          <th class="col-kategori">{col.nama}</th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each table.rows as row, index (index)}
        <tr>
          <td>{index + 1}</td>
          <td class="text-left">{row.namaMateri}</td>
          {#each row.cells as cell (cell.kode)}
            <td>{cell.displayVal}</td>
          {/each}
          <td>
            {#if table.hasMixedBuckets && row.totalPoin !== '-' && row.totalMaksPoin > 0}
              {row.totalPoin}/{row.totalMaksPoin}
            {:else}
              {row.totalPoin}
            {/if}
          </td>
        </tr>
      {/each}
    </tbody>
    <tbody>
      <tr class="tfoot-row">
        <td colspan={2 + table.columns.length} class="tfoot-label">Total Poin Diperoleh</td>
        <td class="tfoot-value">{table.totalPoin} / {table.maxPoin}</td>
      </tr>
      <tr class="tfoot-row">
        <td colspan={2 + table.columns.length} class="tfoot-label">Rata-rata Nilai (Skala 100)</td>
        <td class="tfoot-value">{table.averageScore}</td>
      </tr>
    </tbody>
  </table>
{:else}
  <div class="empty-state-message">
    <p>{emptyMessage}</p>
  </div>
{/if}

{#if showSambung}
  <div class="sambung-print-section">
    <div class="sambung-print-title">PENILAIAN SAMBUNG AYAT</div>
    <table class="sambung-print-table sambung-ayat-table">
      <thead>
        <tr>
          <th style="width: 50px;">No</th>
          <th>Juz yang Diuji</th>
          <th style="width: 140px;">Nilai</th>
          <th>Keterangan</th>
        </tr>
      </thead>
      <tbody>
        {#each scoredSambungList as sa, idx (sa.juz)}
          <tr>
            <td>{idx + 1}</td>
            <td>Juz {sa.juz}</td>
            <td style="font-weight: 700;"><strong>{formatSambungAyatValue(sa)}</strong></td>
            <td class="text-left">{sa.keterangan || '-'}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}

<style>
  .unified-rapor-table,
  .sambung-print-table {
    width: 99.8%;
    border-collapse: collapse;
    font-size: 9.5pt;
    margin-bottom: 1.25rem;
  }

  .unified-rapor-table th,
  .unified-rapor-table td,
  .sambung-print-table th,
  .sambung-print-table td {
    border: 1px solid #000;
    padding: 4px 6px;
    text-align: center;
    color: #000;
  }

  .unified-rapor-table th,
  .sambung-print-table th {
    background: #f9fafb;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    font-size: 8.2pt;
  }

  .unified-rapor-table th.col-kategori {
    font-size: 7.4pt;
  }

  .text-left {
    text-align: left !important;
  }

  .tfoot-row td {
    border: 1px solid #000;
    padding: 5px 8px;
    font-weight: 700;
    background: #f9fafb;
  }

  .tfoot-label {
    text-align: right;
    font-size: 9pt;
    text-transform: uppercase;
  }

  .tfoot-value {
    font-size: 9.5pt;
  }

  .sambung-print-section {
    margin-top: -0.5rem;
    margin-bottom: 1.25rem;
    page-break-inside: avoid;
    break-inside: avoid;
  }

  .sambung-print-title {
    font-size: 8.8pt;
    font-weight: 700;
    letter-spacing: 0.05em;
    margin-bottom: 0.35rem;
    color: #000;
  }

  .empty-state-message {
    text-align: center;
    padding: 2rem;
    border: 1px dashed #cbd5e1;
    border-radius: 0.5rem;
    color: #64748b;
    font-size: 0.9rem;
    margin-bottom: 1.5rem;
  }

  .empty-state-message p {
    margin: 0;
  }

  @media print {
    thead {
      display: table-header-group;
    }

    tr {
      page-break-inside: avoid;
    }
  }
</style>
