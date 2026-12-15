<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import AnalitikClassComparisonCard from './AnalitikClassComparisonCard.svelte';

  let {
    data = null,
    loading = false,
    error = '',
    jenjangLabel = '',
    onOpenOAA = () => {},
    onRetry = () => {}
  } = $props();

  function fmt(val, digits = 1) {
    return Number(val || 0).toLocaleString('id-ID', {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits
    });
  }

  function barColorClass(val) {
    if (val >= 92) return 'tier-high';
    if (val >= 85) return 'tier-good';
    if (val >= 75) return 'tier-warn';
    return 'tier-low';
  }

  let topViolMax = $derived(
    Math.max(1, ...(data?.top_violations || []).map((v) => Number(v.count) || 0))
  );
  let topIqobMax = $derived(
    Math.max(1, ...(data?.top_iqobs || []).map((q) => Number(q.count) || 0))
  );
</script>

{#if loading && !data}
  <div class="tab-state"><Icon name="loader" size={24} class="spin" /> Memuat analitik Keseharian...</div>
{:else if error}
  <div class="tab-error">
    <p>{error}</p>
    <button type="button" class="btn-retry" onclick={onRetry}>Coba Muat Ulang</button>
  </div>
{:else if !data}
  <div class="tab-state">Belum ada data Keseharian yang dimuat.</div>
{:else}
  <div class="kpi-grid">
    <div class="kpi-card">
      <div class="kpi-top">
        <span>Adab Tertinggi</span>
        <span class="pill keseharian">{jenjangLabel || 'Adab'}</span>
      </div>
      <div class="kpi-val success">
        {data.kpi.adab_tertinggi ? fmt(data.kpi.adab_tertinggi.avg_poin, 1) : '-'}
      </div>
      <div class="kpi-sub">
        {data.kpi.adab_tertinggi ? data.kpi.adab_tertinggi.nama : 'Belum ada sesi adab'}
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Adab Terlemah</span>
        <span class="pill warn">Fokus</span>
      </div>
      <div class="kpi-val warn">
        {data.kpi.adab_terlemah ? fmt(data.kpi.adab_terlemah.avg_poin, 1) : '-'}
      </div>
      <div class="kpi-sub">
        {data.kpi.adab_terlemah ? data.kpi.adab_terlemah.nama : 'Belum ada sesi adab'}
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Pelanggaran &amp; Iqob</span>
        <span class="pill info">{data.kpi.total_iqob} Iqob</span>
      </div>
      <div class="kpi-val danger">{data.kpi.total_pelanggaran} kasus</div>
      <div class="kpi-sub">
        {data.kpi.total_iqob} pelaksanaan iqob tercatat
      </div>
    </div>

    <div class="kpi-card">
      <div class="kpi-top">
        <span>Pemutihan Disiplin</span>
        <span class="pill success">Tebusan</span>
      </div>
      <div class="kpi-val success">{data.kpi.total_pemutihan} kali</div>
      <div class="kpi-sub">Catatan pemutihan kedisiplinan santri</div>
    </div>
  </div>

  <div class="two-col">
    <div class="panel-card">
      <div class="panel-head">
        <div>
          <h4>{data.kpi.jumlah_indikator_aktif} Indikator Keseharian (Skala 0–100)</h4>
          <p>Rata-rata poin akhir santri aktif per indikator pembiasaan adab</p>
        </div>
      </div>

      <div class="ind-bars">
        {#each data.indikator_bars || [] as ind (ind.id)}
          <div class="ind-item">
            <div class="ind-top">
              <span class:low-lbl={ind.sample_count > 0 && ind.avg_poin < 80}>{ind.nama}</span>
              <strong class="num">{ind.sample_count > 0 ? fmt(ind.avg_poin, 1) : '-'}</strong>
            </div>
            <div class="track">
              <div
                class="fill {ind.sample_count > 0 ? barColorClass(ind.avg_poin) : 'tier-none'}"
                style="width: {ind.sample_count > 0 ? Math.min(100, Math.max(4, ind.avg_poin)) : 0}%"
              ></div>
            </div>
          </div>
        {:else}
          <p class="empty-inline">Belum ada indikator keseharian aktif.</p>
        {/each}
      </div>
    </div>

    <div class="panel-card">
      <div class="panel-head">
        <div>
          <h4>Pelanggaran (Merah) vs Iqob (Teal)</h4>
          <p>Proporsi jenis kasus kedisiplinan paling sering terjadi</p>
        </div>
      </div>

      <div class="split-section">
        <div class="sub-hdr">Top Pelanggaran Tercatat</div>
        {#each data.top_violations || [] as v (v.nama)}
          <div class="case-row">
            <div class="ind-top">
              <span>{v.nama}</span>
              <strong class="num danger-txt">{v.count} kasus</strong>
            </div>
            <div class="track">
              <div class="fill tier-low" style="width: {Math.round((v.count / topViolMax) * 100)}%"></div>
            </div>
          </div>
        {:else}
          <p class="empty-inline">Nihil catatan pelanggaran pada filter ini.</p>
        {/each}
      </div>

      <div class="split-section divider-top">
        <div class="sub-hdr">Top Pelaksanaan Iqob (Non-Pemutihan)</div>
        {#each data.top_iqobs || [] as q (q.nama)}
          <div class="case-row">
            <div class="ind-top">
              <span>{q.nama}</span>
              <strong class="num teal-txt">{q.count} kali</strong>
            </div>
            <div class="track">
              <div class="fill tier-teal" style="width: {Math.round((q.count / topIqobMax) * 100)}%"></div>
            </div>
          </div>
        {:else}
          <p class="empty-inline">Belum ada catatan iqob pada filter ini.</p>
        {/each}
      </div>
    </div>
  </div>

  <AnalitikClassComparisonCard
    title="Perbandingan Adab &amp; Jumlah Pelanggaran Antar Kelas"
    subtitle="Membandingkan rata-rata pembiasaan adab serta jumlah kasus pelanggaran dan iqob di tiap kelas"
    items={data.class_bars || []}
    mode="keseharian"
  />

  <div class="panel-card">
    <div class="panel-head">
      <div>
        <h4>Santri Prioritas Pembinaan Keseharian</h4>
        <p>Diurutkan berdasarkan jumlah pelanggaran terbanyak — klik baris untuk membuka Profil OAA</p>
      </div>
    </div>
    <div class="table-wrap">
      <table class="clean-table">
        <thead>
          <tr>
            <th>Santri</th>
            <th>Kelas</th>
            <th>Rata-rata Adab</th>
            <th>Jumlah Pelanggaran</th>
            <th>Iqob</th>
            <th>Pemutihan</th>
          </tr>
        </thead>
        <tbody>
          {#each data.priority_students || [] as s (s.siswa_id)}
            <tr class="clickable" onclick={() => onOpenOAA(s.siswa_id)}>
              <td><strong>{s.nama}</strong></td>
              <td>{s.kelas_label}</td>
              <td class="num">{s.avg_adab > 0 ? fmt(s.avg_adab, 1) : '-'}</td>
              <td>
                <span class="sisa-badge" class:danger={s.pelanggaran_count > 0}>
                  {s.pelanggaran_count} kasus
                </span>
              </td>
              <td class="num">{s.iqob_count ?? 0} kali</td>
              <td class="num">{s.pemutihan_count ?? 0} kali</td>
            </tr>
          {:else}
            <tr>
              <td colspan="6" class="empty-cell">Belum ada data pembinaan keseharian di filter ini.</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
{/if}

<style>
  .kpi-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 0.85rem; margin-bottom: 1rem; }
  .kpi-card { background: #ffffff; border: 1px solid #e2e8f0; border-radius: 12px; padding: 0.95rem 1.05rem; }
  .kpi-top { display: flex; justify-content: space-between; align-items: center; font-size: 0.78rem; color: #64748b; font-weight: 600; }
  .kpi-val { font-size: 1.5rem; font-weight: 700; color: #0f172a; margin: 0.3rem 0 0.15rem; font-variant-numeric: tabular-nums; }
  .kpi-val.success { color: #047857; }
  .kpi-val.warn { color: #b45309; }
  .kpi-val.danger { color: #be123c; }
  .kpi-sub { font-size: 0.76rem; color: #64748b; }
  .pill { font-size: 0.7rem; font-weight: 700; padding: 0.16rem 0.5rem; border-radius: 999px; }
  .pill.keseharian { background: #ede9fe; color: #4c1d95; }
  .pill.warn { background: #fef3c7; color: #78350f; }
  .pill.info { background: #e0f2fe; color: #0c4a6e; }
  .pill.success { background: #d1fae5; color: #064e3b; }

  .two-col { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1rem; margin-bottom: 1rem; }
  .panel-card { background: #ffffff; border: 1px solid #e2e8f0; border-radius: 12px; padding: 1rem 1.1rem; }
  .panel-head h4 { margin: 0; font-size: 0.95rem; color: #0f172a; }
  .panel-head p { margin: 0.15rem 0 0.75rem; font-size: 0.78rem; color: #64748b; }

  .ind-bars { display: flex; flex-direction: column; gap: 0.55rem; }
  .ind-top { display: flex; justify-content: space-between; gap: 0.5rem; font-size: 0.8rem; margin-bottom: 0.2rem; }
  .low-lbl { color: #9f1239; font-weight: 600; }
  .num { font-variant-numeric: tabular-nums; }
  .track { height: 9px; border-radius: 999px; background: #f1f5f9; overflow: hidden; }
  .fill { height: 100%; border-radius: 999px; }
  .tier-high { background: #047857; }
  .tier-good { background: #6d28d9; }
  .tier-warn { background: #b45309; }
  .tier-low { background: #be123c; }
  .tier-teal { background: #0f766e; }
  .tier-none { background: #cbd5e1; }

  .split-section { display: flex; flex-direction: column; gap: 0.55rem; }
  .divider-top { margin-top: 1rem; padding-top: 0.9rem; border-top: 1px solid #e2e8f0; }
  .sub-hdr { font-size: 0.76rem; font-weight: 700; color: #475569; text-transform: uppercase; letter-spacing: 0.03em; }
  .danger-txt { color: #be123c; }
  .teal-txt { color: #0f766e; }

  .table-wrap { overflow-x: auto; max-height: 360px; }
  .clean-table { width: 100%; border-collapse: collapse; font-size: 0.82rem; }
  .clean-table th { text-align: left; padding: 0.5rem 0.6rem; border-bottom: 1px solid #e2e8f0; color: #64748b; font-size: 0.75rem; }
  .clean-table td { padding: 0.55rem 0.6rem; border-bottom: 1px solid #f1f5f9; }
  .clean-table tr.clickable { cursor: pointer; }
  .clean-table tr.clickable:hover { background: #f8fafc; }
  .sisa-badge { display: inline-block; padding: 0.16rem 0.55rem; border-radius: 999px; font-weight: 700; background: #d1fae5; color: #064e3b; }
  .sisa-badge.danger { background: #ffe4e6; color: #881337; }
  .empty-inline, .empty-cell, .tab-state { text-align: center; padding: 1.5rem 1rem; color: #64748b; font-size: 0.84rem; }
  .tab-error { background: #fff1f2; color: #9f1239; padding: 1.25rem; border-radius: 12px; text-align: center; }
  .btn-retry { margin-top: 0.5rem; border: 1px solid #fecdd3; background: #ffffff; color: #9f1239; padding: 0.4rem 0.85rem; border-radius: 8px; cursor: pointer; font-weight: 600; }
</style>
