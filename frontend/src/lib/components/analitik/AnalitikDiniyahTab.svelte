<script>
  import { goto } from '$app/navigation';
  import { SvelteMap } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';

  const KKM = 65;

  let {
    rows = [],
    loading = false,
    error = '',
    selectedRombelKey = 'all',
    jenjangLabel = '',
    onRetry = () => {}
  } = $props();

  let mode = $state('pts'); // 'pts' | 'pas'
  let chartGrouping = $state('per_rombel'); // 'per_rombel' | 'per_angkatan' | 'gabungan'

  let filteredRows = $derived.by(() => {
    if (!Array.isArray(rows)) return [];
    if (!selectedRombelKey || selectedRombelKey === 'all') return rows;
    if (selectedRombelKey.startsWith('kelas:')) {
      const kId = parseInt(selectedRombelKey.slice(6), 10) || 0;
      return rows.filter((r) => (Number(r.kelas_id) || 0) === kId);
    }
    return rows.filter((r) => {
      const rb = r.rombel && r.rombel !== '-' ? String(r.rombel).trim() : '';
      return `${Number(r.kelas_id) || 0}:${rb}` === selectedRombelKey;
    });
  });

  // Angkatan tersedia untuk link menuju rincian AI Diniyah per angkatan
  let angkatanList = $derived.by(() => {
    const map = new SvelteMap();
    for (const r of rows || []) {
      const t = r.tingkat || 'Belum ada Kelas';
      if (t === 'Belum ada Kelas') continue;
      if (!map.has(t)) map.set(t, Number(r.tingkat_level) || 0);
    }
    return [...map.entries()]
      .sort((a, b) => a[1] - b[1] || a[0].localeCompare(b[0]))
      .map((x) => x[0]);
  });

  let kpi = $derived.by(() => {
    const list = filteredRows;
    if (list.length === 0) {
      return {
        avgRapor: 0,
        avgPtsMurni: 0,
        avgPas: 0,
        avgUh: 0,
        belowKkmCount: 0,
        belowKkmPct: 0,
        remidiTotal: 0,
        remidiPassed: 0,
        remidiPct: 0,
        gapValue: 0,
        gapLabel: 'UH → PTS'
      };
    }

    let sumRapor = 0;
    let sumUh = 0;
    let uhCnt = 0;
    let sumPts = 0;
    let ptsCnt = 0;
    let sumPas = 0;
    let pasCnt = 0;
    let below = 0;
    let remidiTotal = 0;
    let remidiPassed = 0;

    for (const r of list) {
      const targetVal = mode === 'pas' ? r.nilai : r.na_pts > 0 ? r.na_pts : r.nilai;
      sumRapor += r.nilai;
      if (r.rata_uh > 0) {
        sumUh += r.rata_uh;
        uhCnt++;
      }
      if (r.murni_pts > 0) {
        sumPts += r.murni_pts;
        ptsCnt++;
      }
      if (r.pas > 0) {
        sumPas += r.pas;
        pasCnt++;
      }
      if (targetVal < KKM) below++;
      const didRemidi = (r.remidi_pts !== null && r.remidi_pts > 0) || (r.murni_pts > 0 && r.murni_pts < KKM && r.na_pts > r.murni_pts);
      if (didRemidi) {
        remidiTotal++;
        if (r.na_pts >= KKM) remidiPassed++;
      }
    }

    const avgRapor = sumRapor / list.length;
    const avgUh = uhCnt > 0 ? sumUh / uhCnt : 0;
    const avgPtsMurni = ptsCnt > 0 ? sumPts / ptsCnt : 0;
    const avgPas = pasCnt > 0 ? sumPas / pasCnt : 0;

    return {
      avgRapor,
      avgPtsMurni,
      avgPas,
      avgUh,
      belowKkmCount: below,
      belowKkmPct: Math.round((below / list.length) * 100),
      remidiTotal,
      remidiPassed,
      remidiPct: remidiTotal > 0 ? Math.round((remidiPassed / remidiTotal) * 100) : 0,
      gapValue: mode === 'pas' ? avgPas - avgUh : avgPtsMurni - avgUh,
      gapLabel: mode === 'pas' ? 'UH → PAS' : 'UH → Murni PTS'
    };
  });

  // Pembangun agregasi per mapel agar bisa dipakai lintas scope (jenjang, angkatan, atau rombel)
  function buildMapelChartRows(list) {
    const grouped = new SvelteMap();
    for (const r of list) {
      const name = r.mapel || 'Tanpa Mapel';
      if (!grouped.has(name)) {
        grouped.set(name, { name, uh: 0, murni: 0, na: 0, pas: 0, rapor: 0, cnt: 0 });
      }
      const g = grouped.get(name);
      g.uh += r.rata_uh;
      g.murni += r.murni_pts;
      g.na += r.na_pts;
      g.pas += r.pas;
      g.rapor += r.nilai;
      g.cnt++;
    }

    return [...grouped.values()]
      .map((g) => ({
        name: g.name,
        uh: g.uh / g.cnt,
        murni: g.murni / g.cnt,
        na: g.na / g.cnt,
        pas: g.pas / g.cnt,
        rapor: g.rapor / g.cnt
      }))
      .sort((a, b) => a.name.localeCompare(b.name));
  }

  let diagramCards = $derived.by(() => {
    if (filteredRows.length === 0) return [];
    if (chartGrouping === 'gabungan') {
      return [
        {
          key: 'gabungan',
          title: `Gabungan ${jenjangLabel || 'Jenjang'} (${filteredRows.length} entri)`,
          tingkat: '',
          avgRapor: kpi.avgRapor,
          belowKkm: kpi.belowKkmCount,
          mapelChart: buildMapelChartRows(filteredRows)
        }
      ];
    }

    const groups = new SvelteMap();
    for (const r of filteredRows) {
      const tk = r.tingkat || 'Belum ada Kelas';
      const rb = r.rombel && r.rombel !== '-' ? String(r.rombel).trim() : '';
      const key =
        chartGrouping === 'per_angkatan'
          ? `ang:${tk}`
          : `rb:${Number(r.kelas_id) || 0}:${tk}:${rb}`;
      if (!groups.has(key)) {
        const label =
          chartGrouping === 'per_angkatan'
            ? `Kelas ${tk}`
            : rb
              ? `Kelas ${tk} ${rb}`
              : `Kelas ${tk}`;
        groups.set(key, {
          key,
          title: label,
          tingkat: tk !== 'Belum ada Kelas' ? tk : '',
          level: Number(r.tingkat_level) || 0,
          rombel: rb,
          rows: []
        });
      }
      groups.get(key).rows.push(r);
    }

    return [...groups.values()]
      .sort((a, b) => a.level - b.level || a.tingkat.localeCompare(b.tingkat) || a.rombel.localeCompare(b.rombel))
      .map((g) => {
        let sumRapor = 0;
        let below = 0;
        for (const r of g.rows) {
          sumRapor += r.nilai;
          const targetVal = mode === 'pas' ? r.nilai : r.na_pts > 0 ? r.na_pts : r.nilai;
          if (targetVal < KKM) below++;
        }
        return {
          key: g.key,
          title: g.title,
          tingkat: g.tingkat,
          entryCount: g.rows.length,
          avgRapor: g.rows.length > 0 ? sumRapor / g.rows.length : 0,
          belowKkm: below,
          mapelChart: buildMapelChartRows(g.rows)
        };
      });
  });

  // Proporsi tuntas per rombel
  let rombelBars = $derived.by(() => {
    const grouped = new SvelteMap();
    for (const r of filteredRows) {
      const rb = r.rombel && r.rombel !== '-' ? r.rombel : '';
      const label = rb ? `${r.tingkat} ${rb}` : r.tingkat;
      if (!grouped.has(label)) {
        grouped.set(label, { label, level: Number(r.tingkat_level) || 0, pass: 0, total: 0 });
      }
      const g = grouped.get(label);
      g.total++;
      const scoreCheck = mode === 'pas' ? r.nilai : r.na_pts > 0 ? r.na_pts : r.nilai;
      if (scoreCheck >= KKM) g.pass++;
    }
    return [...grouped.values()]
      .map((g) => {
        const passPct = g.total > 0 ? Math.round((g.pass / g.total) * 100) : 0;
        return {
          label: g.label,
          level: g.level,
          total: g.total,
          passPct,
          failPct: 100 - passPct
        };
      })
      .sort((a, b) => a.level - b.level || a.label.localeCompare(b.label));
  });

  const kkmY = 200 - KKM * 1.8;

  function chartSlotWidth(len) {
    return len <= 7 ? 96 : 78;
  }

  function chartSvgWidth(len) {
    return Math.max(540, len * chartSlotWidth(len) + 74);
  }

  function chartLabelMax(len) {
    return len <= 7 ? 13 : 10;
  }

  function fmt(val, digits = 1) {
    return Number(val || 0).toLocaleString('id-ID', {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits
    });
  }

  function truncateLabel(str, max = 10) {
    if (!str) return '';
    return str.length > max ? `${str.slice(0, max - 1)}…` : str;
  }
</script>

{#if loading && rows.length === 0}
  <div class="tab-state"><Icon name="loader" size={24} class="spin" /> Memuat analitik Diniyah...</div>
{:else if error}
  <div class="tab-error">
    <p>{error}</p>
    <button type="button" class="btn-retry" onclick={onRetry}>Coba Muat Ulang</button>
  </div>
{:else if filteredRows.length === 0}
  <div class="tab-state">Belum ada nilai Diniyah yang tercatat pada periode dan filter ini.</div>
{:else}
  <div class="diniyah-toolbar">
    <div class="legend-strip">
      {#if mode === 'pts'}
        <span><i class="dot" style="background:#0369A1"></i> Rata-rata UH</span>
        <span><i class="dot" style="background:#94A3B8"></i> Murni PTS</span>
        <span><i class="dot" style="background:#047857"></i> NA Remidi (&ge; {KKM})</span>
        <span><i class="dot" style="background:#BE123C"></i> Di Bawah KKM (&lt; {KKM})</span>
      {:else}
        <span><i class="dot" style="background:#0369A1"></i> Rata-rata UH</span>
        <span><i class="dot" style="background:#6366F1"></i> NA PTS</span>
        <span><i class="dot" style="background:#0F766E"></i> PAS</span>
        <span><i class="dot" style="background:#047857"></i> Nilai Rapor</span>
      {/if}
    </div>

    <div class="toolbar-actions">
      <div class="mode-switch" role="group" aria-label="Pengelompokan diagram kelas Diniyah">
        <button
          type="button"
          class:active={chartGrouping === 'per_rombel'}
          onclick={() => (chartGrouping = 'per_rombel')}
        >
          Per Rombel
        </button>
        <button
          type="button"
          class:active={chartGrouping === 'per_angkatan'}
          onclick={() => (chartGrouping = 'per_angkatan')}
        >
          Per Angkatan
        </button>
        <button
          type="button"
          class:active={chartGrouping === 'gabungan'}
          onclick={() => (chartGrouping = 'gabungan')}
        >
          Gabungan
        </button>
      </div>

      <div class="mode-switch" role="group" aria-label="Mode evaluasi Diniyah">
        <button type="button" class:active={mode === 'pts'} onclick={() => (mode = 'pts')}>
          Evaluasi PTS &amp; Remidi
        </button>
        <button type="button" class:active={mode === 'pas'} onclick={() => (mode = 'pas')}>
          PAS &amp; Nilai Rapor
        </button>
      </div>
    </div>
  </div>

  {#if angkatanList.length > 0}
    <div class="angkatan-bar">
      <span class="angkatan-lbl">Analisis AI &amp; Mapel per Angkatan:</span>
      <div class="angkatan-pills">
        {#each angkatanList as tk (tk)}
          <button
            type="button"
            class="angkatan-chip"
            onclick={() => goto(`/guru/analitik/angkatan/${encodeURIComponent(tk)}`)}
          >
            Kelas {tk} <Icon name="arrowRight" size={13} />
          </button>
        {/each}
      </div>
    </div>
  {/if}

  <div class="kpi-grid">
    <div class="kpi-card">
      <div class="kpi-top">
        <span>{mode === 'pas' ? 'Rata-rata Nilai Rapor' : 'Rata-rata Nilai PTS / Rapor'}</span>
        <span class="pill diniyah">{jenjangLabel || 'Diniyah'}</span>
      </div>
      <div class="kpi-val">{fmt(kpi.avgRapor, 2)}</div>
      <div class="kpi-sub">Dari {filteredRows.length} entri nilai aktif</div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Di Bawah KKM (&lt; {KKM})</span>
        <span class="pill danger">{kpi.belowKkmPct}%</span>
      </div>
      <div class="kpi-val danger">{kpi.belowKkmCount} entri</div>
      <div class="kpi-sub">Butuh perhatian / remidi</div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>{mode === 'pas' ? 'Rata-rata Nilai PAS' : 'Efektivitas Remidi PTS'}</span>
        <span class="pill success">{mode === 'pas' ? 'Bobot 30%' : `${kpi.remidiPct}% Tuntas`}</span>
      </div>
      <div class="kpi-val success">
        {mode === 'pas' ? fmt(kpi.avgPas, 2) : kpi.remidiTotal > 0 ? `${kpi.remidiPassed} / ${kpi.remidiTotal}` : '-'}
      </div>
      <div class="kpi-sub">
        {mode === 'pas' ? 'Rata-rata ujian akhir semester' : 'Siswa remidi yang mencapai KKM'}
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Gap {kpi.gapLabel}</span>
        <span class="pill info">UH {fmt(kpi.avgUh, 1)}</span>
      </div>
      <div class="kpi-val" class:danger={kpi.gapValue < -10}>
        {kpi.gapValue >= 0 ? '+' : ''}{fmt(kpi.gapValue, 1)}
      </div>
      <div class="kpi-sub">Selisih harian terhadap ujian</div>
    </div>
  </div>

  {#each diagramCards as card (card.key)}
    {@const slotW = chartSlotWidth(card.mapelChart.length)}
    {@const cardSvgW = chartSvgWidth(card.mapelChart.length)}
    {@const lblMax = chartLabelMax(card.mapelChart.length)}
    <div class="panel-card">
      <div class="panel-head">
        <div>
          <h4>
            {card.title} —
            {mode === 'pts'
              ? 'UH, Murni PTS, dan NA Remidi per Mapel'
              : 'UH, NA PTS, PAS, dan Nilai Rapor per Mapel'}
          </h4>
          <p>
            Rata-rata {fmt(card.avgRapor, 1)} • {card.belowKkm} entri di bawah KKM {KKM} • Garis putus-putus
            menandai KKM {KKM}
          </p>
        </div>
        {#if card.tingkat}
          <button
            type="button"
            class="angkatan-chip"
            onclick={() => goto(`/guru/analitik/angkatan/${encodeURIComponent(card.tingkat)}`)}
          >
            Rincian AI Kelas {card.tingkat} <Icon name="arrowRight" size={13} />
          </button>
        {/if}
      </div>
      <div class="svg-scroll">
        <svg viewBox="0 0 {cardSvgW} 240" style="min-width: {cardSvgW}px;" class="grouped-svg" aria-label="Grafik Mapel {card.title}">
          {#each [100, 75, 50, 25, 0] as tick (tick)}
            {@const y = 200 - tick * 1.8}
            <line x1="44" y1={y} x2={cardSvgW - 16} y2={y} stroke="#E2E8F0" stroke-width="1" />
            <text x="38" y={y + 4} text-anchor="end" font-size="11" fill="#64748B">{tick}</text>
          {/each}
          <!-- Garis KKM 65 -->
          <line x1="44" y1={kkmY} x2={cardSvgW - 16} y2={kkmY} stroke="#BE123C" stroke-dasharray="5 4" stroke-width="1.5" />
          <text x={cardSvgW - 20} y={kkmY - 5} text-anchor="end" font-size="10" font-weight="700" fill="#BE123C">KKM {KKM}</text>

          {#each card.mapelChart as m, idx (m.name)}
            {@const gx = 56 + idx * slotW}
            {#if mode === 'pts'}
              {@const bars = [
                { val: m.uh, color: '#0369A1', label: 'UH' },
                { val: m.murni, color: '#94A3B8', label: 'Murni PTS' },
                { val: m.na, color: m.na >= KKM ? '#047857' : '#BE123C', label: 'NA PTS' }
              ]}
              {#each bars as b, bi (`${m.name}-${bi}`)}
                {@const h = Math.max(2, Math.round(b.val * 1.8))}
                <rect x={gx + bi * 17} y={200 - h} width="14" height={h} rx="2" fill={b.color}>
                  <title>{card.title} • {m.name} ({b.label}): {fmt(b.val, 1)}</title>
                </rect>
              {/each}
            {:else}
              {@const bars = [
                { val: m.uh, color: '#0369A1', label: 'UH' },
                { val: m.na, color: '#6366F1', label: 'NA PTS' },
                { val: m.pas, color: '#0F766E', label: 'PAS' },
                { val: m.rapor, color: m.rapor >= KKM ? '#047857' : '#BE123C', label: 'Nilai Rapor' }
              ]}
              {#each bars as b, bi (`${m.name}-${bi}`)}
                {@const h = Math.max(2, Math.round(b.val * 1.8))}
                <rect x={gx + bi * 14} y={200 - h} width="11" height={h} rx="2" fill={b.color}>
                  <title>{card.title} • {m.name} ({b.label}): {fmt(b.val, 1)}</title>
                </rect>
              {/each}
            {/if}
            <text x={gx + 24} y="220" text-anchor="middle" font-size="11" font-weight="600" fill="#1E293B">
              <title>{m.name}</title>
              {truncateLabel(m.name, lblMax)}
            </text>
          {/each}
        </svg>
      </div>
    </div>
  {/each}

  <div class="panel-card">
    <div class="panel-head">
      <div>
        <h4>Ketuntasan KKM per Rombel</h4>
        <p>Proporsi entri nilai &ge; {KKM} vs &lt; {KKM}</p>
      </div>
    </div>
    <div class="rombel-list">
      {#each rombelBars as rb (rb.label)}
        <div class="rombel-row">
          <div class="rombel-top">
            <strong>{rb.label}</strong>
            <span>{rb.passPct}% Tuntas • {rb.failPct}% Di Bawah KKM ({rb.total} nilai)</span>
          </div>
          <div class="stacked-bar">
            <div class="bar-pass" style="width:{rb.passPct}%"></div>
            <div class="bar-fail" style="width:{rb.failPct}%"></div>
          </div>
        </div>
      {/each}
    </div>
  </div>
{/if}

<style>
  .diniyah-toolbar {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 0.9rem;
  }
  .legend-strip {
    display: flex;
    flex-wrap: wrap;
    gap: 0.9rem;
    font-size: 0.8rem;
    color: #475569;
  }
  .legend-strip span {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
  }
  .dot {
    width: 10px;
    height: 10px;
    border-radius: 3px;
    display: inline-block;
  }
  .toolbar-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    align-items: center;
  }
  .mode-switch {
    display: inline-flex;
    background: #e2e8f0;
    padding: 3px;
    border-radius: 9px;
    gap: 3px;
  }
  .mode-switch button {
    border: none;
    background: transparent;
    padding: 0.38rem 0.75rem;
    border-radius: 7px;
    font-size: 0.8rem;
    font-weight: 600;
    color: #475569;
    cursor: pointer;
  }
  .mode-switch button.active {
    background: #ffffff;
    color: #4338ca;
    box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08);
  }
  .angkatan-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.6rem;
    background: #eef2ff;
    border: 1px solid #c7d2fe;
    padding: 0.6rem 0.9rem;
    border-radius: 10px;
    margin-bottom: 1rem;
  }
  .angkatan-lbl {
    font-size: 0.8rem;
    font-weight: 600;
    color: #312e81;
  }
  .angkatan-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 0.45rem;
  }
  .angkatan-chip {
    border: 1px solid #a5b4fc;
    background: #ffffff;
    color: #3730a3;
    border-radius: 999px;
    padding: 0.25rem 0.7rem;
    font-size: 0.78rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    cursor: pointer;
  }
  .kpi-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 0.85rem;
    margin-bottom: 1rem;
  }
  .kpi-card {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 0.95rem 1.05rem;
  }
  .kpi-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.78rem;
    color: #64748b;
    font-weight: 600;
  }
  .kpi-val {
    font-size: 1.55rem;
    font-weight: 700;
    color: #0f172a;
    margin: 0.3rem 0 0.15rem;
    font-variant-numeric: tabular-nums;
  }
  .kpi-val.danger {
    color: #be123c;
  }
  .kpi-val.success {
    color: #047857;
  }
  .kpi-sub {
    font-size: 0.76rem;
    color: #64748b;
  }
  .pill {
    font-size: 0.7rem;
    font-weight: 700;
    padding: 0.16rem 0.5rem;
    border-radius: 999px;
  }
  .pill.diniyah { background: #e0e7ff; color: #312e81; }
  .pill.danger { background: #ffe4e6; color: #881337; }
  .pill.success { background: #d1fae5; color: #064e3b; }
  .pill.info { background: #e0f2fe; color: #0c4a6e; }

  .panel-card {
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
    gap: 0.75rem;
    flex-wrap: wrap;
    margin-bottom: 0.85rem;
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
  .svg-scroll {
    overflow-x: auto;
  }
  .grouped-svg {
    width: 100%;
    height: auto;
    display: block;
  }
  .rombel-list {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }
  .rombel-top {
    display: flex;
    justify-content: space-between;
    font-size: 0.82rem;
    margin-bottom: 0.3rem;
  }
  .rombel-top span {
    color: #475569;
    font-variant-numeric: tabular-nums;
  }
  .stacked-bar {
    height: 12px;
    border-radius: 999px;
    background: #ffe4e6;
    overflow: hidden;
    display: flex;
  }
  .bar-pass { background: #047857; }
  .bar-fail { background: #be123c; }
  .tab-state {
    text-align: center;
    padding: 2rem 1rem;
    color: #64748b;
    font-size: 0.88rem;
  }
  .tab-error {
    background: #fff1f2;
    color: #9f1239;
    padding: 1.25rem;
    border-radius: 12px;
    text-align: center;
  }
  .btn-retry {
    margin-top: 0.5rem;
    border: 1px solid #fecdd3;
    background: #ffffff;
    color: #9f1239;
    padding: 0.4rem 0.85rem;
    border-radius: 8px;
    cursor: pointer;
    font-weight: 600;
  }
</style>
