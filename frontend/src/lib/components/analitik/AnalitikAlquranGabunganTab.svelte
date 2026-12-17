<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import { isPlaceholderNis } from '$lib/components/rapor/raporUtils.js';

  let {
    data = null,
    loading = false,
    error = '',
    jenjangLabel = '',
    onOpenOAA = () => {},
    onOpenTahsin = () => {},
    onOpenTahfiz = () => {},
    onRetry = () => {}
  } = $props();

  let unassessedQuery = $state('');

  function fmt(val, digits = 2) {
    return Number(val || 0).toLocaleString('id-ID', {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits
    });
  }

  function pctPart(part, total) {
    if (!total || total <= 0 || !part || part <= 0) return 0;
    return Math.min(100, Math.max(0, (Number(part) / Number(total)) * 100));
  }

  function predColorClass(idx) {
    const classes = ['pred-0', 'pred-1', 'pred-2', 'pred-3', 'pred-4'];
    return classes[idx] || 'pred-none';
  }

  let kpi = $derived(data?.kpi || {});
  let classBars = $derived(Array.isArray(data?.class_bars) ? data.class_bars : []);
  let unassessedAll = $derived(Array.isArray(data?.unassessed_students) ? data.unassessed_students : []);
  let overlapStudents = $derived(Array.isArray(data?.overlap_students) ? data.overlap_students : []);

  let filteredUnassessed = $derived.by(() => {
    const q = unassessedQuery.trim().toLowerCase();
    if (!q) return unassessedAll;
    return unassessedAll.filter(
      (s) =>
        (s.nama || '').toLowerCase().includes(q) ||
        (s.kelas_label || '').toLowerCase().includes(q) ||
        (s.nis || '').toLowerCase().includes(q)
    );
  });

  let bannerState = $derived.by(() => {
    if (!kpi.total_siswa) return 'empty';
    if (kpi.is_sempurna && Number(kpi.ganda_count || 0) === 0) return 'perfect';
    if (kpi.is_sempurna && Number(kpi.ganda_count || 0) > 0) return 'overlap';
    return 'incomplete';
  });
</script>

{#if loading && !data}
  <div class="tab-state"><Icon name="loader" size={24} class="spin" /> Memuat analitik gabungan Al-Qur'an...</div>
{:else if error}
  <div class="tab-error">
    <p>{error}</p>
    <button type="button" class="btn-retry" onclick={onRetry}>Coba Muat Ulang</button>
  </div>
{:else if !data}
  <div class="tab-state">Belum ada data gabungan Al-Qur'an yang dimuat.</div>
{:else}
  <div class="readiness-banner state-{bannerState}">
    <div class="readiness-left">
      <div class="readiness-icon">
        {#if bannerState === 'perfect'}
          <Icon name="checkCircle" size={22} />
        {:else}
          <Icon name="alertCircle" size={22} />
        {/if}
      </div>
      <div>
        <div class="readiness-kicker">
          GABUNGAN TAHSIN ∪ TAHFIZ SEMESTER • {jenjangLabel || "Al-Qur'an"}
        </div>
        <h3>
          {#if bannerState === 'perfect'}
            Penilaian Al-Qur'an Sudah Sempurna (100%)
          {:else if bannerState === 'overlap'}
            Cakupan 100%, Terdapat {kpi.ganda_count} Siswa Terdata di Kedua Jalur
          {:else if bannerState === 'empty'}
            Belum Ada Siswa Aktif pada Cakupan Ini
          {:else}
            Penilaian Belum Sempurna — {kpi.belum_dinilai} dari {kpi.total_siswa} Siswa Belum Dinilai
          {/if}
        </h3>
        <p>
          {#if bannerState === 'perfect'}
            Seluruh {kpi.total_siswa} siswa aktif sudah memiliki nilai di jalur Tahsin ({kpi.tahsin_only_count}) atau Tahfiz ({kpi.tahfiz_only_count}) tanpa duplikasi jalur.
          {:else if bannerState === 'overlap'}
            Semua {kpi.total_siswa} siswa sudah memiliki nilai, namun {kpi.ganda_count} siswa dinilai di Tahsin sekaligus Tahfiz. Periksa tabel anomali di bawah jika perlu merapikan.
          {:else if bannerState !== 'empty'}
            {kpi.sudah_dinilai} siswa sudah tuntas ({kpi.tahsin_only_count} Tahsin saja, {kpi.tahfiz_only_count} Tahfiz saja{kpi.ganda_count > 0 ? `, ${kpi.ganda_count} ganda` : ''}). Cek daftar siswa yang masih kosong di bawah.
          {/if}
        </p>
      </div>
    </div>

    <div class="readiness-actions">
      <button type="button" class="btn-track tahsin" onclick={onOpenTahsin}>
        Detail Tahsin ({kpi.tahsin_count ?? 0}) <Icon name="arrowRight" size={14} />
      </button>
      <button type="button" class="btn-track tahfiz" onclick={onOpenTahfiz}>
        Detail Tahfiz ({kpi.tahfiz_count ?? 0}) <Icon name="arrowRight" size={14} />
      </button>
    </div>
  </div>

  <div class="kpi-grid">
    <div class="kpi-card">
      <div class="kpi-top">
        <span>Ketuntasan Gabungan</span>
        <span class="pill" class:success={kpi.is_sempurna} class:warn={!kpi.is_sempurna}>
          {fmt(kpi.persen_tuntas, 1)}%
        </span>
      </div>
      <div class="kpi-val" class:success={kpi.is_sempurna}>
        {kpi.sudah_dinilai ?? 0} <small class="kpi-denom">/ {kpi.total_siswa ?? 0}</small>
      </div>
      <div class="kpi-sub">Siswa tuntas di salah satu jalur Al-Qur'an</div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Belum Dinilai Sama Sekali</span>
        <span class="pill" class:success={(kpi.belum_dinilai || 0) === 0 && (kpi.total_siswa || 0) > 0} class:danger={(kpi.belum_dinilai || 0) > 0}>
          {(kpi.belum_dinilai || 0) === 0 && (kpi.total_siswa || 0) > 0 ? 'Lengkap' : 'Tertinggal'}
        </span>
      </div>
      <div class="kpi-val" class:success={(kpi.belum_dinilai || 0) === 0 && (kpi.total_siswa || 0) > 0} class:danger={(kpi.belum_dinilai || 0) > 0}>
        {kpi.belum_dinilai ?? 0}
      </div>
      <div class="kpi-sub">
        {kpi.kelas_sempurna_count ?? 0} dari {kpi.total_kelas ?? 0} rombel tuntas 100%
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Sebaran Jalur Siswa</span>
        <span class="pill" class:success={(kpi.ganda_count || 0) === 0} class:danger={(kpi.ganda_count || 0) > 0}>
          {(kpi.ganda_count || 0) > 0 ? `${kpi.ganda_count} ganda` : '0 ganda'}
        </span>
      </div>
      <div class="kpi-val track-split">
        <span class="t-tahsin">{kpi.tahsin_count ?? 0}</span>
        <span class="t-sep">/</span>
        <span class="t-tahfiz">{kpi.tahfiz_count ?? 0}</span>
      </div>
      <div class="kpi-sub">
        {kpi.tahsin_count ?? 0} Tahsin • {kpi.tahfiz_count ?? 0} Tahfiz{kpi.ganda_count > 0 ? ` (${kpi.ganda_count} ikut keduanya)` : ''}
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Rata-rata Gabungan (0–100)</span>
        <span class="pill info">Skala Setara</span>
      </div>
      <div class="kpi-val">{kpi.sudah_dinilai > 0 ? fmt(kpi.rata_nilai, 2) : '-'}</div>
      <div class="kpi-sub">
        Tahsin: {kpi.tahsin_count > 0 ? fmt(kpi.rata_tahsin, 2) : '-'} • Tahfiz: {kpi.tahfiz_count > 0 ? fmt(kpi.rata_tahfiz, 2) : '-'}
      </div>
    </div>
  </div>

  <div class="panel-card panel-classes">
    <div class="panel-head row-head">
      <div>
        <h4>Kelengkapan Penilaian per Kelas / Rombel</h4>
        <p>Menggabungkan peserta Tahsin &amp; Tahfiz di tiap rombel untuk melihat kelas mana yang sudah 100% tuntas</p>
      </div>
      <div class="legend-inline">
        <span><i class="dot" style="background:#0F766E"></i> Tahsin</span>
        <span><i class="dot" style="background:#B45309"></i> Tahfiz</span>
        {#if Number(kpi.ganda_count || 0) > 0}
          <span><i class="dot" style="background:#6D28D9"></i> Ganda</span>
        {/if}
        <span><i class="dot" style="background:#E2E8F0"></i> Belum Dinilai</span>
      </div>
    </div>

    {#if classBars.length === 0}
      <div class="empty-inline">Belum ada kelas/rombel siswa aktif.</div>
    {:else}
      <div class="class-progress-grid">
        {#each classBars as cls (`${cls.kelas_id}:${cls.rombel}`)}
          {@const wTahsin = pctPart(cls.tahsin_only_count, cls.total_siswa)}
          {@const wTahfiz = pctPart(cls.tahfiz_only_count, cls.total_siswa)}
          {@const wGanda = pctPart(cls.ganda_count, cls.total_siswa)}
          <div class="class-prog-card" class:complete={cls.is_sempurna}>
            <div class="cp-head">
              <strong>{cls.label}</strong>
              {#if cls.total_siswa === 0}
                <span class="status-chip none">0 siswa</span>
              {:else if cls.is_sempurna}
                <span class="status-chip perfect">Sempurna {cls.sudah_dinilai}/{cls.total_siswa}</span>
              {:else}
                <span class="status-chip missing">Kurang {cls.belum_dinilai}</span>
              {/if}
            </div>

            <div class="stack-track" title="{cls.label}: {cls.sudah_dinilai}/{cls.total_siswa} tuntas ({fmt(cls.persen_tuntas, 1)}%)">
              {#if wTahsin > 0}
                <div class="stack-seg tahsin" style="width: {wTahsin}%"></div>
              {/if}
              {#if wTahfiz > 0}
                <div class="stack-seg tahfiz" style="width: {wTahfiz}%"></div>
              {/if}
              {#if wGanda > 0}
                <div class="stack-seg ganda" style="width: {wGanda}%"></div>
              {/if}
            </div>

            <div class="cp-meta">
              <span>
                <strong>{fmt(cls.persen_tuntas, 0)}%</strong>
                ({cls.tahsin_count} Tahsin + {cls.tahfiz_count} Tahfiz{cls.ganda_count > 0 ? `, ${cls.ganda_count} ganda` : ''})
              </span>
              <span class="cp-avg">
                Rata: <strong>{cls.sudah_dinilai > 0 ? fmt(cls.avg_nilai, 1) : '-'}</strong>
              </span>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <div class="two-col">
    <div class="panel-card">
      <div class="panel-head">
        <div>
          <h4>Distribusi Predikat Al-Qur'an Gabungan</h4>
          <p>Gabungan seluruh santri pada jalur Tahsin maupun Tahfiz (skala 0–100)</p>
        </div>
      </div>

      <div class="pred-list">
        {#each data.predikats || [] as p, idx (`${p.arab}-${idx}`)}
          <div class="pred-row">
            <div class="pred-meta">
              <span class="pred-lbl">{p.label}</span>
              <span class="pred-cnt">
                {p.count} siswa{p.arab !== '-' ? ` (${p.pct}%)` : ''}
              </span>
            </div>
            <div class="pred-track">
              <div
                class="pred-fill {p.arab === '-' ? 'pred-none' : predColorClass(idx)}"
                style="width: {p.arab === '-'
                  ? (kpi.total_siswa > 0 ? Math.max(p.count > 0 ? 4 : 0, Math.round((p.count / kpi.total_siswa) * 100)) : 0)
                  : (p.count > 0 ? Math.max(4, p.pct) : 0)}%"
              ></div>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <div class="panel-card">
      <div class="panel-head unassessed-head">
        <div>
          <h4>Santri Belum Dinilai Sama Sekali ({unassessedAll.length})</h4>
          <p>Santri aktif yang belum memiliki nilai di Tahsin maupun Tahfiz • klik nama untuk buka Profil OAA</p>
        </div>
        {#if unassessedAll.length > 5}
          <input
            type="text"
            class="mini-search"
            bind:value={unassessedQuery}
            placeholder="Cari nama/kelas..."
            aria-label="Cari santri belum dinilai"
          />
        {/if}
      </div>

      {#if unassessedAll.length === 0}
        <div class="all-done-box">
          <Icon name="checkCircle" size={28} />
          <div>
            <strong>Tidak ada siswa yang tertinggal!</strong>
            <p>Semua santri aktif pada filter ini sudah tercatat di Tahsin atau Tahfiz.</p>
          </div>
        </div>
      {:else}
        <div class="table-wrap">
          <table class="clean-table">
            <thead>
              <tr>
                <th>Santri</th>
                <th>Kelas</th>
                <th>Keterangan</th>
              </tr>
            </thead>
            <tbody>
              {#each filteredUnassessed as s (s.siswa_id)}
                <tr class="clickable" onclick={() => onOpenOAA(s.siswa_id)}>
                  <td>
                    <strong>{s.nama}</strong>
                    {#if s.nis && !isPlaceholderNis(s.nis)}
                      <small>NIS {s.nis}</small>
                    {/if}
                  </td>
                  <td>{s.kelas_label}</td>
                  <td><span class="draft-chip">{s.status_draft}</span></td>
                </tr>
              {:else}
                <tr>
                  <td colspan="3" class="empty-cell">Tidak ada nama yang cocok dengan "{unassessedQuery}".</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>
  </div>

  {#if overlapStudents.length > 0}
    <div class="panel-card overlap-card">
      <div class="panel-head">
        <div>
          <h4>Anomali: Santri Terdata di Tahsin Sekaligus Tahfiz ({overlapStudents.length})</h4>
          <p>Sesuai aturan sekolah, siswa seharusnya hanya mengikuti salah satu jalur. Klik baris untuk mengecek detail OAA santri.</p>
        </div>
      </div>
      <div class="table-wrap">
        <table class="clean-table">
          <thead>
            <tr>
              <th>Santri</th>
              <th>Kelas</th>
              <th>Nilai Tahsin</th>
              <th>Nilai Tahfiz</th>
            </tr>
          </thead>
          <tbody>
            {#each overlapStudents as s (s.siswa_id)}
              <tr class="clickable" onclick={() => onOpenOAA(s.siswa_id)}>
                <td><strong>{s.nama}</strong></td>
                <td>{s.kelas_label}</td>
                <td class="num">Jilid {s.tahsin_jilid} • <strong>{fmt(s.tahsin_nilai, 1)}</strong> ({s.tahsin_predikat})</td>
                <td class="num">{s.tahfiz_materi} surah • <strong>{fmt(s.tahfiz_nilai, 1)}</strong> ({s.tahfiz_predikat})</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
{/if}

<style>
  .readiness-banner {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
    border-radius: 14px;
    padding: 1rem 1.2rem;
    margin-bottom: 1rem;
    border: 1px solid #e2e8f0;
    background: #ffffff;
  }
  .readiness-banner.state-perfect {
    background: #ecfdf5;
    border-color: #a7f3d0;
    color: #064e3b;
  }
  .readiness-banner.state-overlap {
    background: #f0fdfa;
    border-color: #99f6e4;
    color: #134e4a;
  }
  .readiness-banner.state-incomplete {
    background: #fffbeb;
    border-color: #fde68a;
    color: #78350f;
  }
  .readiness-left {
    display: flex;
    align-items: flex-start;
    gap: 0.75rem;
    flex: 1;
    min-width: 260px;
  }
  .readiness-icon {
    margin-top: 0.15rem;
    flex-shrink: 0;
  }
  .readiness-kicker {
    font-size: 0.7rem;
    font-weight: 700;
    letter-spacing: 0.04em;
    opacity: 0.85;
  }
  .readiness-banner h3 {
    margin: 0.15rem 0 0.2rem;
    font-size: 1.05rem;
  }
  .readiness-banner p {
    margin: 0;
    font-size: 0.82rem;
    opacity: 0.9;
    line-height: 1.45;
  }
  .readiness-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .btn-track {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    border-radius: 8px;
    padding: 0.45rem 0.8rem;
    font-size: 0.8rem;
    font-weight: 600;
    cursor: pointer;
    border: 1px solid #cbd5e1;
    background: #ffffff;
  }
  .btn-track.tahsin { color: #0f766e; border-color: #99f6e4; }
  .btn-track.tahsin:hover { background: #f0fdfa; }
  .btn-track.tahfiz { color: #b45309; border-color: #fde68a; }
  .btn-track.tahfiz:hover { background: #fffbeb; }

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
    gap: 0.4rem;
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
  .kpi-val.danger { color: #be123c; }
  .kpi-denom { font-size: 0.95rem; font-weight: 600; color: #64748b; }
  .track-split { display: flex; align-items: baseline; gap: 0.35rem; }
  .t-tahsin { color: #0f766e; }
  .t-tahfiz { color: #b45309; }
  .t-sep { color: #cbd5e1; font-size: 1.15rem; }
  .kpi-sub { font-size: 0.76rem; color: #64748b; }

  .pill { font-size: 0.7rem; font-weight: 700; padding: 0.16rem 0.5rem; border-radius: 999px; }
  .pill.success { background: #d1fae5; color: #064e3b; }
  .pill.warn { background: #fef3c7; color: #78350f; }
  .pill.danger { background: #ffe4e6; color: #881337; }
  .pill.info { background: #e0f2fe; color: #0c4a6e; }

  .panel-card {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1rem 1.1rem;
  }
  .panel-classes { margin-bottom: 1rem; }
  .panel-head h4 { margin: 0; font-size: 0.95rem; color: #0f172a; }
  .panel-head p { margin: 0.15rem 0 0.75rem; font-size: 0.78rem; color: #64748b; }
  .row-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: 0.65rem;
  }
  .legend-inline {
    display: flex;
    flex-wrap: wrap;
    gap: 0.65rem;
    font-size: 0.74rem;
    color: #475569;
    font-weight: 600;
  }
  .legend-inline span { display: inline-flex; align-items: center; gap: 0.3rem; }
  .dot { width: 9px; height: 9px; border-radius: 3px; display: inline-block; }

  .class-progress-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 0.75rem;
  }
  .class-prog-card {
    border: 1px solid #e2e8f0;
    background: #f8fafc;
    border-radius: 10px;
    padding: 0.75rem 0.85rem;
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
  }
  .class-prog-card.complete {
    background: #f0fdf4;
    border-color: #bbf7d0;
  }
  .cp-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.5rem;
  }
  .cp-head strong { font-size: 0.92rem; color: #0f172a; }
  .status-chip {
    font-size: 0.71rem;
    font-weight: 700;
    padding: 0.14rem 0.5rem;
    border-radius: 999px;
  }
  .status-chip.perfect { background: #d1fae5; color: #065f46; }
  .status-chip.missing { background: #ffe4e6; color: #9f1239; }
  .status-chip.none { background: #e2e8f0; color: #475569; }

  .stack-track {
    height: 10px;
    border-radius: 999px;
    background: #e2e8f0;
    overflow: hidden;
    display: flex;
  }
  .stack-seg { height: 100%; }
  .stack-seg.tahsin { background: #0f766e; }
  .stack-seg.tahfiz { background: #b45309; }
  .stack-seg.ganda { background: #6d28d9; }

  .cp-meta {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.74rem;
    color: #475569;
    font-variant-numeric: tabular-nums;
  }
  .cp-avg { white-space: nowrap; color: #0f172a; }

  .two-col {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
    gap: 1rem;
    margin-bottom: 1rem;
  }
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

  .unassessed-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .mini-search {
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.35rem 0.65rem;
    font-size: 0.78rem;
    width: 175px;
    color: #0f172a;
  }
  .all-done-box {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1.25rem;
    border-radius: 10px;
    background: #ecfdf5;
    border: 1px solid #a7f3d0;
    color: #065f46;
  }
  .all-done-box strong { display: block; font-size: 0.9rem; }
  .all-done-box p { margin: 0.15rem 0 0; font-size: 0.8rem; }

  .overlap-card {
    border-color: #ddd6fe;
    background: #faf5ff;
  }
  .table-wrap { overflow-x: auto; max-height: 360px; }
  .clean-table { width: 100%; border-collapse: collapse; font-size: 0.82rem; }
  .clean-table th { text-align: left; padding: 0.5rem 0.6rem; border-bottom: 1px solid #e2e8f0; color: #64748b; font-size: 0.75rem; }
  .clean-table td { padding: 0.55rem 0.6rem; border-bottom: 1px solid #f1f5f9; }
  .clean-table tr.clickable { cursor: pointer; }
  .clean-table tr.clickable:hover { background: #f8fafc; }
  .clean-table td small { display: block; color: #64748b; font-size: 0.72rem; }
  .clean-table td.num { font-variant-numeric: tabular-nums; }
  .draft-chip {
    display: inline-block;
    font-size: 0.72rem;
    font-weight: 600;
    padding: 0.16rem 0.5rem;
    border-radius: 999px;
    background: #f1f5f9;
    color: #475569;
  }
  .empty-cell, .empty-inline, .tab-state { text-align: center; padding: 2rem 1rem; color: #64748b; }
  .tab-error { background: #fff1f2; color: #9f1239; padding: 1.25rem; border-radius: 12px; text-align: center; }
  .btn-retry { margin-top: 0.5rem; border: 1px solid #fecdd3; background: #ffffff; color: #9f1239; padding: 0.4rem 0.85rem; border-radius: 8px; cursor: pointer; font-weight: 600; }
</style>
