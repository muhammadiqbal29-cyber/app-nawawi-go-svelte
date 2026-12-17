<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import AnalitikClassComparisonCard from './AnalitikClassComparisonCard.svelte';

  let {
    data = null,
    loading = false,
    error = '',
    jenjangLabel = '',
    hasCombinedAlquran = false,
    onOpenOAA = () => {},
    onOpenCombined = () => {},
    onRetry = () => {}
  } = $props();

  let viewMode = $state('overview'); // 'overview' | 'detail'
  let activeJilid = $state(6);
  let selectedIndKode = $state('');
  let selectedPredKode = $state('');

  $effect(() => {
    if (!data?.kpi) return;
    if (viewMode === 'overview' && data.kpi.jilid_utama) {
      activeJilid = data.kpi.jilid_utama;
    }
  });

  let detail = $derived(data?.jilid_details?.[String(activeJilid)] || null);
  let activeInd = $derived.by(() => {
    const list = detail?.indicators || [];
    if (list.length === 0) return null;
    return list.find((i) => i.kode === selectedIndKode) || list[0];
  });
  let activePred = $derived.by(() => {
    const list = detail?.predikats || [];
    if (list.length === 0) return null;
    return list.find((p) => p.kode === selectedPredKode) || list[0];
  });

  function openJilidDetail(jilid) {
    activeJilid = jilid;
    selectedIndKode = '';
    selectedPredKode = '';
    viewMode = 'detail';
  }

  function formatScore(val) {
    return Number(val || 0).toLocaleString('id-ID', {
      minimumFractionDigits: 1,
      maximumFractionDigits: 2
    });
  }

  function scorePct(val, maks) {
    const maxVal = Number(maks) > 0 ? Number(maks) : 100;
    return Math.min(100, Math.max(0, (Number(val || 0) / maxVal) * 100));
  }

  function barHeightPct(count, maxCount) {
    if (!count) return '10%';
    const ratio = maxCount > 0 ? (count / maxCount) * 86 : 20;
    return `${Math.max(18, Math.round(ratio))}%`;
  }

  let maxJilidCount = $derived.by(() => {
    const bars = data?.jilid_bars || [];
    return Math.max(1, ...bars.map((b) => Number(b.total_terdata) || 0));
  });

  function predColorClass(arabOrKode, idxHint = -1) {
    if (!arabOrKode || arabOrKode === '-') return 'pred-none';
    if (idxHint >= 0 && idxHint < 5) return `pred-${idxHint}`;
    const kriteriaList =
      (Array.isArray(data?.kriteria) && data.kriteria.length > 0 ? data.kriteria : null) ||
      (detail?.predikats || []).filter((p) => p.kode !== '-');
    const foundIdx = kriteriaList.findIndex(
      (k) => k.arab === arabOrKode || k.kode === arabOrKode || k.indo === arabOrKode
    );
    if (foundIdx >= 0) return `pred-${Math.min(4, foundIdx)}`;
    const legacy = { A: 'pred-0', B: 'pred-1', C: 'pred-2', D: 'pred-3', E: 'pred-4' };
    return legacy[arabOrKode] || 'pred-1';
  }
</script>

{#if loading && !data}
  <div class="tab-state"><Icon name="loader" size={24} class="spin" /> Memuat analitik Tahsin...</div>
{:else if error}
  <div class="tab-error">
    <p>{error}</p>
    <button type="button" class="btn-retry" onclick={onRetry}>Coba Muat Ulang</button>
  </div>
{:else if !data}
  <div class="tab-state">Belum ada data Tahsin yang dimuat.</div>
{:else if viewMode === 'overview'}
  {#if hasCombinedAlquran && data.cross_track}
    <div class="cross-track-strip">
      <span>
        Catatan jalur: <strong>{data.cross_track.other_assessed}</strong> siswa lain dinilai di jalur <strong>{data.cross_track.other_label}</strong>
        • Total tuntas gabungan: <strong>{data.cross_track.combined_assessed}/{data.kpi.total_siswa}</strong>
        (belum dinilai sama sekali: <strong>{data.cross_track.combined_unassessed}</strong>).
      </span>
      <button type="button" class="btn-cross-link" onclick={onOpenCombined}>
        Lihat Gabungan Al-Qur'an <Icon name="arrowRight" size={14} />
      </button>
    </div>
  {/if}

  <div class="section-banner">
    <div>
      <span class="badge-tahsin">Skala Input {data.skor_min}–{data.skor_maks} • Nilai Akhir 0–100 • {jenjangLabel || 'Tahsin'}</span>
      <h3>Progres Penilaian &amp; Sebaran Jilid 1–6</h3>
    </div>
    <button type="button" class="btn-outline" onclick={() => openJilidDetail(activeJilid)}>
      Lihat Detail Jilid {activeJilid} <Icon name="arrowRight" size={15} />
    </button>
  </div>

  <div class="kpi-grid">
    <div class="kpi-card">
      <div class="kpi-top">
        <span>Siswa Sudah Dinilai</span>
        <span class="pill success">
          {data.kpi.total_siswa > 0 ? Math.round((data.kpi.sudah_dinilai / data.kpi.total_siswa) * 100) : 0}%
        </span>
      </div>
      <div class="kpi-val success">{data.kpi.sudah_dinilai}</div>
      <div class="kpi-sub">Dari {data.kpi.total_siswa} siswa aktif</div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Belum Dinilai (-)</span>
        <span class="pill warn">Pending</span>
      </div>
      <div class="kpi-val warn">{data.kpi.belum_dinilai}</div>
      <div class="kpi-sub">
        {data.kpi.belum_masuk_jilid > 0
          ? `${data.kpi.belum_masuk_jilid} belum masuk jilid`
          : 'Semua sudah punya data jilid'}
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Siswa Terdata di Jilid</span>
        <span class="pill tahsin">Aktif</span>
      </div>
      <div class="kpi-val">{data.kpi.terdata_jilid}</div>
      <div class="kpi-sub">Total siswa aktif: {data.kpi.total_siswa}</div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Rata-rata Jilid {data.kpi.jilid_utama}</span>
        <span class="pill info">Dominan</span>
      </div>
      <div class="kpi-val">{formatScore(data.kpi.rata_nilai_jilid)}</div>
      <div class="kpi-sub">Skala 0–100 (Input {data.skor_min}–{data.skor_maks})</div>
    </div>
  </div>

  <div class="panel-card">
    <div class="panel-head">
      <div>
        <h4>Sebaran Santri Jilid 1 s.d. Jilid 6</h4>
        <p>Klik kartu jilid mana saja untuk membedah indikator terlemah, predikat, dan rincian per kelas</p>
      </div>
    </div>
    <div class="jilid-grid">
      {#each data.jilid_bars || [] as b (b.jilid)}
        <button
          type="button"
          class="jilid-col-card"
          class:primary={b.jilid === data.kpi.jilid_utama && b.total_terdata > 0}
          onclick={() => openJilidDetail(b.jilid)}
        >
          <div class="jilid-bar-well">
            <div
              class="jilid-bar-fill"
              class:empty={b.total_terdata === 0}
              class:pending={b.total_terdata > 0 && b.sudah_dinilai === 0}
              style="height: {barHeightPct(b.total_terdata, maxJilidCount)}"
            >
              {b.total_terdata}
            </div>
          </div>
          <div class="jilid-col-title">{b.nama_jilid || `Jilid ${b.jilid}`}</div>
          <div class="jilid-col-sub">
            {b.sudah_dinilai} dinilai • {b.belum_dinilai} (-)
          </div>
          <span class="jilid-link">Buka Detail &rarr;</span>
        </button>
      {/each}
    </div>
  </div>

  <AnalitikClassComparisonCard
    title="Perbandingan Tahsin Antar Kelas / Rombel"
    subtitle="Membandingkan rata-rata nilai (0–100) dan progres siswa sudah dinilai di tiap kelas"
    items={data.class_bars || []}
    mode="tahsin"
    skorMaks={100}
  />
{:else}
  <div class="detail-head">
    <button type="button" class="btn-back" onclick={() => (viewMode = 'overview')}>
      <Icon name="arrowLeft" size={16} /> Kembali ke Overview Jilid
    </button>
    <div class="jilid-pills">
      {#each [1, 2, 3, 4, 5, 6] as j (j)}
        {@const jb = data.jilid_bars?.find((x) => x.jilid === j)}
        <button
          type="button"
          class="jilid-pill"
          class:active={activeJilid === j}
          onclick={() => openJilidDetail(j)}
        >
          Jilid {j} ({jb?.total_terdata || 0})
        </button>
      {/each}
    </div>
  </div>

  {#if detail}
    <div class="detail-banner">
      <div>
        <h3>{detail.nama_jilid}</h3>
        <p>
          {detail.total_terdata} siswa terdata ({detail.sudah_dinilai} dinilai • {detail.belum_dinilai} belum dinilai)
          {#if detail.fokus} • Fokus: {detail.fokus}{/if}
        </p>
      </div>
      <div class="detail-avg">
        <span>Rata-rata Jilid (0–100)</span>
        <strong>{formatScore(detail.rata_nilai)}</strong>
      </div>
    </div>

    <div class="two-col">
      <div class="panel-card">
        <div class="panel-head">
          <div>
            <h4>Indikator Terlemah s.d. Terkuat ({detail.jumlah_indikator} Indikator)</h4>
            <p>Klik indikator untuk melihat kelas penyumbang ({data.weak_threshold_label})</p>
          </div>
        </div>
        <div class="bar-list">
          {#each detail.indicators || [] as ind (ind.kode)}
            {@const pct = scorePct(ind.avg_score, data.skor_maks)}
            {@const isWeak = ind.filled_count > 0 && pct < 70}
            <button
              type="button"
              class="ind-row-btn"
              class:selected={activeInd?.kode === ind.kode}
              onclick={() => (selectedIndKode = ind.kode)}
            >
              <div class="ind-row-top">
                <span class:weak-txt={isWeak}>
                  {ind.nama}{#if Number(ind.bobot_persen || 0) > 0} <small class="bobot-mini">({ind.bobot_persen}%)</small>{/if}
                </span>
                <strong>
                  {ind.filled_count > 0 ? formatScore(ind.avg_score) : '-'}
                  {#if ind.weak_count > 0}
                    <small class="weak-tag">({ind.weak_count} lemah)</small>
                  {/if}
                </strong>
              </div>
              <div class="ind-track">
                <div
                  class="ind-fill"
                  class:weak={isWeak}
                  style="width: {ind.filled_count > 0 ? Math.max(4, pct) : 0}%"
                ></div>
              </div>
            </button>
          {/each}
        </div>
        {#if activeInd}
          <div class="class-breakdown-box">
            <div class="cb-title">Rincian Kelas ({activeInd.nama}):</div>
            {#if Object.keys(activeInd.classes || {}).length > 0}
              <div class="cb-chips">
                {#each Object.entries(activeInd.classes) as [cls, cnt] (cls)}
                  <span class="cb-chip">{cls}: <strong>{cnt} siswa</strong></span>
                {/each}
              </div>
            {:else}
              <span class="cb-empty">Belum ada siswa kategori lemah pada indikator ini.</span>
            {/if}
          </div>
        {/if}
      </div>

      <div class="panel-card">
        <div class="panel-head">
          <div>
            <h4>Distribusi Predikat Jilid {detail.jilid}</h4>
            <p>Klik predikat untuk melihat sebaran per kelas</p>
          </div>
        </div>
        <div class="bar-list">
          {#each detail.predikats || [] as pr, idx (pr.kode)}
            <button
              type="button"
              class="ind-row-btn"
              class:selected={activePred?.kode === pr.kode}
              onclick={() => (selectedPredKode = pr.kode)}
            >
              <div class="ind-row-top">
                <span>{pr.label}</span>
                <strong>{pr.count} siswa ({pr.pct}%)</strong>
              </div>
              <div class="ind-track">
                <div
                  class="ind-fill {predColorClass(pr.kode, idx)}"
                  style="width: {pr.count > 0 ? Math.max(4, pr.pct) : 0}%"
                ></div>
              </div>
            </button>
          {/each}
        </div>
        {#if activePred}
          <div class="class-breakdown-box">
            <div class="cb-title">Sebaran Kelas — {activePred.label}:</div>
            {#if Object.keys(activePred.classes || {}).length > 0}
              <div class="cb-chips">
                {#each Object.entries(activePred.classes) as [cls, cnt] (cls)}
                  <span class="cb-chip">{cls}: <strong>{cnt} siswa</strong></span>
                {/each}
              </div>
            {:else}
              <span class="cb-empty">0 siswa pada predikat ini.</span>
            {/if}
          </div>
        {/if}
      </div>
    </div>

    <div class="panel-card">
      <div class="panel-head">
        <div>
          <h4>Daftar Siswa di Jilid {detail.jilid}</h4>
          <p>Diurutkan dari belum dinilai &amp; skor terendah — klik baris untuk membuka Profil OAA Santri</p>
        </div>
      </div>
      <div class="table-wrap">
        <table class="clean-table">
          <thead>
            <tr>
              <th>Santri</th>
              <th>Kelas</th>
              <th>Indikator Terisi</th>
              <th>Nilai Akhir</th>
              <th>Predikat</th>
            </tr>
          </thead>
          <tbody>
            {#each detail.priority_students || [] as s (s.siswa_id)}
              <tr class="clickable" onclick={() => onOpenOAA(s.siswa_id)}>
                <td><strong>{s.nama}</strong></td>
                <td>{s.kelas_label}</td>
                <td class="num">{s.jumlah_indikator} / {detail.jumlah_indikator}</td>
                <td class="num">{s.predikat === '-' ? '-' : formatScore(s.nilai_akhir)}</td>
                <td>
                  <span class="pred-badge {predColorClass(s.predikat)}">{s.predikat}</span>
                </td>
              </tr>
            {:else}
              <tr>
                <td colspan="5" class="empty-cell">Belum ada siswa terdata pada Jilid {detail.jilid}.</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
{/if}

<style>
  .section-banner, .detail-banner {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.75rem;
    background: #f0fdfa;
    border: 1px solid #99f6e4;
    border-radius: 12px;
    padding: 0.9rem 1.1rem;
    margin-bottom: 1rem;
  }
  .badge-tahsin {
    display: inline-block;
    font-size: 0.72rem;
    font-weight: 700;
    color: #0f766e;
    margin-bottom: 0.15rem;
  }
  .section-banner h3, .detail-banner h3 {
    margin: 0;
    font-size: 1.02rem;
    color: #134e4a;
  }
  .detail-banner p {
    margin: 0.2rem 0 0;
    font-size: 0.8rem;
    color: #115e59;
  }
  .detail-avg {
    background: #ffffff;
    border: 1px solid #99f6e4;
    border-radius: 10px;
    padding: 0.45rem 0.9rem;
    text-align: right;
  }
  .detail-avg span {
    display: block;
    font-size: 0.7rem;
    color: #0f766e;
  }
  .detail-avg strong {
    font-size: 1.35rem;
    color: #134e4a;
    font-variant-numeric: tabular-nums;
  }
  .btn-outline, .btn-back {
    border: 1px solid #0f766e;
    background: #ffffff;
    color: #0f766e;
    border-radius: 8px;
    padding: 0.45rem 0.85rem;
    font-size: 0.8rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    cursor: pointer;
  }
  .detail-head {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 0.85rem;
  }
  .jilid-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
  }
  .jilid-pill {
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #475569;
    border-radius: 999px;
    padding: 0.32rem 0.75rem;
    font-size: 0.78rem;
    font-weight: 600;
    cursor: pointer;
  }
  .jilid-pill.active {
    background: #0f766e;
    border-color: #0f766e;
    color: #ffffff;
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
  .kpi-val.success { color: #047857; }
  .kpi-val.warn { color: #b45309; }
  .kpi-sub { font-size: 0.76rem; color: #64748b; }
  .pill { font-size: 0.7rem; font-weight: 700; padding: 0.16rem 0.5rem; border-radius: 999px; }
  .pill.success { background: #d1fae5; color: #064e3b; }
  .pill.warn { background: #fef3c7; color: #78350f; }
  .pill.tahsin { background: #ccfbf1; color: #134e4a; }
  .pill.info { background: #e0f2fe; color: #0c4a6e; }

  .panel-card {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1rem 1.1rem;
    margin-bottom: 1rem;
  }
  .panel-head h4 { margin: 0; font-size: 0.95rem; color: #0f172a; }
  .panel-head p { margin: 0.15rem 0 0.75rem; font-size: 0.78rem; color: #64748b; }

  .jilid-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(135px, 1fr));
    gap: 0.75rem;
  }
  .jilid-col-card {
    border: 1px solid #e2e8f0;
    background: #f8fafc;
    border-radius: 12px;
    padding: 0.85rem 0.65rem;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.35rem;
    cursor: pointer;
    transition: border-color 0.15s ease, background 0.15s ease;
  }
  .jilid-col-card:hover { border-color: #0f766e; background: #f0fdfa; }
  .jilid-col-card.primary { border: 2px solid #0f766e; background: #f0fdfa; }
  .jilid-bar-well {
    width: 100%;
    height: 130px;
    display: flex;
    align-items: flex-end;
    justify-content: center;
  }
  .jilid-bar-fill {
    width: 44px;
    border-radius: 8px 8px 0 0;
    background: #0f766e;
    color: #ffffff;
    font-weight: 700;
    font-size: 0.85rem;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding-top: 6px;
    font-variant-numeric: tabular-nums;
  }
  .jilid-bar-fill.pending { background: #b45309; }
  .jilid-bar-fill.empty { background: #cbd5e1; color: #475569; align-items: center; padding-top: 0; }
  .jilid-col-title { font-weight: 700; font-size: 0.9rem; color: #0f172a; }
  .jilid-col-sub { font-size: 0.73rem; color: #64748b; font-variant-numeric: tabular-nums; }
  .jilid-link { font-size: 0.75rem; font-weight: 600; color: #0f766e; margin-top: 0.2rem; }

  .two-col {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
    gap: 1rem;
  }
  .bar-list { display: flex; flex-direction: column; gap: 0.55rem; }
  .ind-row-btn {
    text-align: left;
    border: 1px solid transparent;
    background: #f8fafc;
    border-radius: 8px;
    padding: 0.5rem 0.65rem;
    cursor: pointer;
  }
  .ind-row-btn.selected {
    border-color: #0f766e;
    background: #f0fdfa;
  }
  .ind-row-top {
    display: flex;
    justify-content: space-between;
    gap: 0.5rem;
    font-size: 0.8rem;
    margin-bottom: 0.3rem;
  }
  .weak-txt { color: #9f1239; font-weight: 600; }
  .weak-tag { color: #be123c; font-weight: 600; }
  .bobot-mini { color: #0f766e; font-weight: 600; font-size: 0.72rem; }
  .ind-track { height: 8px; border-radius: 999px; background: #e2e8f0; overflow: hidden; }
  .ind-fill { height: 100%; background: #0f766e; border-radius: 999px; }
  .ind-fill.weak { background: #be123c; }
  .ind-fill.pred-0 { background: #047857; }
  .ind-fill.pred-1 { background: #0f766e; }
  .ind-fill.pred-2 { background: #0369a1; }
  .ind-fill.pred-3 { background: #b45309; }
  .ind-fill.pred-4 { background: #be123c; }
  .ind-fill.pred-none { background: #94a3b8; }

  .class-breakdown-box {
    margin-top: 0.85rem;
    background: #f8fafc;
    border: 1px dashed #cbd5e1;
    border-radius: 8px;
    padding: 0.65rem 0.8rem;
  }
  .cb-title { font-size: 0.78rem; font-weight: 700; color: #334155; margin-bottom: 0.4rem; }
  .cb-chips { display: flex; flex-wrap: wrap; gap: 0.4rem; }
  .cb-chip {
    background: #ffffff;
    border: 1px solid #cbd5e1;
    border-radius: 999px;
    padding: 0.2rem 0.6rem;
    font-size: 0.76rem;
    color: #0f172a;
  }
  .cb-empty { font-size: 0.78rem; color: #64748b; }

  .table-wrap { overflow-x: auto; max-height: 360px; }
  .clean-table { width: 100%; border-collapse: collapse; font-size: 0.82rem; }
  .clean-table th { text-align: left; padding: 0.5rem 0.6rem; border-bottom: 1px solid #e2e8f0; color: #64748b; font-size: 0.75rem; }
  .clean-table td { padding: 0.55rem 0.6rem; border-bottom: 1px solid #f1f5f9; }
  .clean-table tr.clickable { cursor: pointer; }
  .clean-table tr.clickable:hover { background: #f8fafc; }
  .clean-table td.num { font-variant-numeric: tabular-nums; }
  .pred-badge {
    display: inline-block;
    min-width: 26px;
    text-align: center;
    padding: 0.15rem 0.45rem;
    border-radius: 6px;
    font-weight: 700;
    font-size: 0.76rem;
    background: #e2e8f0;
    color: #334155;
  }
  .pred-badge.pred-0 { background: #d1fae5; color: #064e3b; }
  .pred-badge.pred-1 { background: #ccfbf1; color: #134e4a; }
  .pred-badge.pred-2 { background: #e0f2fe; color: #0c4a6e; }
  .pred-badge.pred-3 { background: #fef3c7; color: #78350f; }
  .pred-badge.pred-4 { background: #ffe4e6; color: #881337; }
  .empty-cell, .tab-state { text-align: center; padding: 2rem 1rem; color: #64748b; }
  .cross-track-strip {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 0.65rem;
    background: #ecfdf5;
    border: 1px solid #a7f3d0;
    color: #065f46;
    border-radius: 10px;
    padding: 0.65rem 0.9rem;
    margin-bottom: 0.85rem;
    font-size: 0.8rem;
  }
  .btn-cross-link {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    border: 1px solid #047857;
    background: #ffffff;
    color: #047857;
    border-radius: 7px;
    padding: 0.3rem 0.65rem;
    font-size: 0.76rem;
    font-weight: 700;
    cursor: pointer;
  }
  .tab-error { background: #fff1f2; color: #9f1239; padding: 1.25rem; border-radius: 12px; text-align: center; }
  .btn-retry { margin-top: 0.5rem; border: 1px solid #fecdd3; background: #ffffff; color: #9f1239; padding: 0.4rem 0.85rem; border-radius: 8px; cursor: pointer; font-weight: 600; }
</style>
