import { isScoreFilled } from './tahfizSyncHelpers.js';

export function toInputValue(value) {
  if (value === null || value === undefined || value === '') return '';
  const n = Number(value);
  return Number.isFinite(n) ? n : '';
}

export function scoreNumber(value) {
  if (value === '' || value === null || value === undefined) return null;
  const n = Number(value);
  return Number.isFinite(n) ? n : null;
}

export function clampDynamicScore(value, min = 0, max = 100) {
  if (value === '' || value === null || value === undefined) return '';
  const n = Number(value);
  if (Number.isNaN(n)) return '';
  const minBound = Number(min ?? 0);
  const maxBound = Number(max ?? 100);
  if (maxBound <= minBound) return Math.max(minBound, n);
  return Math.min(maxBound, Math.max(minBound, n));
}

export function evaluateWeightedItemsClient(items = [], minTotalBobot = 0) {
  let totalPoin = 0;
  let totalMaksPoin = 0;
  let weightedPctSum = 0;
  let totalWeightUsed = 0;
  let hasWeights = false;

  for (const it of items || []) {
    const maks = Number(it?.skorMaks ?? it?.skor_maks ?? 0);
    const bobot = Number(it?.bobotPersen ?? it?.bobot_persen ?? 0);
    if (maks > 0) totalMaksPoin += maks;
    if (bobot > 0) hasWeights = true;
    const val = scoreNumber(it?.skor);
    if (val !== null && maks > 0) {
      totalPoin += val;
      if (bobot > 0) {
        weightedPctSum += (val / maks) * 100 * bobot;
        totalWeightUsed += bobot;
      }
    }
  }

  let exactPct = 0;
  const denomWeight = Math.max(totalWeightUsed, Number(minTotalBobot) || 0);
  if (hasWeights && denomWeight > 0) {
    exactPct = weightedPctSum / denomWeight;
  } else if (totalMaksPoin > 0) {
    exactPct = (totalPoin * 100) / totalMaksPoin;
  }
  const nilaiPersen = Number(exactPct.toFixed(2));
  return { totalPoin, totalMaksPoin, totalWeightUsed, hasWeights, exactPct, nilaiPersen };
}

export function normalizeIndicatorList(list) {
  if (!Array.isArray(list)) return [];
  return list
    .filter((ind) => ind && ind.aktif !== false && ind.kode)
    .slice()
    .sort((a, b) => (Number(a.urutan) || 0) - (Number(b.urutan) || 0) || (Number(a.id) || 0) - (Number(b.id) || 0))
    .map((ind) => ({
      indikatorId: ind.id || ind.indikator_id || null,
      kode: ind.kode,
      nama: ind.nama || ind.kode,
      skorMin: Number(ind.skor_min ?? 0),
      skorMaks: Number(ind.skor_maks ?? 100),
      bobotPersen: Number(ind.bobot_persen ?? 0),
      urutan: Number(ind.urutan ?? 0)
    }));
}

export function extractSnapshotCols(detail) {
  if (!detail || !Array.isArray(detail.skors) || detail.skors.length === 0) return [];
  return detail.skors
    .slice()
    .sort((a, b) => (Number(a.urutan) || 0) - (Number(b.urutan) || 0) || (Number(a.id) || 0) - (Number(b.id) || 0))
    .map((sk) => ({
      indikatorId: sk.indikator_id || null,
      kode: sk.kode_indikator,
      nama: sk.nama_indikator || sk.kode_indikator,
      skorMin: Number(sk.skor_min ?? 0),
      skorMaks: Number(sk.skor_maks ?? 100),
      bobotPersen: Number(sk.bobot_persen ?? 0),
      urutan: Number(sk.urutan ?? 0),
      skor: toInputValue(sk.skor)
    }));
}

export function isSameIndicatorSchema(snapshotCols, activeCols) {
  if (!Array.isArray(snapshotCols) || snapshotCols.length === 0) return false;
  if (!Array.isArray(activeCols) || snapshotCols.length !== activeCols.length) return false;
  return snapshotCols.every((snap, idx) => {
    const cur = activeCols[idx];
    return (
      cur &&
      snap.kode === cur.kode &&
      Number(snap.skorMin) === Number(cur.skorMin) &&
      Number(snap.skorMaks) === Number(cur.skorMaks) &&
      Math.abs((Number(snap.bobotPersen) || 0) - (Number(cur.bobotPersen) || 0)) < 0.01
    );
  });
}

export function buildEmptySurahRow(materi, activeCols = []) {
  const skorsByKode = {};
  for (const col of activeCols) {
    skorsByKode[col.kode] = '';
  }
  return {
    namaMateri: materi.nama_materi,
    juz: materi.juz || 0,
    urutan: materi.urutan || 0,
    skorsByKode,
    snapshotCols: [],
    isHistoricalSnapshot: false,
    dirtyByUser: false,
    saveStatus: ''
  };
}

export function mapDetailToSurahRow(baseRow, detail, activeCols = []) {
  if (!detail) {
    const emptySkors = {};
    for (const col of activeCols) {
      emptySkors[col.kode] = '';
    }
    return {
      ...baseRow,
      skorsByKode: emptySkors,
      snapshotCols: [],
      isHistoricalSnapshot: false,
      dirtyByUser: false,
      saveStatus: ''
    };
  }

  const skorsByKode = {};
  for (const col of activeCols) {
    skorsByKode[col.kode] = '';
  }

  const snapshotCols = extractSnapshotCols(detail);
  if (snapshotCols.length > 0) {
    for (const sc of snapshotCols) {
      skorsByKode[sc.kode] = toInputValue(sc.skor);
    }
  } else {
    const legacyPairs = [
      ['hafalan', detail.skor_hafalan],
      ['kelancaran', detail.skor_kelancaran],
      ['mad', detail.skor_mad],
      ['tajwid', detail.skor_tajwid],
      ['makharijul_huruf', detail.skor_makharijul_huruf]
    ];
    for (const [kode, val] of legacyPairs) {
      const iv = toInputValue(val);
      if (iv !== '') skorsByKode[kode] = iv;
    }
  }

  const hasHistorical = snapshotCols.length > 0 && !isSameIndicatorSchema(snapshotCols, activeCols);
  return {
    ...baseRow,
    skorsByKode,
    snapshotCols,
    isHistoricalSnapshot: hasHistorical,
    dirtyByUser: false,
    saveStatus: ''
  };
}

export function getRowActiveCols(row, activeCols = []) {
  if (row?.isHistoricalSnapshot && !row?.dirtyByUser && Array.isArray(row.snapshotCols) && row.snapshotCols.length > 0) {
    return row.snapshotCols;
  }
  return activeCols;
}

export function getCellBounds(row, activeCol) {
  if (row?.isHistoricalSnapshot && !row?.dirtyByUser && Array.isArray(row.snapshotCols)) {
    const snap = row.snapshotCols.find((s) => s.kode === activeCol.kode);
    if (snap) {
      return { min: snap.skorMin, max: snap.skorMaks, isLockedHistorical: false };
    }
  }
  return { min: activeCol.skorMin, max: activeCol.skorMaks, isLockedHistorical: false };
}

export function evaluateRowMetrics(row, activeCols = []) {
  const cols = getRowActiveCols(row, activeCols);
  if (!cols || cols.length === 0) {
    return { complete: false, anyScore: false, totalPoin: '', totalMaks: 0, nilaiPersen: '', exactPct: 0 };
  }

  const skorsByKode = row?.skorsByKode || {};
  let filled = 0;
  const items = [];

  for (const col of cols) {
    const raw = skorsByKode[col.kode];
    const hasVal = isScoreFilled(raw);
    if (hasVal) filled++;
    items.push({
      skor: hasVal ? Number(raw) : null,
      skorMaks: Number(col.skorMaks ?? col.skor_maks ?? 0),
      bobotPersen: Number(col.bobotPersen ?? col.bobot_persen ?? 0)
    });
  }

  const anyScore = filled > 0;
  const complete = filled === cols.length && cols.length > 0;
  const evalRes = evaluateWeightedItemsClient(items, 0);
  const nilaiPersen = complete && evalRes.totalMaksPoin > 0 ? evalRes.nilaiPersen : '';

  return {
    complete,
    anyScore,
    totalPoin: complete ? evalRes.totalPoin : '',
    totalMaks: evalRes.totalMaksPoin,
    nilaiPersen,
    exactPct: complete ? evalRes.exactPct : 0
  };
}

export function buildDetailSavePayload({
  siswaId,
  mataPelajaran,
  jenisPenilaian,
  tahunAjaranId,
  semesterId,
  tahap,
  row,
  rowIndex,
  activeCols = []
}) {
  const cols = getRowActiveCols(row, activeCols);
  const skorsByKode = row?.skorsByKode || {};
  return {
    siswa_id: Number(siswaId),
    mata_pelajaran: mataPelajaran,
    jenis_penilaian: jenisPenilaian,
    ...(tahunAjaranId ? { tahun_ajaran_id: Number(tahunAjaranId) } : {}),
    ...(semesterId ? { semester_id: Number(semesterId) } : {}),
    ...(tahap != null ? { tahap: Number(tahap) } : {}),
    nama_materi: row.namaMateri,
    juz: Number(row.juz) || 0,
    urutan: Number(row.urutan) || Number(rowIndex) + 1,
    skors: cols.map((col) => ({
      indikator_id: col.indikatorId || col.id || null,
      kode_indikator: col.kode,
      skor: scoreNumber(skorsByKode[col.kode])
    }))
  };
}

export function computeNormalizedHeaderPreview(rows, activeCols = [], useAllRowsAsPembagi = false) {
  let submittedCount = 0;
  let totalPoin = 0;
  let sumExactPct = 0;

  for (const row of rows || []) {
    const ev = evaluateRowMetrics(row, activeCols);
    if (!ev.complete || ev.totalPoin === '' || ev.totalMaks <= 0) continue;
    submittedCount++;
    totalPoin += Number(ev.totalPoin);
    sumExactPct += Number(ev.exactPct ?? ev.nilaiPersen ?? 0);
  }

  if (submittedCount === 0) {
    return { submittedCount: 0, totalPoin: 0, rataRataPoin: '' };
  }

  const pembagi = useAllRowsAsPembagi && rows.length > 0 ? rows.length : submittedCount;
  const rataRataPoin = Number((sumExactPct / Math.max(1, pembagi)).toFixed(2));
  return { submittedCount, totalPoin, rataRataPoin };
}

export function computeTahsinWeightedMetrics(
  indikators = [],
  detailOrScoreMap = {},
  defaultSkorMaks = 100
) {
  const list = Array.isArray(indikators) ? indikators : [];
  const isDetailArray = Array.isArray(detailOrScoreMap);
  const byKode = new Map();
  if (isDetailArray) {
    for (const d of detailOrScoreMap) {
      if (d?.kode) byKode.set(d.kode, d);
    }
  }

  let totalDiisi = 0;
  let activeTotalBobot = 0;
  const items = [];

  for (const ind of list) {
    const det = isDetailArray ? byKode.get(ind.kode) : null;
    const rawVal = isDetailArray ? det?.nilai : detailOrScoreMap?.[ind.kode];
    const hasVal = isScoreFilled(rawVal);
    if (hasVal) totalDiisi++;

    const bobot = Number(det?.bobot_persen > 0 ? det.bobot_persen : ind?.bobot_persen ?? 0);
    if (bobot > 0) activeTotalBobot += bobot;
    const maks = Number(defaultSkorMaks > 0 ? defaultSkorMaks : 100);
    items.push({
      skor: hasVal ? Number(rawVal) : null,
      skorMaks: maks,
      bobotPersen: bobot
    });
  }

  const evalRes = evaluateWeightedItemsClient(items, activeTotalBobot);
  return {
    totalDiisi,
    totalIndikatorJilid: list.length,
    totalPoin: Number(evalRes.totalPoin.toFixed(2)),
    nilaiAkhir: totalDiisi > 0 ? evalRes.nilaiPersen : 0,
    totalBobot: Number(activeTotalBobot.toFixed(2)),
    hasAnyScore: totalDiisi > 0
  };
}

export function clampSambungScore(value) {
  if (value === '' || value === null || value === undefined) return '';
  const n = Number(value);
  if (Number.isNaN(n)) return '';
  if (n < 1) return '';
  if (n > 100) return 100;
  return Math.round(n);
}

export function resolveFallbackIndicators(details = [], sekolahLabel = '') {
  const list = Array.isArray(details) ? details : [];
  for (const d of list) {
    if (Array.isArray(d?.skors) && d.skors.length > 0) {
      return d.skors
        .slice()
        .sort((a, b) => (Number(a.urutan) || 0) - (Number(b.urutan) || 0))
        .map((sk, idx) => ({
          id: sk.indikator_id || null,
          kode: sk.kode_indikator,
          nama: sk.nama_indikator || sk.kode_indikator,
          skor_min: Number(sk.skor_min ?? 0),
          skor_maks: Number(sk.skor_maks ?? 100),
          urutan: Number(sk.urutan ?? idx + 1),
          aktif: true
        }));
    }
  }
  const hasLegacy5 = list.some((d) => d?.skor_hafalan != null || d?.skor_mad != null);
  const labelUpper = String(sekolahLabel || '').toUpperCase();
  const isSd = hasLegacy5 || labelUpper.includes('SD') || labelUpper.includes('MI');
  if (isSd) {
    return [
      { kode: 'hafalan', nama: 'Hafalan', skor_min: 0, skor_maks: 5, urutan: 1, aktif: true },
      { kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 5, urutan: 2, aktif: true },
      { kode: 'mad', nama: 'Mad', skor_min: 0, skor_maks: 5, urutan: 3, aktif: true },
      { kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 5, urutan: 4, aktif: true },
      { kode: 'makharijul_huruf', nama: 'Makharijul Huruf', skor_min: 0, skor_maks: 5, urutan: 5, aktif: true }
    ];
  }
  return [
    { kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 100, urutan: 1, aktif: true },
    { kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 100, urutan: 2, aktif: true },
    { kode: 'makharijul_huruf', nama: 'Makharijul Huruf', skor_min: 0, skor_maks: 100, urutan: 3, aktif: true }
  ];
}

export function normalizeSambungAyatItems(list) {
  if (!Array.isArray(list)) return [];
  return list
    .map((item) => {
      const numericVal = scoreNumber(item?.nilai);
      const hasNumeric = numericVal !== null && numericVal >= 1 && numericVal <= 100;
      return {
        juz: Number(item?.juz) || 0,
        nilai: hasNumeric ? Math.round(numericVal) : '',
        predikat: !hasNumeric ? (item?.predikat || '').toUpperCase().trim() : '',
        keterangan: item?.keterangan || '',
        saveStatus: item?.saveStatus || (hasNumeric || item?.predikat ? 'Tersimpan' : '')
      };
    })
    .filter((item) => item.juz >= 1 && item.juz <= 30)
    .sort((a, b) => a.juz - b.juz);
}
