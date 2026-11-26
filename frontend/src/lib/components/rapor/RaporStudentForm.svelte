<script>
  let {
    nama = '-',
    nisNisn = '-',
    kelas = '-',
    semester = '-',
    tahunAjaran = '-',
    extraFields = [],
    showPredicate = false,
    predicate = '',
    useElementIds = false
  } = $props();
</script>

<div class="student-info" class:with-predicate={showPredicate}>
  <div class="info-columns">
    <table class="info-table info-table-left">
      <tbody>
        <tr>
          <td class="info-label">NAMA SISWA</td>
          <td class="info-sep">:</td>
          <td id={useElementIds ? 'student-name' : undefined} class="info-value info-value-bold">
            {nama || '-'}
          </td>
        </tr>
        <tr>
          <td class="info-label">NIS / NISN</td>
          <td class="info-sep">:</td>
          <td id={useElementIds ? 'student-nis' : undefined} class="info-value">
            {nisNisn || '-'}
          </td>
        </tr>
        <tr>
          <td class="info-label">KELAS</td>
          <td class="info-sep">:</td>
          <td id={useElementIds ? 'student-class' : undefined} class="info-value">
            {kelas || '-'}
          </td>
        </tr>
      </tbody>
    </table>

    <table class="info-table info-table-right">
      <tbody>
        <tr>
          <td class="info-label">SEMESTER</td>
          <td class="info-sep">:</td>
          <td class="info-value">{semester || '-'}</td>
        </tr>
        <tr>
          <td class="info-label">TAHUN AJARAN</td>
          <td class="info-sep">:</td>
          <td class="info-value">{tahunAjaran || '-'}</td>
        </tr>
        {#each extraFields as field (field.label)}
          <tr>
            <td class="info-label">{field.label}</td>
            <td class="info-sep">:</td>
            <td class="info-value" class:info-value-bold={field.bold !== false}>
              {field.value || '-'}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>

  {#if showPredicate}
    <div class="predicate-box">
      <div class="predicate-label">PREDIKAT</div>
      <div id={useElementIds ? 'predicate-arabic' : undefined} class="predicate-arabic">
        {predicate || ''}
      </div>
    </div>
  {/if}
</div>

<style>
  .student-info {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1.25rem;
    margin-bottom: 16px;
    font-size: 13.5px;
    color: #000;
  }

  .info-columns {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1.5rem;
    flex: 1;
    min-width: 0;
  }

  .student-info.with-predicate .info-columns {
    gap: 1rem;
  }

  .info-table {
    border: none;
    border-collapse: collapse;
    width: auto;
  }

  .info-table td {
    border: none;
    padding: 3px 0;
    vertical-align: top;
    line-height: 1.35;
    color: #000;
  }

  .info-label {
    color: #334155;
    font-weight: 600;
    white-space: nowrap;
  }

  .info-table-left .info-label {
    min-width: 92px;
  }

  .info-table-right .info-label {
    min-width: 112px;
  }

  .student-info.with-predicate .info-table-left .info-label {
    min-width: 82px;
  }

  .student-info.with-predicate .info-table-right .info-label {
    min-width: 98px;
  }

  .info-sep {
    padding: 3px 8px !important;
    width: 14px;
    text-align: center;
  }

  .info-value {
    font-weight: 500;
    color: #000;
  }

  .info-value-bold {
    font-weight: 700;
  }

  .predicate-box {
    width: 9.25rem;
    flex-shrink: 0;
    padding-left: 0.75rem;
    border-left: 1px solid #e5e7eb;
    text-align: center;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-start;
  }

  .predicate-label {
    font-size: 0.72rem;
    font-weight: 800;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: #334155;
    padding-bottom: 0.15rem;
  }

  .predicate-arabic {
    font-family: 'Aref Ruqaa', 'Amiri', 'Traditional Arabic', serif;
    font-size: 2.65rem;
    font-weight: 700;
    line-height: 1.25;
    color: #000;
  }

  @media print {
    .student-info {
      page-break-inside: avoid;
      break-inside: avoid;
    }
  }
</style>
