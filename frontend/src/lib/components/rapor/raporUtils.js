import { evaluateWeightedItemsClient } from '../guru/alquranSheetUtils.js';

/**
 * Format label kelas (+ rombel bila diaktifkan) untuk header biodata rapor.
 * Mendukung struktur backend (`kelas.nama_kelas` + `riwayat.rombel` string)
 * serta fallback data lama atau query parameter URL.
 *
 * @param {any} data
 * @param {string} [fallbackKelas='']
 * @param {string} [fallbackRombel='']
 * @param {{ showRombel?: boolean, sekolah?: any }} [options={}]
 * @returns {string}
 */
export function formatKelasLabel(data, fallbackKelas = '', fallbackRombel = '', options = {}) {
  const showRombel =
    options?.showRombel !== undefined
      ? Boolean(options.showRombel)
      : shouldShowRombelInRapor(options?.sekolah ?? data?.sekolah);

  let baseKelas = (
    data?.kelas?.nama_kelas ||
    data?.kelas?.tingkat ||
    data?.riwayat?.kelas_asal ||
    data?.riwayat?.rombel?.kelas?.nama ||
    fallbackKelas ||
    ''
  ).trim();

  if (!baseKelas) return '-';

  if (!showRombel) {
    baseKelas = baseKelas
      .replace(/\s*-\s*(?:Rombel\s+.*|Tanpa\s+Rombel)$/i, '')
      .trim();
    return baseKelas || '-';
  }

  const rawRombel =
    typeof data?.riwayat?.rombel === 'string'
      ? data.riwayat.rombel
      : data?.riwayat?.rombel?.nama || data?.rombel || '';

  const rombelName = (rawRombel || fallbackRombel || '').trim();

  if (!rombelName || rombelName === '__kosong__' || rombelName === '-') {
    return baseKelas;
  }

  const escapedRombel = rombelName.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const alreadyHasRombel = new RegExp(`(?:^|[\\s-])${escapedRombel}$`, 'i').test(baseKelas);
  return alreadyHasRombel ? baseKelas : `${baseKelas} ${rombelName}`.trim();
}

/**
 * Cek apakah NIS hanya placeholder sementara (kosong, "-", "TMP-...", atau nol semua seperti "00000").
 *
 * @param {any} val
 * @returns {boolean}
 */
export function isPlaceholderNis(val) {
  const s = val === undefined || val === null ? '' : String(val).trim();
  if (!s) return true;
  const upper = s.toUpperCase();
  if (upper === '-' || upper === 'NULL' || upper === 'UNDEFINED') return true;
  if (upper.startsWith('TMP-') || /^0+$/.test(s)) return true;
  return false;
}

/**
 * Format NIS / NISN siswa secara konsisten untuk form biodata rapor.
 *
 * @param {any} siswa
 * @param {string} [fallbackNis='']
 * @param {string} [fallbackNisn='']
 * @returns {string}
 */
export function formatNisNisn(siswa, fallbackNis = '', fallbackNisn = '') {
  const clean = (val) => {
    const s = val === undefined || val === null ? '' : String(val).trim();
    return !s || s === '-' || s === 'null' || s === 'undefined' ? '' : s;
  };
  const cleanNis = (val) => {
    const s = clean(val);
    return isPlaceholderNis(s) ? '' : s;
  };
  const nis = cleanNis(siswa?.nis) || cleanNis(fallbackNis);
  const nisn = clean(siswa?.nisn) || clean(fallbackNisn);
  if (nis && nisn) return `${nis} / ${nisn}`;
  return nis || nisn || '-';
}

/**
 * Format label semester dari objek backend atau string.
 *
 * @param {any} semester
 * @param {string} [fallback='-']
 * @returns {string}
 */
export function formatSemesterLabel(semester, fallback = '-') {
  const raw =
    typeof semester === 'string'
      ? semester.trim()
      : (semester?.nama_semester || semester?.tipe_semester || '').trim();
  if (!raw) return fallback || '-';
  if (raw === '1') return 'Ganjil';
  if (raw === '2') return 'Genap';
  return raw;
}

/**
 * Format label tahun ajaran dari objek backend atau string.
 *
 * @param {any} tahunAjaran
 * @param {string} [fallback='-']
 * @returns {string}
 */
export function formatTahunAjaranLabel(tahunAjaran, fallback = '-') {
  const raw =
    typeof tahunAjaran === 'string' ? tahunAjaran.trim() : (tahunAjaran?.nama_tahun || '').trim();
  return raw || fallback || '-';
}

/**
 * Format label juz yang diujikan dari header nilai tahfiz/tasmi atau rincian surah.
 *
 * @param {any} nilaiHeader
 * @param {Array<any>} [details=[]]
 * @returns {string}
 */
export function formatJuzLabel(nilaiHeader, details = []) {
  const raw = nilaiHeader?.juz_yang_diujikan ? String(nilaiHeader.juz_yang_diujikan).trim() : '';
  if (raw) {
    const parts = raw
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);
    if (parts.length > 0) return `Juz ${parts.join(', ')}`;
  }
  const detailJuz = [...new Set((details || []).map((d) => d?.juz).filter(Boolean))].sort(
    (a, b) => a - b
  );
  if (detailJuz.length > 0) {
    return `Juz ${detailJuz.join(', ')}`;
  }
  return '';
}

/**
 * Format sub-judul rapor Ujian Tahfiz dari juz yang diujikan tanpa mengubah daftar surah disetor.
 *
 * @param {any} nilaiHeader
 * @param {string} [fallback="Evaluasi Pembelajaran Juz 30 (Juz 'Amma)"]
 * @returns {string}
 */
export function resolveTahfizSubJudul(
  nilaiHeader,
  fallback = "Evaluasi Pembelajaran Juz 30 (Juz 'Amma)"
) {
  const raw = nilaiHeader?.juz_yang_diujikan ? String(nilaiHeader.juz_yang_diujikan).trim() : '';
  if (!raw) return fallback;
  const selectedJuz = raw
    .split(',')
    .map((s) => parseInt(s.trim(), 10))
    .filter((n) => !Number.isNaN(n));
  if (selectedJuz.length === 0) return fallback;
  if (selectedJuz.length === 1 && selectedJuz[0] === 30) {
    return "Evaluasi Pembelajaran Juz 30 (Juz 'Amma)";
  }
  return `Evaluasi Pembelajaran Juz ${selectedJuz.join(', ')}`;
}

/**
 * Fallback resolver untuk semester dan tahun ajaran dari /api/guru/tahun-ajaran
 * bila endpoint rapor atau mock belum menyertakan objek semester / tahun_ajaran.
 *
 * @param {string} apiUrl
 * @param {string | number} [taId='']
 * @param {string | number} [semId='']
 * @returns {Promise<{ semesterLabel: string, tahunAjaranLabel: string }>}
 */
export async function fetchPeriodLabels(apiUrl, taId = '', semId = '') {
  try {
    const res = await fetch(`${apiUrl}/api/guru/tahun-ajaran`, { credentials: 'include' });
    if (!res.ok) return { semesterLabel: '', tahunAjaranLabel: '' };
    const body = await res.json();
    const list = Array.isArray(body) ? body : body?.data || [];
    if (!Array.isArray(list) || list.length === 0) {
      return { semesterLabel: '', tahunAjaranLabel: '' };
    }

    const matchedTa = taId
      ? list.find((t) => String(t.id) === String(taId))
      : list.find((t) => t.status === 'Active') || list[0];
    const ta = matchedTa || list[0];
    const semesters = ta?.semesters || ta?.Semesters || [];
    const matchedSem = semId
      ? semesters.find((s) => String(s.id) === String(semId))
      : semesters.find((s) => s.status_aktif) || semesters[0];

    return {
      semesterLabel: matchedSem ? formatSemesterLabel(matchedSem, '') : '',
      tahunAjaranLabel: ta ? formatTahunAjaranLabel(ta, '') : ''
    };
  } catch {
    return { semesterLabel: '', tahunAjaranLabel: '' };
  }
}

/**
 * Gabungkan metadata student info dari response backend, searchParams URL, dan periodFallback.
 *
 * @param {any} body
 * @param {URLSearchParams | null | undefined} searchParams
 * @param {{ semesterLabel?: string, tahunAjaranLabel?: string }} [periodFallback={}]
 * @param {{ showRombel?: boolean, sekolah?: any }} [options={}]
 */
export function resolveSingleRaporFormData(
  body,
  searchParams,
  periodFallback = {},
  options = {}
) {
  const paramNama = searchParams?.get('nama') || '';
  const paramNis = searchParams?.get('nis') || '';
  const paramNisn = searchParams?.get('nisn') || '';
  const paramKelas = searchParams?.get('kelas') || '';
  const paramRombel = searchParams?.get('rombel') || '';

  return {
    nama: body?.siswa?.nama_lengkap || paramNama || '-',
    nisNisn: formatNisNisn(body?.siswa, paramNis, paramNisn),
    kelas: formatKelasLabel(body, paramKelas, paramRombel, options),
    semester: formatSemesterLabel(body?.semester, periodFallback?.semesterLabel || '-'),
    tahunAjaran: formatTahunAjaranLabel(body?.tahun_ajaran, periodFallback?.tahunAjaranLabel || '-')
  };
}

export const DEFAULT_KOP_LAYOUT = {
  spacing_top: 0,
  spacing_bottom: 16,
  divider_spacing_bottom: 24,
  tampilkan_rombel: true
};

function parsePixelField(obj, key, fallbackValue) {
  if (!obj || typeof obj !== 'object' || !(key in obj) || obj[key] === undefined) {
    return fallbackValue;
  }
  if (obj[key] === null || obj[key] === '') {
    return 0;
  }
  const num = Number(obj[key]);
  return Number.isFinite(num) ? num : fallbackValue;
}

/**
 * Normalisasi 1 baris konfigurasi kop surat dengan fallback kompatibel data lama.
 *
 * @param {any} line
 */
export function normalizeKopLine(line) {
  const bold = Boolean(line?.bold);
  const legacyMargin = bold ? 4 : 0;
  const parsedSize = Number(line?.size);

  return {
    text: line?.text ?? '',
    color: line?.color || '#000000',
    size: Number.isFinite(parsedSize) && parsedSize > 0 ? parsedSize : 14,
    bold,
    italic: Boolean(line?.italic),
    margin_top: parsePixelField(line, 'margin_top', legacyMargin),
    margin_bottom: parsePixelField(line, 'margin_bottom', legacyMargin)
  };
}

/**
 * Normalisasi konfigurasi jarak kontainer kop surat dan garis pemisah.
 *
 * @param {any} raw
 */
export function normalizeKopLayout(raw) {
  return {
    spacing_top: parsePixelField(raw, 'spacing_top', DEFAULT_KOP_LAYOUT.spacing_top),
    spacing_bottom: parsePixelField(raw, 'spacing_bottom', DEFAULT_KOP_LAYOUT.spacing_bottom),
    divider_spacing_bottom: parsePixelField(
      raw,
      'divider_spacing_bottom',
      DEFAULT_KOP_LAYOUT.divider_spacing_bottom
    ),
    tampilkan_rombel: raw?.tampilkan_rombel !== false
  };
}

/**
 * Tentukan apakah nama rombel ditampilkan di biodata rapor sekolah.
 * Default aktif (`true`) jika pengaturan belum pernah disimpan.
 *
 * @param {any} sekolahOrKopConfig
 * @returns {boolean}
 */
export function shouldShowRombelInRapor(sekolahOrKopConfig) {
  if (!sekolahOrKopConfig) return true;
  if (typeof sekolahOrKopConfig === 'object' && 'tampilkan_rombel' in sekolahOrKopConfig) {
    return sekolahOrKopConfig.tampilkan_rombel !== false;
  }
  const rawKop =
    typeof sekolahOrKopConfig === 'object' && 'kop_surat' in sekolahOrKopConfig
      ? sekolahOrKopConfig.kop_surat
      : sekolahOrKopConfig;
  if (!rawKop) return true;
  if (typeof rawKop === 'object' && 'tampilkan_rombel' in rawKop) {
    return rawKop.tampilkan_rombel !== false;
  }
  const kop = parseKopConfig(rawKop);
  return kop.tampilkan_rombel !== false;
}

/**
 * Parse `sekolah.kop_surat` (mendukung format array lama maupun objek dengan jarak kop).
 *
 * @param {string | Array<any> | Record<string, any> | null | undefined} rawKopSurat
 * @param {Array<any>} [fallbackLines=[]]
 */
export function parseKopConfig(rawKopSurat, fallbackLines = []) {
  let parsed = null;
  if (typeof rawKopSurat === 'string' && rawKopSurat.trim()) {
    try {
      parsed = JSON.parse(rawKopSurat);
    } catch {
      parsed = null;
    }
  } else if (rawKopSurat && typeof rawKopSurat === 'object') {
    parsed = rawKopSurat;
  }

  let rawLines = [];
  let layout = { ...DEFAULT_KOP_LAYOUT };

  if (Array.isArray(parsed)) {
    rawLines = parsed;
  } else if (parsed && typeof parsed === 'object') {
    if (Array.isArray(parsed.lines)) {
      rawLines = parsed.lines;
    }
    layout = normalizeKopLayout(parsed);
  }

  const lines = (rawLines.length > 0 ? rawLines : fallbackLines).map(normalizeKopLine);
  return {
    lines,
    ...layout
  };
}

/**
 * Serialisasi konfigurasi kop surat + jarak spasi ke JSON string.
 *
 * @param {Array<any>} lines
 * @param {any} [layout=DEFAULT_KOP_LAYOUT]
 */
export function serializeKopConfig(lines, layout = DEFAULT_KOP_LAYOUT) {
  return JSON.stringify({
    lines: (lines || []).map(normalizeKopLine),
    ...normalizeKopLayout(layout)
  });
}

/**
 * Ekstrak pengaturan logo, garis, kopLines, dan spasi kop dari objek `sekolah`.
 *
 * @param {any} sekolah
 * @param {Array<any>} [fallbackLines=[]]
 */
export function extractSekolahKopConfig(sekolah, fallbackLines = []) {
  if (!sekolah) {
    const kop = parseKopConfig(null, fallbackLines);
    return {
      logoUrl: '',
      logoX: 600,
      logoY: 20,
      logoSize: 80,
      dividerThickness: 3,
      kopLines: kop.lines,
      spacingTop: kop.spacing_top,
      spacingBottom: kop.spacing_bottom,
      dividerSpacingBottom: kop.divider_spacing_bottom
    };
  }

  const kop = parseKopConfig(sekolah.kop_surat, fallbackLines);
  return {
    logoUrl: sekolah.logo_base64 || '',
    logoX: sekolah.logo_x ?? 600,
    logoY: sekolah.logo_y ?? 20,
    logoSize: sekolah.logo_size || 80,
    dividerThickness: sekolah.divider_thickness || 3,
    kopLines: kop.lines,
    spacingTop: kop.spacing_top,
    spacingBottom: kop.spacing_bottom,
    dividerSpacingBottom: kop.divider_spacing_bottom
  };
}

const LEGACY_SAMBUNG_PREDIKAT = {
  A: 'Mumtaz',
  B: 'Jayyid Jiddan',
  C: 'Jayyid',
  D: 'Maqbul'
};

/**
 * Cek apakah satu item sambung ayat sudah bernilai (angka 1-100 atau predikat lama).
 *
 * @param {any} item
 * @returns {boolean}
 */
export function isScoredSambungAyatItem(item) {
  if (!item) return false;
  if (item.nilai !== null && item.nilai !== undefined && item.nilai !== '') {
    const num = Number(item.nilai);
    return Number.isFinite(num) && num >= 1 && num <= 100;
  }
  return Boolean(String(item.predikat || '').trim());
}

/**
 * Cek apakah daftar sambung ayat memiliki minimal satu juz yang sudah dinilai.
 *
 * @param {Array<any>} sambungList
 * @returns {boolean}
 */
export function hasScoredSambungAyat(sambungList) {
  return Array.isArray(sambungList) && sambungList.some(isScoredSambungAyatItem);
}

/**
 * Saring hanya item sambung ayat yang sudah bernilai dan urutkan per nomor juz.
 *
 * @param {Array<any>} sambungList
 * @returns {Array<any>}
 */
export function filterScoredSambungAyat(sambungList) {
  if (!Array.isArray(sambungList)) return [];
  return sambungList
    .filter(isScoredSambungAyatItem)
    .slice()
    .sort((a, b) => Number(a.juz || 0) - Number(b.juz || 0));
}

/**
 * Format tampilan nilai sambung ayat di rapor (angka 1-100 saja;
 * mendukung fallback predikat A-D untuk data lama sebelum pembaruan).
 *
 * @param {any} item
 * @returns {string}
 */
export function formatSambungAyatValue(item) {
  if (!item) return '-';
  if (item.nilai !== null && item.nilai !== undefined && item.nilai !== '') {
    return String(item.nilai);
  }
  const pred = String(item.predikat || '').trim().toUpperCase();
  if (pred && LEGACY_SAMBUNG_PREDIKAT[pred]) {
    return `${pred} (${LEGACY_SAMBUNG_PREDIKAT[pred]})`;
  }
  return pred || '-';
}

export const DEFAULT_TAHFIZ_KRITERIA = [
  { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
  { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
  { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
  { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
  { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
];

/**
 * Bulatkan angka skor hingga maksimal 2 angka di belakang koma (mis. 84.43),
 * sekaligus mempertahankan bilangan bulat tanpa nol desimal berlebih.
 *
 * @param {any} val
 * @returns {number | null}
 */
export function roundScore2(val) {
  if (val === null || val === undefined || val === '') return null;
  const num = Number(val);
  if (!Number.isFinite(num)) return null;
  return Number(num.toFixed(2));
}

/**
 * Cek apakah satu baris detail nilai Tahfiz/Tasmi berstatus selesai (seluruh aspek terisi).
 * Baris draft (sebagian kolom masih kosong) tidak diikutsertakan dalam total poin maupun nilai akhir.
 *
 * @param {any} detail
 * @param {'v1' | 'v2'} [version='v1']
 * @returns {boolean}
 */
export function isCompleteScoredDetail(detail, version = 'v1') {
  if (!detail) return false;
  if (detail.status_setor === 'draft' || detail.status === 'draft') return false;
  if (detail.status_setor === 'selesai' || detail.status === 'selesai') return true;
  if (Array.isArray(detail.skors) && detail.skors.length > 0) {
    return detail.skors.every((s) => s && s.skor !== null && s.skor !== undefined && s.skor !== '');
  }
  if (version === 'v2') {
    const hasFields =
      detail.skor_kelancaran != null ||
      detail.skor_tajwid != null ||
      detail.skor_makharijul_huruf != null;
    if (hasFields) {
      return (
        detail.skor_kelancaran != null &&
        detail.skor_tajwid != null &&
        detail.skor_makharijul_huruf != null
      );
    }
    return detail.total_poin != null;
  }
  const hasV1Fields =
    detail.skor_hafalan != null ||
    detail.skor_kelancaran != null ||
    detail.skor_mad != null ||
    detail.skor_tajwid != null ||
    detail.skor_makharijul_huruf != null;
  if (hasV1Fields) {
    if (detail.skor_hafalan != null || detail.skor_mad != null) {
      return (
        detail.skor_hafalan != null &&
        detail.skor_kelancaran != null &&
        detail.skor_mad != null &&
        detail.skor_tajwid != null &&
        detail.skor_makharijul_huruf != null
      );
    }
    return (
      detail.skor_kelancaran != null &&
      detail.skor_tajwid != null &&
      detail.skor_makharijul_huruf != null
    );
  }
  return detail.total_poin != null;
}

function resolveDetailTotalMaksPoin(detail) {
  if (Number(detail?.total_maks_poin) > 0) return Number(detail.total_maks_poin);
  if (Array.isArray(detail?.skors) && detail.skors.length > 0) {
    const sum = detail.skors.reduce((acc, s) => acc + (Number(s?.skor_maks) || 0), 0);
    if (sum > 0) return sum;
  }
  if (detail?.skor_hafalan != null || detail?.skor_mad != null) return 25;
  if (detail?.skor_kelancaran != null || detail?.skor_tajwid != null || detail?.skor_makharijul_huruf != null) return 300;
  return 0;
}

/**
 * Hitung total poin dari baris materi yang sudah lengkap (bukan draft).
 *
 * @param {any} nilaiHeader
 * @param {Array<any>} [details=[]]
 * @param {'v1' | 'v2'} [version='v1']
 * @returns {number}
 */
export function computeTahfizTotalPoin(nilaiHeader, details = [], version = 'v1') {
  if (Array.isArray(details) && details.length > 0) {
    return details.reduce(
      (sum, d) => sum + (isCompleteScoredDetail(d, version) ? Number(d?.total_poin) || 0 : 0),
      0
    );
  }
  if (nilaiHeader?.total_poin != null) {
    return Number(nilaiHeader.total_poin) || 0;
  }
  return 0;
}

/**
 * Hitung skor rata-rata rapor Tahfiz/Tasmi/Kelulusan (skala 0-100) dengan mempertahankan 2 desimal.
 *
 * @param {any} nilaiHeader
 * @param {Array<any>} [details=[]]
 * @param {{ version?: 'v1' | 'v2', divisor?: number | null, nullWhenEmpty?: boolean }} [options={}]
 * @returns {number | null}
 */
export function computeTahfizAverageScore(
  nilaiHeader,
  details = [],
  { version = 'v1', divisor = null, nullWhenEmpty = false } = {}
) {
  if (nilaiHeader?.nilai_akhir != null) {
    return roundScore2(nilaiHeader.nilai_akhir);
  }
  const list = Array.isArray(details) ? details : [];
  if (list.length === 0) {
    return nullWhenEmpty ? null : 0;
  }

  const completed = list.filter((d) => isCompleteScoredDetail(d, version));
  if (completed.length === 0) {
    return nullWhenEmpty ? null : 0;
  }

  const denom = divisor && divisor > 0 ? divisor : completed.length;
  let sumWeightedNorm = 0;
  let hasPerRowEval = false;
  for (const d of completed) {
    if (Array.isArray(d?.skors) && d.skors.length > 0) {
      hasPerRowEval = true;
      const ev = evaluateWeightedItemsClient(d.skors, 0);
      sumWeightedNorm += ev.exactPct;
    } else if (d?.nilai_persen != null && Number(d.nilai_persen) > 0) {
      hasPerRowEval = true;
      sumWeightedNorm += Number(d.nilai_persen);
    } else {
      const rowMaks = resolveDetailTotalMaksPoin(d);
      if (rowMaks > 0) {
        hasPerRowEval = true;
        sumWeightedNorm += ((Number(d?.total_poin) || 0) * 100) / rowMaks;
      }
    }
  }

  if (hasPerRowEval) {
    return roundScore2(sumWeightedNorm / Math.max(1, denom));
  }

  const totalPoin = computeTahfizTotalPoin(nilaiHeader, list, version);
  const raw = version === 'v2' ? totalPoin / 3 / denom : (totalPoin * 4) / denom;
  return roundScore2(raw);
}

/**
 * Hitung ringkasan rapor Tahsin ternormalisasi (0-100) menggunakan bobot indikator
 * serta tentukan predikat Arab sesuai kriteria penilaian sekolah.
 *
 * @param {{
 *   indikators?: Array<any>,
 *   details?: Array<any>,
 *   nilaiHeader?: any,
 *   kriteriaPenilaian?: Array<any>,
 *   skorMaks?: number | null
 * }} [params={}]
 */
export function computeTahsinRaporSummary({
  indikators = [],
  details = [],
  nilaiHeader = null,
  kriteriaPenilaian = [],
  skorMaks = null
} = {}) {
  const list = Array.isArray(indikators) ? indikators : [];
  const dets = Array.isArray(details) ? details : [];
  const byKode = new Map();
  for (const d of dets) {
    if (d?.kode) byKode.set(d.kode, d);
  }

  const hasDetails = dets.some(
    (d) => d && d.nilai !== null && d.nilai !== undefined && d.nilai !== ''
  );
  const effectiveMax = Number(
    (skorMaks != null && Number(skorMaks) > 0 ? skorMaks : null) ??
      (Number(nilaiHeader?.skor_maks) > 0 ? nilaiHeader.skor_maks : null) ??
      100
  );

  let totalPoin = 0;
  let activeTotalBobot = 0;
  const items = [];
  for (const ind of list) {
    const det = byKode.get(ind.kode);
    const hasVal = det && det.nilai !== null && det.nilai !== undefined && det.nilai !== '';
    const numVal = hasVal ? Number(det.nilai) : null;
    if (hasVal && Number.isFinite(numVal)) {
      totalPoin += numVal;
    }
    const bobot = Number(
      Number(det?.bobot_persen || 0) > 0 ? det.bobot_persen : ind?.bobot_persen ?? 0
    );
    if (bobot > 0) activeTotalBobot += bobot;
    const itemMaks = Number(
      Number(det?.skor_maks || 0) > 0 ? det.skor_maks : effectiveMax
    );
    items.push({
      skor: hasVal && Number.isFinite(numVal) ? numVal : null,
      skorMaks: itemMaks,
      bobotPersen: bobot
    });
  }

  let nilaiAkhir = 0;
  if (list.length > 0 && hasDetails) {
    const evalRes = evaluateWeightedItemsClient(items, activeTotalBobot);
    nilaiAkhir = evalRes.nilaiPersen;
  } else if (nilaiHeader?.nilai_akhir != null) {
    nilaiAkhir = roundScore2(nilaiHeader.nilai_akhir) ?? 0;
  }

  // Utamakan nilai_akhir backend bila bobot tersimpan eksplisit (snapshot lintas perubahan semester)
  if (
    hasDetails &&
    nilaiHeader?.nilai_akhir != null &&
    Number(nilaiHeader?.total_bobot || 0) > 0
  ) {
    nilaiAkhir = roundScore2(nilaiHeader.nilai_akhir) ?? nilaiAkhir;
  }

  const predFromKriteria = resolveKriteriaPredicate(nilaiAkhir, kriteriaPenilaian, hasDetails);
  const rawPred = String(nilaiHeader?.predikat || '').trim();
  const isLegacyLetter = ['A', 'B', 'C', 'D', 'E', '-'].includes(rawPred);
  const predikat = hasDetails
    ? predFromKriteria || (!isLegacyLetter && rawPred ? rawPred : '')
    : '-';

  return {
    totalPoin: Number(totalPoin.toFixed(2)),
    totalIndikator: list.length,
    totalBobot: Number(activeTotalBobot.toFixed(2)),
    nilaiAkhir,
    predikat: predikat || '-',
    hasScored: hasDetails
  };
}

/**
 * Cek apakah rapor memiliki minimal satu materi bernilai (termasuk nilai 0 yang diisi sengaja).
 *
 * @param {any} nilaiHeader
 * @param {Array<any>} [details=[]]
 * @returns {boolean}
 */
export function hasScoredDetailRows(nilaiHeader, details = []) {
  if (Number(nilaiHeader?.jumlah_materi || 0) > 0) return true;
  if (nilaiHeader?.nilai_akhir != null && Number(nilaiHeader.nilai_akhir) > 0) return true;
  if (!Array.isArray(details)) return false;
  return details.some(
    (d) =>
      d?.status_setor === 'selesai' ||
      (d?.total_poin !== null && d?.total_poin !== undefined && Number(d.total_poin) > 0) ||
      (Array.isArray(d?.skors) && d.skors.some((s) => s?.skor !== null && s?.skor !== undefined))
  );
}

const MASAL_SCORED_CHECKS = {
  diniyah: (item) =>
    Array.isArray(item?.mapel_nilai) &&
    item.mapel_nilai.some(
      (mn) => mn?.nilai && mn.nilai.nilai_rapor !== undefined && mn.nilai.nilai_rapor !== null
    ),
  keseharian: (item) =>
    (Array.isArray(item?.rekaps) && item.rekaps.length > 0) ||
    (Array.isArray(item?.pelanggaran) && item.pelanggaran.length > 0) ||
    (Array.isArray(item?.iqob) && item.iqob.length > 0),
  tahsin: (item) =>
    Boolean(
      item?.nilai &&
        item.nilai.jilid &&
        Array.isArray(item?.details) &&
        item.details.some((d) => d?.nilai !== null && d?.nilai !== undefined)
    ),
  tahfiz: (item) =>
    hasScoredDetailRows(item?.nilai, item?.details || []) ||
    hasScoredSambungAyat(item?.sambung_ayat || [])
};

/**
 * Cek apakah satu entri rapor masal siswa sudah memiliki nilai untuk dicetak.
 *
 * @param {'diniyah' | 'keseharian' | 'tahsin' | 'tahfiz'} mode
 * @param {any} item
 * @returns {boolean}
 */
export function hasScoredMasalItem(mode, item) {
  const fn = MASAL_SCORED_CHECKS[mode];
  return fn ? Boolean(fn(item)) : false;
}

/**
 * Tentukan predikat Arab dari skor akhir mengikuti konfigurasi kriteria penilaian sekolah.
 *
 * @param {any} score
 * @param {Array<any>} [kriteriaPenilaian=[]]
 * @param {boolean} [hasScoredData=true]
 * @returns {string}
 */
export function resolveKriteriaPredicate(score, kriteriaPenilaian = [], hasScoredData = true) {
  if (!hasScoredData || score === null || score === undefined || score === '') return '';
  const numeric = Number(score);
  if (!Number.isFinite(numeric)) return '';
  const items =
    Array.isArray(kriteriaPenilaian) && kriteriaPenilaian.length > 0
      ? kriteriaPenilaian
      : DEFAULT_TAHFIZ_KRITERIA;
  for (const k of items) {
    if (numeric >= Number(k.min) && numeric <= Number(k.max)) {
      return k.arab || '';
    }
  }
  const rounded = Math.round(numeric);
  for (const k of items) {
    if (rounded >= Number(k.min) && rounded <= Number(k.max)) {
      return k.arab || '';
    }
  }
  return '';
}

/**
 * Cek apakah satu baris riwayat Tasmi sudah memiliki penilaian nyata.
 *
 * @param {any} item
 * @returns {boolean}
 */
export function isScoredTasmiHistoryItem(item) {
  if (!item) return false;
  if (Number(item.jumlah_materi || 0) > 0 || Number(item.nilai_akhir || 0) > 0) return true;
  return (
    Array.isArray(item.details) &&
    item.details.some(
      (d) =>
        d?.status_setor === 'selesai' ||
        (d?.total_poin !== null && d?.total_poin !== undefined && Number(d.total_poin) > 0) ||
        (Array.isArray(d?.skors) && d.skors.some((s) => s?.skor !== null && s?.skor !== undefined))
    )
  );
}

const LEGACY_V1_RAPOR_COLS = [
  { kode: 'hafalan', nama: 'Hafalan', skorMaks: 5 },
  { kode: 'kelancaran', nama: 'Kelancaran', skorMaks: 5 },
  { kode: 'mad', nama: 'Mad', skorMaks: 5 },
  { kode: 'tajwid', nama: 'Tajwid', skorMaks: 5 },
  { kode: 'makharijul_huruf', nama: 'Makharij', skorMaks: 5 }
];

const LEGACY_V2_RAPOR_COLS = [
  { kode: 'kelancaran', nama: 'Kelancaran', skorMaks: 100 },
  { kode: 'tajwid', nama: 'Tajwid', skorMaks: 100 },
  { kode: 'makharijul_huruf', nama: 'Makharij', skorMaks: 100 }
];

/**
 * Susun struktur tabel rapor dinamis dari snapshot detail siswa dan indikator aktif sekolah.
 * Menjamin nilai lama tetap utuh ketika indikator atau bobot diubah pada tengah/akhir semester.
 */
export function buildDynamicRaporTable(
  details = [],
  activeIndikators = [],
  nilaiHeader = null,
  { divisor = null, showDashForMissing = false } = {}
) {
  const list = Array.isArray(details) ? details : [];
  const activeCols = Array.isArray(activeIndikators)
    ? activeIndikators
        .filter((ind) => ind && ind.aktif !== false && ind.kode)
        .slice()
        .sort((a, b) => (Number(a.urutan) || 0) - (Number(b.urutan) || 0))
        .map((ind) => ({
          kode: ind.kode,
          nama: ind.nama || ind.kode,
          skorMin: Number(ind.skor_min ?? 0),
          skorMaks: Number(ind.skor_maks ?? 100),
          bobotPersen: Number(ind.bobot_persen ?? 0)
        }))
    : [];

  const colMap = new Map();
  const scoredDetails = list.filter(
    (d) =>
      d &&
      Array.isArray(d.skors) &&
      d.skors.some((s) => s && s.skor !== null && s.skor !== undefined && s.skor !== '')
  );

  if (scoredDetails.length > 0) {
    const presentSet = new Map();
    for (const d of scoredDetails) {
      const sortedSkors = d.skors
        .slice()
        .sort((a, b) => (Number(a.urutan) || 0) - (Number(b.urutan) || 0));
      for (const sk of sortedSkors) {
        if (!sk?.kode_indikator) continue;
        if (!presentSet.has(sk.kode_indikator)) {
          presentSet.set(sk.kode_indikator, {
            kode: sk.kode_indikator,
            nama: sk.nama_indikator || sk.kode_indikator,
            skorMin: Number(sk.skor_min ?? 0),
            skorMaks: Number(sk.skor_maks ?? 100),
            bobotPersen: Number(sk.bobot_persen ?? 0)
          });
        }
      }
    }
    // Urutkan mengikuti susunan aktif sekolah dulu, lalu sisipkan indikator historis yang sudah dihapus
    for (const ac of activeCols) {
      if (presentSet.has(ac.kode)) {
        colMap.set(ac.kode, ac);
      }
    }
    for (const [kode, snapCol] of presentSet.entries()) {
      if (!colMap.has(kode)) {
        colMap.set(kode, snapCol);
      }
    }
  } else if (activeCols.length > 0) {
    for (const ac of activeCols) {
      colMap.set(ac.kode, ac);
    }
  } else {
    const hasLegacyV1 = list.some((d) => d?.skor_hafalan != null || d?.skor_mad != null);
    const fallbackCols = hasLegacyV1 ? LEGACY_V1_RAPOR_COLS : LEGACY_V2_RAPOR_COLS;
    for (const fc of fallbackCols) {
      colMap.set(fc.kode, fc);
    }
  }

  const columns = Array.from(colMap.values());
  const defaultBucketMax = columns.reduce((sum, c) => sum + (Number(c.skorMaks) || 0), 0);
  const bucketSet = new Set();

  const rows = list.map((d) => {
    const skorMap = new Map();
    if (Array.isArray(d?.skors)) {
      for (const sk of d.skors) {
        if (sk?.kode_indikator) {
          skorMap.set(sk.kode_indikator, sk);
        }
      }
    }
    const legacyLookup = {
      hafalan: d?.skor_hafalan,
      kelancaran: d?.skor_kelancaran,
      mad: d?.skor_mad,
      tajwid: d?.skor_tajwid,
      makharijul_huruf: d?.skor_makharijul_huruf
    };

    const rowComplete = isCompleteScoredDetail(d);
    const rowMaks = resolveDetailTotalMaksPoin(d) || defaultBucketMax;
    if (rowComplete && rowMaks > 0) {
      bucketSet.add(rowMaks);
    }

    const cells = columns.map((col) => {
      const sk = skorMap.get(col.kode);
      if (sk) {
        const val = sk.skor;
        return {
          kode: col.kode,
          displayVal: val !== null && val !== undefined ? val : showDashForMissing ? '-' : 0,
          skorMaks: Number(sk.skor_maks ?? col.skorMaks)
        };
      }
      if (skorMap.size > 0) {
        return { kode: col.kode, displayVal: '—', skorMaks: col.skorMaks };
      }
      const leg = legacyLookup[col.kode];
      return {
        kode: col.kode,
        displayVal: leg !== null && leg !== undefined ? leg : showDashForMissing ? '-' : 0,
        skorMaks: col.skorMaks
      };
    });

    const rowTotal =
      d?.status_setor === 'draft' || (showDashForMissing && !rowComplete)
        ? '-'
        : d?.total_poin ?? 0;

    return {
      namaMateri: d?.nama_materi || '-',
      cells,
      totalPoin: rowTotal,
      totalMaksPoin: rowMaks,
      nilaiPersen: d?.nilai_persen != null ? roundScore2(d.nilai_persen) : null
    };
  });

  const totalPoin = computeTahfizTotalPoin(nilaiHeader, list);
  const completedRows = list.filter((d) => isCompleteScoredDetail(d));
  const maxPoin =
    list.length > 0
      ? list.reduce((sum, d) => sum + (resolveDetailTotalMaksPoin(d) || defaultBucketMax), 0)
      : 0;
  const hasScoredData = hasScoredDetailRows(nilaiHeader, list);
  const averageScore = computeTahfizAverageScore(nilaiHeader, list, {
    divisor: divisor || (completedRows.length > 0 ? null : list.length),
    nullWhenEmpty: false
  });

  return {
    columns,
    rows,
    totalPoin,
    maxPoin,
    hasMixedBuckets: bucketSet.size > 1,
    hasScoredData,
    averageScore
  };
}

/**
 * Pilih tahap awal rapor Tasmi: utamakan tahap tertinggi yang sudah memiliki nilai,
 * lalu fallback ke tahap tertinggi di riwayat bila semua masih kosong.
 *
 * @param {Array<any>} [riwayatList=[]]
 * @returns {number}
 */
export function resolveInitialTasmiTahap(riwayatList = []) {
  if (!Array.isArray(riwayatList) || riwayatList.length === 0) return 1;
  const scored = riwayatList.filter(isScoredTasmiHistoryItem);
  const pool = scored.length > 0 ? scored : riwayatList;
  return pool.reduce((max, item) => {
    const t = Number(item?.tahap || 0);
    return t > max ? t : max;
  }, 1);
}

/**
 * Cocokkan entri riwayat Tasmi untuk tahap tertentu, memprioritaskan periode URL bila ada.
 *
 * @param {Array<any>} [riwayatList=[]]
 * @param {number | string} [tahap=1]
 * @param {number | string} [paramTaId='']
 * @param {number | string} [paramSemId='']
 * @returns {any}
 */
export function matchTasmiHistoryEntry(riwayatList = [], tahap = 1, paramTaId = '', paramSemId = '') {
  if (!Array.isArray(riwayatList) || riwayatList.length === 0) return null;
  const targetTahap = parseInt(String(tahap), 10);
  if (paramTaId && paramSemId) {
    const exact = riwayatList.find(
      (r) =>
        Number(r?.tahap) === targetTahap &&
        String(r?.tahun_ajaran_id) === String(paramTaId) &&
        String(r?.semester_id) === String(paramSemId)
    );
    if (exact) return exact;
  }
  return riwayatList.find((r) => Number(r?.tahap) === targetTahap) || null;
}

/**
 * Ubah angka nilai rapor Diniyah menjadi teks terbilang bahasa Indonesia.
 *
 * @param {number | string} n
 * @returns {string}
 */
export function angkaTerbilang(n) {
  const num = Math.round(Number(n));
  if (!Number.isFinite(num) || num <= 0) return 'Nol';

  const satuan = [
    '',
    'Satu',
    'Dua',
    'Tiga',
    'Empat',
    'Lima',
    'Enam',
    'Tujuh',
    'Delapan',
    'Sembilan'
  ];
  const belasan = [
    'Sepuluh',
    'Sebelas',
    'Dua Belas',
    'Tiga Belas',
    'Empat Belas',
    'Lima Belas',
    'Enam Belas',
    'Tujuh Belas',
    'Delapan Belas',
    'Sembilan Belas'
  ];
  const puluhan = [
    '',
    '',
    'Dua Puluh',
    'Tiga Puluh',
    'Empat Puluh',
    'Lima Puluh',
    'Enam Puluh',
    'Tujuh Puluh',
    'Delapan Puluh',
    'Sembilan Puluh'
  ];

  if (num < 10) return satuan[num];
  if (num < 20) return belasan[num - 10];
  if (num < 100) {
    return puluhan[Math.floor(num / 10)] + (num % 10 !== 0 ? ' ' + satuan[num % 10] : '');
  }
  if (num === 100) return 'Seratus';
  if (num < 200) return `Seratus ${angkaTerbilang(num - 100)}`;
  if (num < 1000) {
    const rem = num % 100;
    return `${satuan[Math.floor(num / 100)]} Ratus${rem !== 0 ? ' ' + angkaTerbilang(rem) : ''}`;
  }
  return String(num);
}

/**
 * Ubah angka nilai rapor Diniyah (0-100) menjadi lafaz angka bahasa Arab.
 *
 * @param {number | string} n
 * @returns {string}
 */
export function angkaTerbilangArab(n) {
  const num = Math.round(Number(n));
  if (!Number.isFinite(num) || num <= 0) return 'صفر';

  // Satuan tanpa ta marbutoh sesuai kaidah tampilan lafaz nilai rapor Diniyah
  const satuan = ['', 'واحد', 'اثنان', 'ثلاث', 'أربع', 'خمس', 'ست', 'سبع', 'ثمان', 'تسع'];
  const puluhan = [
    '',
    '',
    'عشرون',
    'ثلاثون',
    'أربعون',
    'خمسون',
    'ستون',
    'سبعون',
    'ثمانون',
    'تسعون'
  ];

  if (num < 10) return satuan[num];
  if (num === 10) return 'عشرة';
  if (num < 20) {
    if (num === 11) return 'إحدى عشرة';
    if (num === 12) return 'اثنتا عشرة';
    return satuan[num - 10] + ' عشرة';
  }
  if (num < 100) {
    const p = Math.floor(num / 10);
    const s = num % 10;
    if (s === 0) return puluhan[p];
    return satuan[s] + ' و' + puluhan[p];
  }
  if (num === 100) return 'مائة';
  return String(num);
}

/**
 * Konversi digit angka Latin menjadi digit Arab-Timur (٠-٩).
 *
 * @param {number | string} n
 * @returns {string}
 */
export function toArabicNumeral(n) {
  const arabicDigits = ['٠', '١', '٢', '٣', '٤', '٥', '٦', '٧', '٨', '٩'];
  const num = Math.round(Number(n));
  if (!Number.isFinite(num)) return '-';
  return String(num)
    .split('')
    .map((d) => arabicDigits[parseInt(d, 10)] ?? d)
    .join('');
}

/**
 * Kelompokkan daftar mapel & nilai rapor Diniyah ke grup Tes Tulis dan Tes Lisan.
 *
 * @param {Array<any>} mapelNilai
 * @returns {{ tes_tulis: Array<any>, tes_lisan: Array<any> }}
 */
export function groupDiniyahMapel(mapelNilai) {
  if (!Array.isArray(mapelNilai)) return { tes_tulis: [], tes_lisan: [] };
  const groups = { tes_tulis: [], tes_lisan: [] };
  for (const mn of mapelNilai) {
    const cat = mn?.mapel?.kategori || 'tes_tulis';
    if (groups[cat]) {
      groups[cat].push(mn);
    } else {
      groups.tes_tulis.push(mn);
    }
  }
  return groups;
}
