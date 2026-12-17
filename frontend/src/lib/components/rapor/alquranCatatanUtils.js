import {
  DEFAULT_TAHFIZ_KRITERIA,
  hasScoredDetailRows,
  isCompleteScoredDetail
} from './raporUtils.js';

export const DEFAULT_ALQURAN_CATATAN_FALLBACK =
  "Pencapaian dalam hafalan Al-Qur'an cukup baik. Terus semangat dan jaga murajaahnya.";

export const DEFAULT_TASMI_CATATAN_FALLBACK =
  "Pencapaian dalam ujian Tasmi' cukup baik. Terus semangat dan jaga murajaahnya.";

export const KELULUSAN_DEFAULT_CATATAN =
  'Selamat atas kelulusannya. Semoga hafalan yang telah dicapai menjadi berkah.';

/**
 * Normalisasi label predikat Arab/Latin dari konfigurasi sekolah menjadi kunci aturan bank catatan.
 *
 * @param {any} rawLabel
 * @returns {string}
 */
export function normalizePredicateRuleLabel(rawLabel) {
  const cleaned = String(rawLabel || '')
    .replace(/\u0640/g, '')
    .replace(/[\u064B-\u065F\u0670]/g, '')
    .replace(/\s+/g, ' ')
    .trim()
    .toLowerCase();

  if (!cleaned) return '';
  if (cleaned === 'ممتاز' || cleaned.includes('mumtaz') || cleaned === 'istimewa') {
    return 'Mumtaz';
  }
  if (
    cleaned === 'جيد جدا' ||
    cleaned.includes('jayyid jiddan') ||
    cleaned === 'sangat baik' ||
    cleaned === 'baik sekali'
  ) {
    return 'Jayyid Jiddan';
  }
  if (cleaned === 'جيد' || cleaned === 'jayyid' || cleaned === 'baik') {
    return 'Jayyid';
  }
  if (cleaned === 'مقبول' || cleaned.includes('maqbul') || cleaned === 'cukup') {
    return 'Maqbul';
  }
  if (
    cleaned === 'راسب' ||
    cleaned === 'ضعيف' ||
    cleaned.includes('rasib') ||
    cleaned.includes("dha'if") ||
    cleaned.includes('dhaif') ||
    cleaned === 'mengulang' ||
    cleaned === 'kurang' ||
    cleaned === 'sangat kurang'
  ) {
    return "Dha'if";
  }
  return '';
}

function hasAnyV1Score(d) {
  if (!d) return false;
  return (
    d.skor_hafalan != null ||
    d.skor_kelancaran != null ||
    d.skor_mad != null ||
    d.skor_tajwid != null ||
    d.skor_makharijul_huruf != null
  );
}

function hasAnyV2Score(d) {
  if (!d) return false;
  return (
    d.skor_kelancaran != null ||
    d.skor_tajwid != null ||
    d.skor_makharijul_huruf != null
  );
}

/**
 * Hitung rata-rata aspek (kelancaran, tajwid, makharij) hanya dari surah yang memiliki nilai.
 *
 * @param {Array<any>} [details=[]]
 * @param {'v1' | 'v2'} [version='v2']
 * @returns {{ hasScored: boolean, count: number, avgKelancaran: number, avgTajwid: number, avgMakharij: number }}
 */
export function computeAlquranAspectAverages(details = [], version = 'v2') {
  const list = Array.isArray(details) ? details : [];
  const completeRows = list.filter((d) => isCompleteScoredDetail(d, version));
  const activeRows =
    completeRows.length > 0
      ? completeRows
      : list.filter((d) => (version === 'v1' ? hasAnyV1Score(d) : hasAnyV2Score(d)));

  const hasSnapshotRows = list.some(
    (d) =>
      Array.isArray(d?.skors) &&
      d.skors.some((s) => s && s.skor !== null && s.skor !== undefined && s.skor !== '')
  );
  if (hasSnapshotRows) {
    return computeNormalizedSnapshotAspectAverages(list);
  }

  if (activeRows.length === 0) {
    return {
      hasScored: false,
      count: 0,
      avgKelancaran: 0,
      avgTajwid: 0,
      avgMakharij: 0
    };
  }

  let sumKelancaran = 0;
  let sumTajwid = 0;
  let sumMakharij = 0;
  let anyRowHasV1Fields = false;
  let maxScoreSeen = 0;

  for (const d of activeRows) {
    const rowIsV1 = d.skor_hafalan != null || d.skor_mad != null;
    if (rowIsV1) {
      anyRowHasV1Fields = true;
      const hafal = Number(d.skor_hafalan || 0);
      const lancar = Number(d.skor_kelancaran || 0);
      const mad = Number(d.skor_mad || 0);
      const tajwid = Number(d.skor_tajwid || 0);
      const makhraj = Number(d.skor_makharijul_huruf || 0);
      maxScoreSeen = Math.max(maxScoreSeen, hafal, lancar, mad, tajwid, makhraj);
      sumKelancaran += (hafal + lancar) / 2;
      sumTajwid += (mad + tajwid) / 2;
      sumMakharij += makhraj;
    } else {
      const lancar = Number(d.skor_kelancaran || 0);
      const tajwid = Number(d.skor_tajwid || 0);
      const makhraj = Number(d.skor_makharijul_huruf || 0);
      maxScoreSeen = Math.max(maxScoreSeen, lancar, tajwid, makhraj);
      sumKelancaran += lancar;
      sumTajwid += tajwid;
      sumMakharij += makhraj;
    }
  }

  const count = activeRows.length;
  return {
    hasScored: true,
    count,
    avgKelancaran: Number((sumKelancaran / count).toFixed(2)),
    avgTajwid: Number((sumTajwid / count).toFixed(2)),
    avgMakharij: Number((sumMakharij / count).toFixed(2)),
    ...(maxScoreSeen > 5 || !anyRowHasV1Fields ? { isNormalized100: true } : {})
  };
}

function computeNormalizedSnapshotAspectAverages(list) {
  const scoredDetails = list.filter(
    (d) =>
      d &&
      Array.isArray(d.skors) &&
      d.skors.some((s) => s && s.skor !== null && s.skor !== undefined && s.skor !== '')
  );
  const selesaiDetails = scoredDetails.filter(
    (d) =>
      d.status_setor === 'selesai' ||
      d.skors.every((s) => s && s.skor !== null && s.skor !== undefined && s.skor !== '')
  );
  const rowsToUse = selesaiDetails.length > 0 ? selesaiDetails : scoredDetails;
  if (rowsToUse.length === 0) {
    return {
      hasScored: false,
      count: 0,
      avgKelancaran: 0,
      avgTajwid: 0,
      avgMakharij: 0,
      isNormalized100: true
    };
  }

  const kelVals = [];
  const tajVals = [];
  const makVals = [];
  const overallVals = [];

  for (const d of rowsToUse) {
    let rowPoin = 0;
    let rowMaks = 0;
    const rowKel = [];
    const rowTaj = [];
    const rowMak = [];

    for (const sk of d.skors) {
      if (!sk || sk.skor === null || sk.skor === undefined || sk.skor === '') continue;
      const skor = Number(sk.skor);
      const maks = Number(sk.skor_maks || 100);
      if (!Number.isFinite(skor) || maks <= 0) continue;
      rowPoin += skor;
      rowMaks += maks;
      const norm100 = (skor * 100) / maks;
      const key = `${sk.kode_indikator || ''} ${sk.nama_indikator || ''}`.toLowerCase();
      if (key.includes('kelancaran') || key.includes('lancar') || key.includes('hafal')) {
        rowKel.push(norm100);
      } else if (key.includes('tajwid') || key.includes('mad')) {
        rowTaj.push(norm100);
      } else if (key.includes('makh')) {
        rowMak.push(norm100);
      }
    }

    if (rowMaks > 0) {
      const overall = (rowPoin * 100) / rowMaks;
      overallVals.push(overall);
      kelVals.push(rowKel.length > 0 ? rowKel.reduce((a, b) => a + b, 0) / rowKel.length : overall);
      tajVals.push(rowTaj.length > 0 ? rowTaj.reduce((a, b) => a + b, 0) / rowTaj.length : overall);
      makVals.push(rowMak.length > 0 ? rowMak.reduce((a, b) => a + b, 0) / rowMak.length : overall);
    }
  }

  if (overallVals.length === 0) {
    return {
      hasScored: false,
      count: 0,
      avgKelancaran: 0,
      avgTajwid: 0,
      avgMakharij: 0,
      isNormalized100: true
    };
  }

  const avg = (arr) => Number((arr.reduce((a, b) => a + b, 0) / arr.length).toFixed(2));
  return {
    hasScored: true,
    count: rowsToUse.length,
    avgKelancaran: avg(kelVals),
    avgTajwid: avg(tajVals),
    avgMakharij: avg(makVals),
    isNormalized100: true
  };
}

/**
 * Konversi skor aspek ke predikat bank catatan ('Mumtaz', 'Jayyid Jiddan', 'Jayyid', 'Maqbul', "Dha'if").
 * V1 memakai skala 1-5, sedangkan V2 memakai skala 1-100 mengikuti kriteria sekolah.
 *
 * @param {any} score
 * @param {{ version?: 'v1' | 'v2', kriteriaPenilaian?: Array<any> }} [options={}]
 * @returns {string}
 */
export function scoreToBankPredicate(score, { version = 'v2', kriteriaPenilaian = [] } = {}) {
  const numeric = Number(score);
  if (score === null || score === undefined || score === '' || !Number.isFinite(numeric)) {
    return 'Semua Kriteria';
  }

  if (version === 'v1') {
    const rounded = Math.round(numeric);
    if (rounded >= 5) return 'Mumtaz';
    if (rounded === 4) return 'Jayyid Jiddan';
    if (rounded === 3) return 'Jayyid';
    if (rounded === 2) return 'Maqbul';
    return "Dha'if";
  }

  const items =
    Array.isArray(kriteriaPenilaian) && kriteriaPenilaian.length > 0
      ? kriteriaPenilaian
      : DEFAULT_TAHFIZ_KRITERIA;
  const rounded = Math.round(numeric);

  for (const candidate of [numeric, rounded]) {
    for (const k of items) {
      if (candidate >= Number(k.min) && candidate <= Number(k.max)) {
        const mapped = normalizePredicateRuleLabel(k.arab) || normalizePredicateRuleLabel(k.indo);
        if (mapped) return mapped;
      }
    }
  }

  if (numeric >= 90) return 'Mumtaz';
  if (numeric >= 80) return 'Jayyid Jiddan';
  if (numeric >= 70) return 'Jayyid';
  if (numeric >= 60) return 'Maqbul';
  return "Dha'if";
}

/**
 * Pilih teks catatan paling spesifik dari bank catatan berdasarkan predikat ketiga aspek.
 *
 * @param {Array<any>} [bankRules=[]]
 * @param {{ avgKelancaran: number, avgTajwid: number, avgMakharij: number }} aspects
 * @param {{ version?: 'v1' | 'v2', kriteriaPenilaian?: Array<any>, fallbackText?: string }} [options={}]
 * @returns {string}
 */
export function matchBankCatatanRule(
  bankRules = [],
  aspects,
  {
    version = 'v2',
    kriteriaPenilaian = [],
    fallbackText = DEFAULT_ALQURAN_CATATAN_FALLBACK
  } = {}
) {
  const effectiveVersion = aspects?.isNormalized100 ? 'v2' : version;
  const pKelancaran = scoreToBankPredicate(aspects?.avgKelancaran, { version: effectiveVersion, kriteriaPenilaian });
  const pTajwid = scoreToBankPredicate(aspects?.avgTajwid, { version: effectiveVersion, kriteriaPenilaian });
  const pMakharij = scoreToBankPredicate(aspects?.avgMakharij, { version: effectiveVersion, kriteriaPenilaian });

  let bestMatch = null;
  let bestScore = -1;

  for (const rule of bankRules || []) {
    let matchScore = 0;
    let isValid = true;

    if (rule.kelancaran === pKelancaran) matchScore += 1;
    else if (rule.kelancaran !== 'Semua Kriteria') isValid = false;

    if (rule.tajwid === pTajwid) matchScore += 1;
    else if (rule.tajwid !== 'Semua Kriteria') isValid = false;

    if (rule.makharij === pMakharij) matchScore += 1;
    else if (rule.makharij !== 'Semua Kriteria') isValid = false;

    if (isValid && matchScore > bestScore) {
      bestScore = matchScore;
      bestMatch = rule;
    }
  }

  return bestMatch?.teks_catatan || fallbackText;
}

/**
 * Generate catatan evaluasi untuk 1 siswa saja (per-anak).
 *
 * @param {string} apiUrl
 * @param {{
 *   mode?: 'tahfiz' | 'tasmi' | 'kelulusan',
 *   version?: 'v1' | 'v2',
 *   sekolahId: string | number,
 *   details?: Array<any>,
 *   nilaiHeader?: any,
 *   hasScored?: boolean,
 *   kriteriaPenilaian?: Array<any> | null,
 *   bankRules?: Array<any> | null,
 *   kelulusanTemplate?: string
 * }} params
 */
export async function generateSingleStudentCatatan(
  apiUrl,
  {
    mode = 'tahfiz',
    version = 'v2',
    sekolahId,
    tahunAjaranId = '',
    details = [],
    nilaiHeader = null,
    hasScored,
    kriteriaPenilaian = null,
    bankRules = null,
    kelulusanTemplate = KELULUSAN_DEFAULT_CATATAN
  }
) {
  if (mode === 'kelulusan') {
    return {
      ok: true,
      catatan: kelulusanTemplate,
      bankRules,
      kriteriaPenilaian
    };
  }

  const aspects = computeAlquranAspectAverages(details, version);
  const studentHasScore =
    hasScored !== undefined
      ? Boolean(hasScored)
      : aspects.hasScored || hasScoredDetailRows(nilaiHeader, details);

  if (!studentHasScore || !aspects.hasScored) {
    return {
      ok: false,
      reason: 'unscored',
      message: 'Siswa ini belum memiliki nilai ujian yang dapat di-generate catatannya.',
      bankRules,
      kriteriaPenilaian
    };
  }

  let resolvedBank = bankRules;
  if (!Array.isArray(resolvedBank)) {
    const resBank = await fetch(`${apiUrl}/api/guru/bank-catatan-tahfiz-v2?sekolah_id=${sekolahId}`, {
      credentials: 'include'
    });
    if (!resBank.ok) {
      throw new Error('Gagal memuat bank catatan.');
    }
    resolvedBank = (await resBank.json()) || [];
  }

  let resolvedKriteria = kriteriaPenilaian;
  if (version === 'v2' && (!Array.isArray(resolvedKriteria) || resolvedKriteria.length === 0)) {
    try {
      const taQ = tahunAjaranId ? `?tahun_ajaran_id=${tahunAjaranId}` : '';
      const resCfg = await fetch(
        `${apiUrl}/api/guru/sekolah/${sekolahId}/konfigurasi-nilai-tahfiz${taQ}`,
        { credentials: 'include' }
      );
      if (resCfg.ok) {
        const cfg = await resCfg.json();
        resolvedKriteria = cfg?.kriteria_penilaian || [];
      }
    } catch {
      resolvedKriteria = [];
    }
  }

  const fallbackText =
    mode === 'tasmi' ? DEFAULT_TASMI_CATATAN_FALLBACK : DEFAULT_ALQURAN_CATATAN_FALLBACK;

  const catatan = matchBankCatatanRule(resolvedBank, aspects, {
    version,
    kriteriaPenilaian: resolvedKriteria || [],
    fallbackText
  });

  return {
    ok: true,
    catatan,
    bankRules: resolvedBank,
    kriteriaPenilaian: resolvedKriteria
  };
}

/**
 * Simpan catatan rapor hanya untuk daftar siswa tertentu (1 siswa atau baris yang diubah).
 *
 * @param {string} apiUrl
 * @param {{
 *   sekolahId: string | number,
 *   tahunAjaranId?: string | number,
 *   semesterId?: string | number,
 *   jenisRapor: string,
 *   entries: Array<{ siswa_id: number, catatan: string }>
 * }} params
 */
export async function saveCatatanRaporEntries(
  apiUrl,
  { sekolahId, tahunAjaranId = 0, semesterId = 0, jenisRapor, entries }
) {
  const payload = {
    tahun_ajaran_id: parseInt(String(tahunAjaranId || 0), 10) || 0,
    semester_id: parseInt(String(semesterId || 0), 10) || 0,
    sekolah_id: Number(sekolahId),
    jenis_rapor: jenisRapor,
    data: (entries || []).map((item) => ({
      siswa_id: Number(item.siswa_id),
      catatan: item.catatan || ''
    }))
  };

  const res = await fetch(`${apiUrl}/api/guru/catatan-rapor`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  });

  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.message || 'Gagal menyimpan catatan rapor');
  }
}
