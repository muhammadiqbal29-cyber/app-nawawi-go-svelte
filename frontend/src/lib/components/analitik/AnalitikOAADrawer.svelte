<script>
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { extractApiError } from '$lib/diniyahAnalitik.js';
  import { isPlaceholderNis } from '$lib/components/rapor/raporUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let {
    open = false,
    onClose = () => {},
    sekolahId = null,
    tahunAjaranId = null,
    semesterId = null,
    kelasId = 0,
    rombel = '',
    initialSiswaId = null
  } = $props();

  let searchQuery = $state('');
  let studentOptions = $state([]);
  let loadingList = $state(false);
  let selectedSiswaId = $state(null);
  let profile = $state(null);
  let loadingProfile = $state(false);
  let errorMsg = $state('');

  // Opsional AI Diniyah di dalam drawer (dipicu manual saja)
  let aiLoading = $state(false);
  let aiHtml = $state('');
  let aiError = $state('');

  let listToken = 0;
  let profileToken = 0;
  let aiToken = 0;

  $effect(() => {
    if (!open || !sekolahId) return;
    if (initialSiswaId && initialSiswaId !== selectedSiswaId) {
      selectedSiswaId = initialSiswaId;
      loadProfile(initialSiswaId);
    } else if (!selectedSiswaId && studentOptions.length === 0) {
      loadStudentList('');
    }
  });

  $effect(() => {
    if (!open || !sekolahId) return;
    void kelasId;
    void rombel;
    loadStudentList(searchQuery);
  });

  async function loadStudentList(q = '') {
    const reqToken = ++listToken;
    loadingList = true;
    try {
      const params = new SvelteURLSearchParams();
      if (tahunAjaranId) params.set('tahun_ajaran_id', String(tahunAjaranId));
      if (semesterId) params.set('semester_id', String(semesterId));
      if (kelasId > 0) params.set('kelas_id', String(kelasId));
      if (rombel) params.set('rombel', rombel);
      if (q.trim()) params.set('q', q.trim());
      params.set('limit', '35');

      const res = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/analitik/oaa-siswa?${params.toString()}`, {
        credentials: 'include'
      });
      if (!res.ok) return;
      const data = await res.json();
      if (reqToken !== listToken) return;
      studentOptions = Array.isArray(data?.students) ? data.students : [];
      if (!selectedSiswaId && studentOptions.length > 0 && !initialSiswaId) {
        selectedSiswaId = studentOptions[0].siswa_id;
        loadProfile(studentOptions[0].siswa_id);
      }
    } catch {
      // Abaikan gangguan daftar pencarian sementara
    } finally {
      if (reqToken === listToken) loadingList = false;
    }
  }

  async function loadProfile(siswaId) {
    if (!siswaId || !sekolahId) return;
    const reqToken = ++profileToken;
    aiToken++;
    loadingProfile = true;
    errorMsg = '';
    aiHtml = '';
    aiError = '';

    try {
      const params = new SvelteURLSearchParams();
      if (tahunAjaranId) params.set('tahun_ajaran_id', String(tahunAjaranId));
      if (semesterId) params.set('semester_id', String(semesterId));

      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${sekolahId}/analitik/oaa-siswa/${siswaId}?${params.toString()}`,
        { credentials: 'include' }
      );
      if (!res.ok) {
        throw new Error(await extractApiError(res, 'Profil siswa belum dapat dimuat saat ini.'));
      }
      const data = await res.json();
      if (reqToken !== profileToken) return;
      profile = data;
    } catch (err) {
      if (reqToken === profileToken) {
        errorMsg = err?.message || 'Profil siswa belum dapat dimuat.';
      }
    } finally {
      if (reqToken === profileToken) loadingProfile = false;
    }
  }

  async function runOptionalAiDiniyah() {
    if (!selectedSiswaId || !sekolahId) return;
    const reqToken = ++aiToken;
    aiLoading = true;
    aiError = '';
    aiHtml = '';
    try {
      const params = new SvelteURLSearchParams();
      if (tahunAjaranId) params.set('tahun_ajaran_id', String(tahunAjaranId));
      if (semesterId) params.set('semester_id', String(semesterId));
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${sekolahId}/siswa/${selectedSiswaId}/analitik-diniyah?${params.toString()}`,
        { credentials: 'include' }
      );
      if (!res.ok) {
        throw new Error(
          await extractApiError(res, 'Ringkasan AI belum dapat dimuat saat ini. Grafik dan nilai tetap tersedia normal.')
        );
      }
      const data = await res.json();
      if (reqToken !== aiToken) return;
      aiHtml = data?.ai_html || '';
    } catch (err) {
      if (reqToken === aiToken) {
        aiError = err?.message || 'Ringkasan AI belum tersedia saat ini.';
      }
    } finally {
      if (reqToken === aiToken) aiLoading = false;
    }
  }

  function sanitizeAiHtml(raw) {
    if (!raw || typeof raw !== 'string') return '';
    if (typeof window === 'undefined' || typeof DOMParser === 'undefined') return '';
    const allowedTags = new Set(['LI', 'STRONG', 'B', 'EM', 'I', 'BR', 'P']);
    const doc = new DOMParser().parseFromString(raw, 'text/html');
    const clean = (node) => {
      if (node.nodeType === Node.TEXT_NODE) return doc.createTextNode(node.textContent || '');
      if (node.nodeType !== Node.ELEMENT_NODE) return doc.createDocumentFragment();
      const tag = node.tagName.toUpperCase();
      const frag = doc.createDocumentFragment();
      if (allowedTags.has(tag)) {
        const el = doc.createElement(tag.toLowerCase());
        for (const ch of Array.from(node.childNodes)) el.appendChild(clean(ch));
        frag.appendChild(el);
        return frag;
      }
      for (const ch of Array.from(node.childNodes)) frag.appendChild(clean(ch));
      return frag;
    };
    const root = doc.createElement('div');
    for (const ch of Array.from(doc.body.childNodes)) root.appendChild(clean(ch));
    return root.innerHTML;
  }

  // Hitung titik SVG radar (mendukung 3 atau 4 sumbu, serta fallback bar bila < 3 sumbu).
  let radarGeometry = $derived.by(() => {
    const axes = Array.isArray(profile?.axes) ? profile.axes : [];
    if (axes.length < 3) return null;
    const cx = 140;
    const cy = 120;
    const radius = 82;
    const count = axes.length;
    const points = axes.map((ax, idx) => {
      const angle = -Math.PI / 2 + (idx * 2 * Math.PI) / count;
      const ratio = Math.min(100, Math.max(0, Number(ax.score) || 0)) / 100;
      const px = cx + Math.cos(angle) * radius * ratio;
      const py = cy + Math.sin(angle) * radius * ratio;
      const axX = cx + Math.cos(angle) * radius;
      const axY = cy + Math.sin(angle) * radius;
      const lblX = cx + Math.cos(angle) * (radius + 22);
      const lblY = cy + Math.sin(angle) * (radius + 16);
      return { ...ax, px, py, axX, axY, lblX, lblY };
    });

    const ringPolygon = (scale) =>
      axes
        .map((_, idx) => {
          const angle = -Math.PI / 2 + (idx * 2 * Math.PI) / count;
          return `${(cx + Math.cos(angle) * radius * scale).toFixed(1)},${(cy + Math.sin(angle) * radius * scale).toFixed(1)}`;
        })
        .join(' ');

    return {
      cx,
      cy,
      points,
      polygonStr: points.map((p) => `${p.px.toFixed(1)},${p.py.toFixed(1)}`).join(' '),
      outerRing: ringPolygon(1),
      midRing: ringPolygon(0.6),
      innerRing: ringPolygon(0.3)
    };
  });

  function formatNum(val, digits = 1) {
    return Number(val || 0).toLocaleString('id-ID', {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits
    });
  }

  function selectStudent(id) {
    selectedSiswaId = id;
    loadProfile(id);
  }
</script>

{#if open}
  <div class="oaa-backdrop" role="dialog" aria-modal="true" aria-label="Profil Holistik OAA Siswa">
    <button
      type="button"
      class="oaa-backdrop-hit"
      onclick={onClose}
      aria-label="Tutup latar belakang panel"
    ></button>
    <aside class="oaa-drawer">
      <div class="oaa-head">
        <div>
          <span class="oaa-eyebrow">PROFIL HOLISTIK "OAA" SANTRI (TANPA AI)</span>
          <h3>Kartu Profil Lintas Pilar</h3>
        </div>
        <button type="button" class="oaa-close" onclick={onClose} aria-label="Tutup panel">
          <Icon name="x" size={18} />
        </button>
      </div>

      <div class="oaa-picker">
        <div class="oaa-search-wrap">
          <Icon name="search" size={15} />
          <input
            type="text"
            bind:value={searchQuery}
            placeholder="Cari nama atau NIS santri..."
            oninput={() => loadStudentList(searchQuery)}
          />
          {#if loadingList}
            <span class="mini-spin"><Icon name="loader" size={14} /></span>
          {/if}
        </div>
        {#if studentOptions.length > 0}
          <select
            class="oaa-select"
            aria-label="Pilih santri"
            value={selectedSiswaId || ''}
            onchange={(e) => selectStudent(Number(e.currentTarget.value))}
          >
            {#each studentOptions as opt (opt.siswa_id)}
              <option value={opt.siswa_id}>{opt.nama} — {opt.kelas_label}</option>
            {/each}
          </select>
        {/if}
      </div>

      <div class="oaa-body">
        {#if loadingProfile}
          <div class="oaa-state">
            <Icon name="loader" size={24} class="spin" />
            <p>Menyusun profil lintas pilar...</p>
          </div>
        {:else if errorMsg}
          <div class="oaa-error">{errorMsg}</div>
        {:else if profile}
          <div class="oaa-hero">
            <div>
              <div class="oaa-name">{profile.siswa?.nama}</div>
              <div class="oaa-meta">
                {profile.siswa?.kelas_label} • Jenjang {profile.siswa?.jenjang}
                {#if profile.siswa?.nis && !isPlaceholderNis(profile.siswa.nis)}
                  • NIS {profile.siswa.nis}
                {/if}
              </div>
              <span class="oaa-predikat">{profile.predikat_oaa}</span>
            </div>
            <div class="oaa-index-box">
              <span>Indeks OAA</span>
              <strong>{formatNum(profile.indeks_oaa, 1)}</strong>
            </div>
          </div>

          <div class="oaa-card">
            <div class="oaa-card-title">Peta Keseimbangan Pilar Aktif</div>
            {#if radarGeometry}
              <svg viewBox="0 0 280 245" class="oaa-radar-svg" aria-label="Grafik Radar OAA">
                <polygon points={radarGeometry.outerRing} fill="none" stroke="#CBD5E1" stroke-width="1" />
                <polygon points={radarGeometry.midRing} fill="none" stroke="#E2E8F0" stroke-width="1" />
                <polygon points={radarGeometry.innerRing} fill="none" stroke="#E2E8F0" stroke-width="1" />
                {#each radarGeometry.points as p (p.key)}
                  <line x1={radarGeometry.cx} y1={radarGeometry.cy} x2={p.axX} y2={p.axY} stroke="#E2E8F0" stroke-width="1" />
                {/each}
                <polygon
                  points={radarGeometry.polygonStr}
                  fill="rgba(15, 118, 110, 0.22)"
                  stroke="#0F766E"
                  stroke-width="2.5"
                />
                {#each radarGeometry.points as p (p.key)}
                  <circle cx={p.px} cy={p.py} r="4.5" fill="#0F766E" stroke="#FFFFFF" stroke-width="1.5" />
                  <text
                    x={p.lblX}
                    y={p.lblY}
                    text-anchor="middle"
                    dominant-baseline="middle"
                    font-size="11"
                    font-weight="600"
                    fill="#1E293B"
                  >
                    {p.label} ({p.available ? formatNum(p.score, 0) : '-'})
                  </text>
                {/each}
              </svg>
            {:else}
              <div class="oaa-axis-bars">
                {#each profile.axes || [] as ax (ax.key)}
                  <div class="axis-bar-item">
                    <div class="axis-bar-top">
                      <span>{ax.label}</span>
                      <strong>{ax.available ? formatNum(ax.score, 1) : 'Belum ada data'}</strong>
                    </div>
                    <div class="axis-track">
                      <div class="axis-fill" style="width: {ax.available ? Math.min(100, ax.score) : 0}%"></div>
                    </div>
                    <small>{ax.subtitle}</small>
                  </div>
                {/each}
              </div>
            {/if}
          </div>

          <div class="oaa-card">
            <div class="oaa-card-title">Ringkasan Lintas Pilar (Tanpa AI)</div>
            {#if profile.ringkasan && profile.ringkasan.length > 0}
              <ul class="oaa-notes">
                {#each profile.ringkasan as note, idx (`note-${idx}`)}
                  <li>{note}</li>
                {/each}
              </ul>
            {:else}
              <p class="oaa-muted">Belum ada catatan lintas pilar yang terisi di semester aktif.</p>
            {/if}
            <div class="oaa-rekom">{profile.rekomendasi}</div>
          </div>

          {#if profile.detail?.alquran}
            {@const aq = profile.detail.alquran}
            <div class="oaa-card">
              <div class="oaa-card-title">Rincian Al-Qur'an</div>
              <div class="oaa-kv-grid">
                <div><span>Tahfiz Semester</span><strong>{aq.tahfiz_nilai > 0 ? `${formatNum(aq.tahfiz_nilai, 1)} (${aq.tahfiz_surah} materi)` : '-'}</strong></div>
                <div><span>Tahsin</span><strong>{aq.tahsin_jilid > 0 ? `Jilid ${aq.tahsin_jilid}: ${aq.tahsin_nilai_asli}/${aq.tahsin_skala_maks} (${aq.tahsin_predikat})` : '-'}</strong></div>
                <div><span>Sambung Ayat</span><strong>{aq.sambung_ayat > 0 ? formatNum(aq.sambung_ayat, 1) : '-'}</strong></div>
                <div><span>Tasmi'</span><strong>{aq.tasmi_nilai > 0 ? formatNum(aq.tasmi_nilai, 1) : '-'}</strong></div>
              </div>
            </div>
          {/if}

          {#if profile.detail?.diniyah}
            {@const dn = profile.detail.diniyah}
            <div class="oaa-card">
              <div class="oaa-card-head">
                <div class="oaa-card-title">Rincian Diniyah ({dn.jumlah_mapel} Mapel)</div>
                <button
                  type="button"
                  class="oaa-ai-btn"
                  onclick={runOptionalAiDiniyah}
                  disabled={aiLoading || dn.jumlah_mapel === 0}
                >
                  <Icon name="sparkles" size={14} />
                  {aiLoading ? 'Menganalisis...' : 'Analisis AI Diniyah'}
                </button>
              </div>
              {#if aiError}
                <div class="oaa-ai-err">{aiError}</div>
              {/if}
              {#if aiHtml}
                <ul class="oaa-ai-list">
                  <!-- eslint-disable-next-line svelte/no-at-html-tags -->
                  {@html sanitizeAiHtml(aiHtml)}
                </ul>
              {/if}
              {#if dn.daftar_mapel && dn.daftar_mapel.length > 0}
                <div class="oaa-mini-table">
                  {#each dn.daftar_mapel.slice(0, 6) as m (m.mapel)}
                    <div class="oaa-mini-row">
                      <span>{m.mapel}</span>
                      <span class="oaa-mini-meta">UH {formatNum(m.rata_uh, 0)} • PTS {m.na_pts} • PAS {m.pas}</span>
                      <strong class:weak={m.nilai_rapor < 65}>{formatNum(m.nilai_rapor, 1)}</strong>
                    </div>
                  {/each}
                </div>
              {:else}
                <p class="oaa-muted">Belum ada nilai Diniyah pada semester ini.</p>
              {/if}
            </div>
          {/if}

          {#if profile.detail?.disiplin}
            {@const ds = profile.detail.disiplin}
            <div class="oaa-card">
              <div class="oaa-card-title">Adab &amp; Kedisiplinan</div>
              <div class="oaa-kv-grid">
                <div><span>Rata-rata Adab</span><strong>{profile.detail?.adab?.jumlah_indikator ? formatNum(profile.detail.adab.rata_poin, 1) : '-'}</strong></div>
                <div><span>Skor Disiplin</span><strong>{formatNum(ds.skor_disiplin, 0)} / 100</strong></div>
                <div><span>Pelanggaran</span><strong>{ds.pelanggaran_count} kasus</strong></div>
                <div><span>Iqob / Pemutihan</span><strong>{ds.iqob_count} iqob / {ds.pemutihan_count} pemutihan</strong></div>
              </div>
            </div>
          {/if}
        {/if}
      </div>
    </aside>
  </div>
{/if}

<style>
  .oaa-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.45);
    backdrop-filter: blur(2px);
    z-index: 900;
    display: flex;
    justify-content: flex-end;
  }
  .oaa-backdrop-hit {
    position: absolute;
    inset: 0;
    border: none;
    background: transparent;
    cursor: default;
  }
  .oaa-drawer {
    position: relative;
    z-index: 1;
    width: min(500px, 100vw);
    height: 100%;
    background: #ffffff;
    display: flex;
    flex-direction: column;
    box-shadow: -8px 0 30px rgba(15, 23, 42, 0.16);
  }
  .oaa-head {
    padding: 1rem 1.25rem;
    border-bottom: 1px solid #e2e8f0;
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
  }
  .oaa-eyebrow {
    font-size: 0.7rem;
    font-weight: 700;
    letter-spacing: 0.05em;
    color: #0f766e;
  }
  .oaa-head h3 {
    margin: 0.15rem 0 0;
    font-size: 1.1rem;
    color: #0f172a;
  }
  .oaa-close {
    border: 1px solid #e2e8f0;
    background: #f8fafc;
    color: #334155;
    border-radius: 8px;
    width: 34px;
    height: 34px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }
  .oaa-picker {
    padding: 0.75rem 1.25rem;
    background: #f8fafc;
    border-bottom: 1px solid #e2e8f0;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .oaa-search-wrap {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    background: #ffffff;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.4rem 0.7rem;
    color: #64748b;
  }
  .oaa-search-wrap input {
    border: none;
    outline: none;
    flex: 1;
    font-size: 0.875rem;
    color: #0f172a;
  }
  .oaa-select {
    width: 100%;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.45rem 0.65rem;
    font-size: 0.85rem;
    background: #ffffff;
    color: #0f172a;
  }
  .oaa-body {
    flex: 1;
    overflow-y: auto;
    padding: 1rem 1.25rem 2rem;
    display: flex;
    flex-direction: column;
    gap: 0.9rem;
  }
  .oaa-hero {
    background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
    color: #f8fafc;
    border-radius: 12px;
    padding: 1rem 1.1rem;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
  }
  .oaa-name {
    font-size: 1.05rem;
    font-weight: 700;
  }
  .oaa-meta {
    font-size: 0.8rem;
    color: #cbd5e1;
    margin: 0.2rem 0 0.45rem;
  }
  .oaa-predikat {
    display: inline-block;
    font-size: 0.72rem;
    font-weight: 600;
    padding: 0.2rem 0.55rem;
    border-radius: 999px;
    background: rgba(94, 234, 212, 0.16);
    color: #5eead4;
  }
  .oaa-index-box {
    text-align: right;
    background: rgba(255, 255, 255, 0.08);
    padding: 0.55rem 0.8rem;
    border-radius: 10px;
    flex-shrink: 0;
  }
  .oaa-index-box span {
    display: block;
    font-size: 0.7rem;
    color: #cbd5e1;
  }
  .oaa-index-box strong {
    font-size: 1.45rem;
    font-variant-numeric: tabular-nums;
  }
  .oaa-card {
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 0.9rem 1rem;
    background: #ffffff;
  }
  .oaa-card-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 0.6rem;
  }
  .oaa-card-title {
    font-size: 0.88rem;
    font-weight: 700;
    color: #0f172a;
    margin-bottom: 0.6rem;
  }
  .oaa-card-head .oaa-card-title {
    margin-bottom: 0;
  }
  .oaa-radar-svg {
    width: 100%;
    max-width: 300px;
    margin: 0 auto;
    display: block;
  }
  .oaa-axis-bars {
    display: flex;
    flex-direction: column;
    gap: 0.65rem;
  }
  .axis-bar-top {
    display: flex;
    justify-content: space-between;
    font-size: 0.83rem;
  }
  .axis-track {
    height: 8px;
    border-radius: 999px;
    background: #f1f5f9;
    overflow: hidden;
    margin: 0.25rem 0;
  }
  .axis-fill {
    height: 100%;
    background: #0f766e;
    border-radius: 999px;
  }
  .axis-bar-item small {
    color: #64748b;
    font-size: 0.75rem;
  }
  .oaa-notes {
    margin: 0 0 0.7rem;
    padding-left: 1.1rem;
    font-size: 0.83rem;
    color: #334155;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }
  .oaa-rekom {
    background: #f0fdfa;
    border-left: 3px solid #0f766e;
    padding: 0.6rem 0.75rem;
    border-radius: 6px;
    font-size: 0.82rem;
    color: #134e4a;
  }
  .oaa-kv-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.6rem;
  }
  .oaa-kv-grid > div {
    background: #f8fafc;
    border-radius: 8px;
    padding: 0.55rem 0.7rem;
  }
  .oaa-kv-grid span {
    display: block;
    font-size: 0.72rem;
    color: #64748b;
  }
  .oaa-kv-grid strong {
    font-size: 0.85rem;
    color: #0f172a;
    font-variant-numeric: tabular-nums;
  }
  .oaa-mini-table {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
  }
  .oaa-mini-row {
    display: grid;
    grid-template-columns: 1fr auto auto;
    gap: 0.6rem;
    align-items: center;
    font-size: 0.82rem;
    padding: 0.35rem 0;
    border-bottom: 1px dashed #e2e8f0;
  }
  .oaa-mini-row:last-child {
    border-bottom: none;
  }
  .oaa-mini-meta {
    color: #64748b;
    font-size: 0.74rem;
    font-variant-numeric: tabular-nums;
  }
  .oaa-mini-row strong {
    font-variant-numeric: tabular-nums;
    color: #047857;
  }
  .oaa-mini-row strong.weak {
    color: #be123c;
  }
  .oaa-ai-btn {
    border: 1px solid #c7d2fe;
    background: #eef2ff;
    color: #3730a3;
    border-radius: 8px;
    padding: 0.35rem 0.65rem;
    font-size: 0.76rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    cursor: pointer;
  }
  .oaa-ai-btn:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  .oaa-ai-list {
    margin: 0.5rem 0 0.75rem;
    padding-left: 1.1rem;
    font-size: 0.81rem;
    color: #1e293b;
    background: #f8fafc;
    border-radius: 8px;
    padding: 0.7rem 0.9rem 0.7rem 1.5rem;
  }
  .oaa-ai-err {
    margin: 0.5rem 0;
    padding: 0.55rem 0.75rem;
    border-radius: 8px;
    background: #fff1f2;
    color: #9f1239;
    font-size: 0.8rem;
  }
  .oaa-state,
  .oaa-error,
  .oaa-muted {
    font-size: 0.85rem;
    color: #64748b;
    text-align: center;
    padding: 1rem;
  }
  .oaa-error {
    background: #fff1f2;
    color: #9f1239;
    border-radius: 8px;
  }
  :global(.spin) {
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
