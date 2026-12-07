import { parseFiturList } from './diniyahAnalitik.js';

const ALQURAN_FEATURES = [
  'paket_alquran',
  'input_tahfiz',
  'input_tahfiz_v2',
  'input_tasmi',
  'input_tasmi_v2',
  'input_tahsin',
  'input_tahsin_v2'
];

const V2_FEATURES = ['input_tahfiz_v2', 'input_tasmi_v2', 'input_tahsin_v2'];

/**
 * Memeriksa apakah daftar hak akses guru mencakup fitur Input Nilai Al-Qur'an.
 * @param {unknown} fiturGuru
 * @returns {boolean}
 */
export function hasPaketAlquranFeature(fiturGuru) {
  return Array.isArray(fiturGuru) && ALQURAN_FEATURES.some((feat) => fiturGuru.includes(feat));
}

/**
 * Memeriksa apakah guru memiliki minimal satu fitur Input Nilai (Al-Qur'an, Diniyah, atau Keseharian).
 * @param {unknown} fiturGuru
 * @returns {boolean}
 */
export function hasInputNilaiAccess(fiturGuru) {
  return (
    hasPaketAlquranFeature(fiturGuru) ||
    (Array.isArray(fiturGuru) &&
      (fiturGuru.includes('input_diniyah') || fiturGuru.includes('rapor_keseharian')))
  );
}

/**
 * Mengambil array fitur akses untuk jenjang aktif dengan toleransi tipe kunci angka/string.
 * @param {Record<string, unknown> | null | undefined} aksesMap
 * @param {string | number | null | undefined} activeSekolahId
 * @returns {string[] | null}
 */
export function getAksesForSekolah(aksesMap, activeSekolahId) {
  if (!activeSekolahId || !aksesMap || typeof aksesMap !== 'object') {
    return null;
  }
  if (Object.prototype.hasOwnProperty.call(aksesMap, activeSekolahId)) {
    return Array.isArray(aksesMap[activeSekolahId]) ? aksesMap[activeSekolahId] : [];
  }
  const strKey = String(activeSekolahId);
  if (Object.prototype.hasOwnProperty.call(aksesMap, strKey)) {
    return Array.isArray(aksesMap[strKey]) ? aksesMap[strKey] : [];
  }
  return null;
}

/**
 * Menentukan apakah fitur Al-Qur'an pada jenjang aktif memakai mode Versi 2.
 * @param {unknown} fiturGuru
 * @param {Array<{ id?: number | string, fitur?: unknown }>} sekolahList
 * @param {string | number | null | undefined} activeSekolahId
 * @returns {boolean}
 */
export function resolveAlquranIsV2(fiturGuru, sekolahList, activeSekolahId) {
  if (Array.isArray(fiturGuru) && V2_FEATURES.some((feat) => fiturGuru.includes(feat))) {
    return true;
  }
  const sekolah = Array.isArray(sekolahList)
    ? sekolahList.find((s) => String(s?.id) === String(activeSekolahId))
    : null;
  if (!sekolah || !sekolah.fitur) return false;
  const schoolFeatures = parseFiturList(sekolah.fitur);
  return V2_FEATURES.some((feat) => schoolFeatures.includes(feat));
}

/**
 * Menyusun daftar tab Input Nilai sesuai hak akses guru pada jenjang aktif.
 * @param {unknown} fiturGuru
 * @param {Array<{ id?: number | string, fitur?: unknown }>} sekolahList
 * @param {string | number | null | undefined} activeSekolahId
 */
export function getInputNilaiTabs(fiturGuru, sekolahList, activeSekolahId) {
  const list = Array.isArray(fiturGuru) ? fiturGuru : [];
  const hasPaketAlquran = hasPaketAlquranFeature(list);
  const isV2 = hasPaketAlquran ? resolveAlquranIsV2(list, sekolahList, activeSekolahId) : false;
  const hasDiniyah = list.includes('input_diniyah');
  const hasKeseharian = list.includes('rapor_keseharian');

  return [
    hasPaketAlquran && {
      id: 'alquran',
      label: "Al-Qur'an",
      href: isV2 ? '/guru/input-nilai/tahfiz-v2' : '/guru/input-nilai/tahfiz',
      icon: 'bookOpen'
    },
    hasDiniyah && {
      id: 'diniyah',
      label: 'Diniyah',
      href: '/guru/input-nilai/diniyah',
      icon: 'book'
    },
    hasKeseharian && {
      id: 'keseharian',
      label: 'Keseharian',
      href: '/guru/input-nilai/keseharian',
      icon: 'smile'
    }
  ].filter(Boolean);
}

/**
 * Menentukan rute tujuan utama ketika membuka halaman indeks /guru/input-nilai.
 * @param {Record<string, unknown> | null | undefined} aksesMap
 * @param {Array<{ id?: number | string, fitur?: unknown }>} sekolahList
 * @param {string | number | null | undefined} activeSekolahId
 * @returns {{ href: string, label: string } | null}
 */
export function resolveDefaultInputNilaiTarget(aksesMap, sekolahList, activeSekolahId) {
  const fiturGuru = getAksesForSekolah(aksesMap, activeSekolahId);
  if (!fiturGuru) return null;

  const tabs = getInputNilaiTabs(fiturGuru, sekolahList, activeSekolahId);
  if (tabs.length > 0) {
    return { href: tabs[0].href, label: tabs[0].label };
  }
  return { href: '/guru', label: 'Beranda Guru' };
}
