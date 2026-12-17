<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import AnalitikClassComparisonCard from './AnalitikClassComparisonCard.svelte';

  let {
    data = null,
    loading = false,
    error = '',
    submodul = 'semester',
    tahap = 0,
    jenjangLabel = '',
    hasCombinedAlquran = false,
    onChangeSubmodul = () => {},
    onOpenOAA = () => {},
    onOpenCombined = () => {},
    onRetry = () => {}
  } = $props();

  const barPalette = ['#047857', '#0F766E', '#4338CA', '#B45309', '#0369A1', '#BE123C'];

  function fmt(val, digits = 2) {
    return Number(val || 0).toLocaleString('id-ID', {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits
    });
  }

  function predColorClass(idx) {
    const classes = ['pred-0', 'pred-1', 'pred-2', 'pred-3', 'pred-4'];
    return classes[idx] || 'pred-none';
  }

  let bars = $derived(Array.isArray(data?.indikator_bars) ? data.indikator_bars : []);
  let svgWidth = $derived(Math.max(460, bars.length * 92 + 70));
  let showSambungPill = $derived(
    Boolean(data?.aktif_sambung_ayat) || Number(data?.counts?.sambung_ayat || 0) > 0
  );
  let weakest = $derived(data?.kpi?.weakest_indikator || null);
</script>

<div class="submodul-bar">
  <div class="submodul-pills" role="tablist" aria-label="Sub-modul Tahfiz dan Tasmi">
    <button
      type="button"
      class="sub-pill"
      class:active={submodul === 'semester'}
      onclick={() => onChangeSubmodul('semester', 0)}
    >
      Tahfiz Semester ({data?.counts?.semester ?? 0})
    </button>
    <button
      type="button"
      class="sub-pill"
      class:active={submodul === 'kelulusan'}
      onclick={() => onChangeSubmodul('kelulusan', 0)}
    >
      Ujian Kelulusan ({data?.counts?.kelulusan ?? 0})
    </button>
    {#if showSambungPill}
      <button
        type="button"
        class="sub-pill"
        class:active={submodul === 'sambung_ayat'}
        onclick={() => onChangeSubmodul('sambung_ayat', 0)}
      >
        Sambung Ayat ({data?.counts?.sambung_ayat ?? 0})
      </button>
    {/if}
    <button
      type="button"
      class="sub-pill"
      class:active={submodul === 'tasmi'}
      onclick={() => onChangeSubmodul('tasmi', tahap)}
    >
      Tasmi' Tahap 1–5 ({data?.counts?.tasmi ?? 0})
    </button>
  </div>

  {#if submodul === 'tasmi'}
    <div class="tahap-pills">
      <button type="button" class:active={tahap === 0} onclick={() => onChangeSubmodul('tasmi', 0)}>
        Semua Tahap
      </button>
      {#each [1, 2, 3, 4, 5] as t (t)}
        <button type="button" class:active={tahap === t} onclick={() => onChangeSubmodul('tasmi', t)}>
          Tahap {t} ({data?.counts?.tasmi_by_tahap?.[String(t)] || 0})
        </button>
      {/each}
    </div>
  {/if}
</div>

{#if loading && !data}
  <div class="tab-state"><Icon name="loader" size={24} class="spin" /> Memuat analitik Tahfiz...</div>
{:else if error}
  <div class="tab-error">
    <p>{error}</p>
    <button type="button" class="btn-retry" onclick={onRetry}>Coba Muat Ulang</button>
  </div>
{:else if !data}
  <div class="tab-state">Belum ada data Tahfiz yang dimuat.</div>
{:else}
  {#if hasCombinedAlquran && submodul === 'semester' && data.cross_track}
    <div class="cross-track-strip">
      <div class="cross-track-text">
        <span>
          Catatan jalur: <strong>{data.cross_track.other_assessed ?? 0}</strong> siswa lain dinilai di jalur
          <strong>{data.cross_track.other_label || 'Tahsin'}</strong> • Total tuntas gabungan:
          <strong>{data.cross_track.combined_assessed ?? 0}/{data.kpi?.total_siswa ?? 0}</strong>
          (belum dinilai sama sekali: <strong>{data.cross_track.combined_unassessed ?? 0}</strong>).
        </span>
      </div>
      <button type="button" class="btn-combined-jump" onclick={onOpenCombined}>
        <span>Lihat Gabungan Al-Qur'an</span>
        <Icon name="arrowRight" size={14} />
      </button>
    </div>
  {/if}

  <div class="kpi-grid">
    <div class="kpi-card">
      <div class="kpi-top">
        <span>
          {submodul === 'sambung_ayat'
            ? 'Rata-rata Sambung Ayat'
            : submodul === 'tasmi'
              ? "Rata-rata Nilai Tasmi'"
              : submodul === 'kelulusan'
                ? 'Rata-rata Ujian Kelulusan'
                : 'Rata-rata Tahfiz Semester'}
        </span>
        <span class="pill tahfiz">{jenjangLabel || 'Al-Qur\'an'}</span>
      </div>
      <div class="kpi-val">{fmt(data.kpi.rata_nilai, 2)}</div>
      <div class="kpi-sub">
        {data.kpi.sudah_dinilai} dinilai •
        {#if submodul !== 'sambung_ayat'}
          rata-rata {fmt(data.kpi.rata_jumlah_materi, 1)} materi
        {:else}
          {data.kpi.sambung_ayat_count} uji juz
        {/if}
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Indikator Terlemah</span>
        <span class="pill danger">{weakest ? `${fmt(weakest.avg_pct, 1)}%` : '-'}</span>
      </div>
      <div class="kpi-val" class:danger={Boolean(weakest && weakest.avg_pct < 75)}>
        {weakest ? (weakest.skor_maks <= 5 ? `${fmt(weakest.avg_raw, 2)}/${weakest.skor_maks}` : fmt(weakest.avg_raw, 1)) : '-'}
      </div>
      <div class="kpi-sub">{weakest ? weakest.nama : 'Belum ada detail skor indikator'}</div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Sambung Ayat</span>
        <span class="pill info">{data.kpi.sambung_ayat_count} data</span>
      </div>
      <div class="kpi-val">{data.aktif_sambung_ayat ? fmt(data.kpi.sambung_ayat_avg, 1) : 'Nonaktif'}</div>
      <div class="kpi-sub">
        {data.aktif_sambung_ayat ? 'Rata-rata uji sambung ayat (0–100)' : 'Tidak diaktifkan pada jenjang ini'}
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Tasmi' Lintas Tahap</span>
        <span class="pill success">{data.kpi.tasmi_count} siswa</span>
      </div>
      <div class="kpi-val success">{data.kpi.tasmi_count > 0 ? fmt(data.kpi.tasmi_avg, 2) : '-'}</div>
      <div class="kpi-sub">Akumulasi nilai Tasmi' terisi</div>
    </div>
  </div>

  <div class="two-col">
    <div class="panel-card">
      <div class="panel-head">
        <div>
          <h4>
            {submodul === 'sambung_ayat'
              ? 'Capaian Sambung Ayat per Juz'
              : 'Grafik Indikator Penilaian Dinamis'}
          </h4>
          <p>{data.detail_count} detail penilaian • Tinggi batang dinormalisasi 0–100%</p>
        </div>
      </div>

      {#if bars.length === 0}
        <div class="empty-inline">Belum ada skor detail indikator pada sub-modul ini.</div>
      {:else}
        <div class="svg-scroll">
          <svg viewBox="0 0 {svgWidth} 230" style="min-width: {svgWidth}px;" class="ind-svg" aria-label="Grafik Indikator Tahfiz">
            {#each [100, 75, 50, 25, 0] as tick (tick)}
              {@const y = 180 - tick * 1.55}
              <line x1="42" y1={y} x2={svgWidth - 16} y2={y} stroke="#E2E8F0" stroke-width="1" />
              <text x="36" y={y + 4} text-anchor="end" font-size="10" fill="#64748B">{tick}%</text>
            {/each}

            {#each bars as b, idx (b.kode)}
              {@const x = 62 + idx * 92}
              {@const h = Math.max(3, Math.round(Number(b.avg_pct || 0) * 1.55))}
              {@const y = 180 - h}
              {@const color = barPalette[idx % barPalette.length]}
              <rect {x} {y} width="44" height={h} rx="5" fill={color}>
                <title>{b.nama}: {fmt(b.avg_raw, 2)} (maks {b.skor_maks}) • {b.sample_count} sampel</title>
              </rect>
              <text x={x + 22} y={y - 6} text-anchor="middle" font-size="11" font-weight="700" fill={color}>
                {b.skor_maks <= 5 ? `${fmt(b.avg_raw, 2)}/${b.skor_maks}` : fmt(b.avg_raw, 1)}
              </text>
              <text x={x + 22} y="202" text-anchor="middle" font-size="11" font-weight="600" fill="#0F172A">
                {b.nama.length > 12 ? `${b.nama.slice(0, 11)}…` : b.nama}
              </text>
              <text x={x + 22} y="216" text-anchor="middle" font-size="9.5" fill="#64748B">
                {b.sample_count} data
              </text>
            {/each}
          </svg>
        </div>
      {/if}
    </div>

    <div class="panel-card">
      <div class="panel-head">
        <div>
          <h4>Distribusi Predikat Al-Qur'an ({jenjangLabel || 'Aktif'})</h4>
          <p>Mengikuti ambang kriteria predikat resmi jenjang sekolah ini</p>
        </div>
      </div>

      <div class="pred-list">
        {#each data.predikats || [] as p, idx (`${p.arab}-${idx}`)}
          <div class="pred-row">
            <div class="pred-meta">
              <span class="pred-lbl">{p.label}</span>
              <span class="pred-cnt">{p.count} siswa ({p.pct}%)</span>
            </div>
            <div class="pred-track">
              <div
                class="pred-fill {p.arab === '-' ? 'pred-none' : predColorClass(idx)}"
                style="width: {p.count > 0 ? Math.max(4, p.pct) : 0}%"
              ></div>
            </div>
          </div>
        {/each}
      </div>
    </div>
  </div>

  <AnalitikClassComparisonCard
    title="Perbandingan Nilai {submodul === 'sambung_ayat' ? 'Sambung Ayat' : submodul === 'tasmi' ? "Tasmi'" : submodul === 'kelulusan' ? 'Ujian Kelulusan' : 'Tahfiz'} Antar Kelas"
    subtitle="Rata-rata capaian tiap kelas / rombel pada sub-modul aktif"
    items={data.class_bars || []}
    mode="tahfiz"
  />

  <div class="panel-card">
    <div class="panel-head">
      <div>
        <h4>Santri Prioritas Evaluasi ({submodul.replace('_', ' ')})</h4>
        <p>Klik baris siswa untuk membuka Profil Holistik OAA</p>
      </div>
    </div>
    <div class="table-wrap">
      <table class="clean-table">
        <thead>
          <tr>
            <th>Santri</th>
            <th>Kelas</th>
            <th>Materi / Juz</th>
            <th>Nilai Akhir</th>
            <th>Predikat</th>
          </tr>
        </thead>
        <tbody>
          {#each data.priority_students || [] as s, idx (`${s.siswa_id}-${s.tahap || 0}-${idx}`)}
            <tr class="clickable" onclick={() => onOpenOAA(s.siswa_id)}>
              <td>
                <strong>{s.nama}</strong>
                {#if s.tahap}
                  <small>Tahap {s.tahap}</small>
                {/if}
              </td>
              <td>{s.kelas_label}</td>
              <td class="num">{s.jumlah_materi}</td>
              <td class="num"><strong>{fmt(s.nilai_akhir, 2)}</strong></td>
              <td>{s.predikat || '-'}</td>
            </tr>
          {:else}
            <tr>
              <td colspan="5" class="empty-cell">Belum ada data penilaian pada sub-modul ini.</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
{/if}

<style>
  .submodul-bar {
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
    margin-bottom: 1rem;
  }
  .submodul-pills, .tahap-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 0.45rem;
  }
  .sub-pill {
    border: 1px solid #fcd34d;
    background: #fffbeb;
    color: #78350f;
    border-radius: 999px;
    padding: 0.38rem 0.85rem;
    font-size: 0.8rem;
    font-weight: 600;
    cursor: pointer;
  }
  .sub-pill.active {
    background: #b45309;
    border-color: #b45309;
    color: #ffffff;
  }
  .tahap-pills button {
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #475569;
    border-radius: 8px;
    padding: 0.28rem 0.65rem;
    font-size: 0.76rem;
    font-weight: 600;
    cursor: pointer;
  }
  .tahap-pills button.active {
    border-color: #b45309;
    background: #fef3c7;
    color: #78350f;
  }
  .kpi-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 0.85rem;
    margin-bottom: 1rem;
  }
  .kpi-card { background: #ffffff; border: 1px solid #e2e8f0; border-radius: 12px; padding: 0.95rem 1.05rem; }
  .kpi-top { display: flex; justify-content: space-between; align-items: center; font-size: 0.78rem; color: #64748b; font-weight: 600; }
  .kpi-val { font-size: 1.55rem; font-weight: 700; color: #0f172a; margin: 0.3rem 0 0.15rem; font-variant-numeric: tabular-nums; }
  .kpi-val.danger { color: #be123c; }
  .kpi-val.success { color: #047857; }
  .kpi-sub { font-size: 0.76rem; color: #64748b; }
  .pill { font-size: 0.7rem; font-weight: 700; padding: 0.16rem 0.5rem; border-radius: 999px; }
  .pill.tahfiz { background: #fef3c7; color: #78350f; }
  .pill.danger { background: #ffe4e6; color: #881337; }
  .pill.info { background: #e0f2fe; color: #0c4a6e; }
  .pill.success { background: #d1fae5; color: #064e3b; }

  .two-col { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1rem; margin-bottom: 1rem; }
  .panel-card { background: #ffffff; border: 1px solid #e2e8f0; border-radius: 12px; padding: 1rem 1.1rem; }
  .panel-head h4 { margin: 0; font-size: 0.95rem; color: #0f172a; }
  .panel-head p { margin: 0.15rem 0 0.75rem; font-size: 0.78rem; color: #64748b; }
  .svg-scroll { overflow-x: auto; }
  .ind-svg { width: 100%; height: auto; display: block; }
  .empty-inline { padding: 2rem 1rem; text-align: center; color: #64748b; font-size: 0.85rem; }

  .pred-list { display: flex; flex-direction: column; gap: 0.7rem; }
  .pred-meta { display: flex; justify-content: space-between; font-size: 0.8rem; margin-bottom: 0.25rem; }
  .pred-lbl { font-weight: 600; color: #1e293b; }
  .pred-cnt { font-variant-numeric: tabular-nums; color: #475569; font-weight: 600; }
  .pred-track { height: 12px; border-radius: 999px; background: #f1f5f9; overflow: hidden; }
  .pred-fill { height: 100%; border-radius: 999px; }
  .pred-0 { background: #047857; }
  .pred-1 { background: #0f766e; }
  .pred-2 { background: #0369a1; }
  .pred-3 { background: #b45309; }
  .pred-4 { background: #be123c; }
  .pred-none { background: #94a3b8; }

  .table-wrap { overflow-x: auto; max-height: 360px; }
  .clean-table { width: 100%; border-collapse: collapse; font-size: 0.82rem; }
  .clean-table th { text-align: left; padding: 0.5rem 0.6rem; border-bottom: 1px solid #e2e8f0; color: #64748b; font-size: 0.75rem; }
  .clean-table td { padding: 0.55rem 0.6rem; border-bottom: 1px solid #f1f5f9; }
  .clean-table tr.clickable { cursor: pointer; }
  .clean-table tr.clickable:hover { background: #f8fafc; }
  .clean-table td small { display: block; color: #64748b; font-size: 0.72rem; }
  .clean-table td.num { font-variant-numeric: tabular-nums; }
  .empty-cell, .tab-state { text-align: center; padding: 2rem 1rem; color: #64748b; }
  .tab-error { background: #fff1f2; color: #9f1239; padding: 1.25rem; border-radius: 12px; text-align: center; }
  .btn-retry { margin-top: 0.5rem; border: 1px solid #fecdd3; background: #ffffff; color: #9f1239; padding: 0.4rem 0.85rem; border-radius: 8px; cursor: pointer; font-weight: 600; }
  .cross-track-strip {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    flex-wrap: wrap;
    background: #ecfdf5;
    border: 1px solid #a7f3d0;
    color: #065f46;
    border-radius: 12px;
    padding: 0.75rem 1rem;
    margin-bottom: 1rem;
    font-size: 0.85rem;
  }
  .cross-track-text { display: flex; flex-wrap: wrap; gap: 0.35rem; align-items: baseline; }
  .btn-combined-jump {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    border: 1px solid #047857;
    background: #ffffff;
    color: #047857;
    border-radius: 8px;
    padding: 0.4rem 0.75rem;
    font-size: 0.8rem;
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
  }
  .btn-combined-jump:hover { background: #d1fae5; }
</style>
