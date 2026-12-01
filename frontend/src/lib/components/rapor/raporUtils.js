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
  const nis = clean(siswa?.nis) || clean(fallbackNis);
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
