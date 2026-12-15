<script>
  let {
    title = 'Perbandingan Antar Kelas / Rombel',
    subtitle = '',
    items = [],
    mode = 'tahfiz', // 'tahsin' | 'tahfiz' | 'keseharian'
    skorMaks = 100
  } = $props();

  let list = $derived(Array.isArray(items) ? items : []);
  let svgWidth = $derived(Math.max(460, list.length * 86 + 70));

  let maxViolCount = $derived.by(() => {
    if (mode !== 'keseharian') return 1;
    return Math.max(
      1,
      ...list.map((c) => Math.max(Number(c.secondary_count) || 0, Number(c.tertiary_count) || 0))
    );
  });

  function fmt(val, digits = 1) {
    return Number(val || 0).toLocaleString('id-ID', {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits
    });
  }

  function scoreBarColor(pct) {
    if (pct >= 85) return '#047857';
    if (pct >= 75) return '#0F766E';
    if (pct >= 65) return '#B45309';
    return '#BE123C';
  }
</script>

{#if list.length > 1}
  <div class="panel-card class-comp-card">
    <div class="panel-head">
      <div>
        <h4>{title}</h4>
        {#if subtitle}
          <p>{subtitle}</p>
        {/if}
      </div>
      {#if mode === 'keseharian'}
        <div class="legend-inline">
          <span><i class="dot" style="background:#6D28D9"></i> Rata Adab</span>
          <span><i class="dot" style="background:#BE123C"></i> Kasus Pelanggaran</span>
          <span><i class="dot" style="background:#0F766E"></i> Pelaksanaan Iqob</span>
        </div>
      {:else if mode === 'tahsin'}
        <div class="legend-inline">
          <span><i class="dot" style="background:#0F766E"></i> Rata-rata Nilai</span>
          <span><i class="dot" style="background:#047857"></i> % Siswa Dinilai</span>
        </div>
      {/if}
    </div>

    <div class="svg-scroll">
      <svg viewBox="0 0 {svgWidth} 225" style="min-width: {svgWidth}px;" class="comp-svg" aria-label={title}>
        {#each [100, 75, 50, 25, 0] as tick (tick)}
          {@const y = 175 - tick * 1.45}
          <line x1="42" y1={y} x2={svgWidth - 16} y2={y} stroke="#E2E8F0" stroke-width="1" />
          <text x="36" y={y + 4} text-anchor="end" font-size="10" fill="#64748B">{tick}%</text>
        {/each}

        {#each list as c, idx (c.label)}
          {@const x = 58 + idx * 86}
          {#if mode === 'keseharian'}
            {@const adabH = Math.max(2, Math.round(Number(c.avg_pct || 0) * 1.45))}
            {@const pelPct = (Number(c.secondary_count || 0) / maxViolCount) * 100}
            {@const pelH = Math.max(2, Math.round(pelPct * 1.45))}
            {@const iqobPct = (Number(c.tertiary_count || 0) / maxViolCount) * 100}
            {@const iqobH = Math.max(2, Math.round(iqobPct * 1.45))}
            <rect x={x} y={175 - adabH} width="14" height={adabH} rx="3" fill="#6D28D9">
              <title>{c.label} — Adab: {fmt(c.avg_nilai, 1)}</title>
            </rect>
            <rect x={x + 17} y={175 - pelH} width="14" height={pelH} rx="3" fill="#BE123C">
              <title>{c.label} — Pelanggaran: {c.secondary_count} kasus</title>
            </rect>
            <rect x={x + 34} y={175 - iqobH} width="14" height={iqobH} rx="3" fill="#0F766E">
              <title>{c.label} — Iqob: {c.tertiary_count} kali</title>
            </rect>
            <text x={x + 24} y="196" text-anchor="middle" font-size="11" font-weight="700" fill="#0F172A">
              {c.label}
            </text>
            <text x={x + 24} y="211" text-anchor="middle" font-size="9.5" fill="#64748B">
              {c.secondary_count} pel. • {c.tertiary_count} iqob
            </text>
          {:else if mode === 'tahsin'}
            {@const valH = Math.max(2, Math.round(Number(c.avg_pct || 0) * 1.45))}
            {@const assessedPct = c.total_siswa > 0 ? Math.round((c.sudah_dinilai / c.total_siswa) * 100) : 0}
            {@const assessedH = Math.max(2, Math.round(assessedPct * 1.45))}
            <rect x={x + 4} y={175 - valH} width="18" height={valH} rx="3" fill="#0F766E">
              <title>{c.label} — Rata Nilai: {fmt(c.avg_nilai, 1)} / {skorMaks}</title>
            </rect>
            <rect x={x + 26} y={175 - assessedH} width="18" height={assessedH} rx="3" fill="#047857">
              <title>{c.label} — Dinilai: {c.sudah_dinilai} / {c.total_siswa} ({assessedPct}%)</title>
            </rect>
            <text x={x + 13} y={175 - valH - 5} text-anchor="middle" font-size="10" font-weight="700" fill="#0F766E">
              {c.sudah_dinilai > 0 ? (skorMaks <= 5 ? fmt(c.avg_nilai, 1) : fmt(c.avg_nilai, 0)) : '-'}
            </text>
            <text x={x + 35} y={175 - assessedH - 5} text-anchor="middle" font-size="10" font-weight="700" fill="#047857">
              {assessedPct}%
            </text>
            <text x={x + 24} y="196" text-anchor="middle" font-size="11" font-weight="700" fill="#0F172A">
              {c.label}
            </text>
            <text x={x + 24} y="211" text-anchor="middle" font-size="9.5" fill="#64748B">
              {c.sudah_dinilai}/{c.total_siswa} siswa
            </text>
          {:else}
            {@const barH = Math.max(2, Math.round(Number(c.avg_pct || 0) * 1.45))}
            {@const col = c.sudah_dinilai > 0 ? scoreBarColor(c.avg_pct) : '#CBD5E1'}
            <rect x={x + 6} y={175 - barH} width="36" height={barH} rx="4" fill={col}>
              <title>{c.label} — Rata Nilai: {fmt(c.avg_nilai, 2)} ({c.sudah_dinilai}/{c.total_siswa} siswa)</title>
            </rect>
            <text x={x + 24} y={175 - barH - 6} text-anchor="middle" font-size="10.5" font-weight="700" fill={col}>
              {c.sudah_dinilai > 0 ? fmt(c.avg_nilai, 1) : '-'}
            </text>
            <text x={x + 24} y="196" text-anchor="middle" font-size="11" font-weight="700" fill="#0F172A">
              {c.label}
            </text>
            <text x={x + 24} y="211" text-anchor="middle" font-size="9.5" fill="#64748B">
              {c.sudah_dinilai}/{c.total_siswa} dinilai
            </text>
          {/if}
        {/each}
      </svg>
    </div>
  </div>
{/if}

<style>
  .class-comp-card {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1rem 1.1rem;
    margin-bottom: 1rem;
  }
  .panel-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: 0.65rem;
    margin-bottom: 0.7rem;
  }
  .panel-head h4 {
    margin: 0;
    font-size: 0.95rem;
    color: #0f172a;
  }
  .panel-head p {
    margin: 0.15rem 0 0;
    font-size: 0.78rem;
    color: #64748b;
  }
  .legend-inline {
    display: flex;
    flex-wrap: wrap;
    gap: 0.7rem;
    font-size: 0.76rem;
    color: #475569;
  }
  .legend-inline span {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
  }
  .dot {
    width: 9px;
    height: 9px;
    border-radius: 3px;
    display: inline-block;
  }
  .svg-scroll {
    overflow-x: auto;
  }
  .comp-svg {
    width: 100%;
    height: auto;
    display: block;
  }
</style>
