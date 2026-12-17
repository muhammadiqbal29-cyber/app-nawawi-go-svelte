import { normalizePredicateRuleLabel } from './alquranCatatanUtils.js';

const FALLBACK_DINIYAH_TEMPLATES = [
  {
    min: 90,
    predikat: 'Mumtaz',
    text: 'Alhamdulillah, pencapaian yang sangat baik dalam pelajaran Diniyah. Pertahankan dan tingkatkan terus belajarnya.'
  },
  {
    min: 80,
    predikat: 'Jayyid Jiddan',
    text: 'Pencapaian yang baik dalam pelajaran Diniyah. Terus semangat belajar dan murajaah.'
  },
  {
    min: 70,
    predikat: 'Jayyid',
    text: 'Pencapaian cukup baik. Tingkatkan lagi kefokusan dan semangat belajarnya.'
  },
  {
    min: 60,
    predikat: 'Maqbul',
    text: 'Perlu bimbingan dan motivasi lebih dalam belajar Diniyah. Tetap semangat dan jangan menyerah.'
  },
  {
    min: 0,
    predikat: "Dha'if",
    text: 'Perlu bimbingan dan motivasi lebih dalam belajar Diniyah. Tetap semangat dan jangan menyerah.'
  }
];

function fallbackPredicateByScore(score) {
  const rounded = Math.round(Number(score || 0));
  for (const tier of FALLBACK_DINIYAH_TEMPLATES) {
    if (rounded >= tier.min) return tier.predikat;
  }
  return "Dha'if";
}

function fallbackTextByScore(score) {
  const rounded = Math.round(Number(score || 0));
  for (const tier of FALLBACK_DINIYAH_TEMPLATES) {
    if (rounded >= tier.min) return tier.text;
  }
  return FALLBACK_DINIYAH_TEMPLATES[FALLBACK_DINIYAH_TEMPLATES.length - 1].text;
}

/**
 * Cek apakah satu entri mapel Diniyah benar-benar memiliki nilai yang sudah diisi guru.
 * Baris all-zero (misal hasil hapus nilai di grid) tidak dihitung sebagai mapel bernilai.
 *
 * @param {any} mn
 * @returns {boolean}
 */
export function isScoredDiniyahMapel(mn) {
  const n = mn?.nilai;
  if (!n || typeof n.nilai_rapor !== 'number' || !Number.isFinite(n.nilai_rapor)) {
    return false;
  }
  return (
    n.nilai_rapor > 0 ||
    Number(n.rata_uh || 0) > 0 ||
    Number(n.murni_pts || 0) > 0 ||
    Number(n.na_pts || 0) > 0 ||
    Number(n.pas || 0) > 0
  );
}

/**
 * Cari item kriteria Diniyah untuk rata-rata nilai.
 * Mencocokkan batas eksak terlebih dulu lalu fallback ke nilai terbulat agar angka desimal
 * (mis. 89.5 di antara max 89 dan min 90) tidak jatuh keluar dari seluruh kriteria.
 *
 * @param {number} score
 * @param {Array<any>} [kriteriaArray=[]]
 * @returns {any | null}
 */
export function resolveDiniyahKriteriaItem(score, kriteriaArray = []) {
  const numeric = Number(score);
  if (!Number.isFinite(numeric) || !Array.isArray(kriteriaArray) || kriteriaArray.length === 0) {
    return null;
  }

  for (const k of kriteriaArray) {
    if (numeric >= Number(k.min) && numeric <= Number(k.max)) {
      return k;
    }
  }

  const rounded = Math.round(numeric);
  for (const k of kriteriaArray) {
    if (rounded >= Number(k.min) && rounded <= Number(k.max)) {
      return k;
    }
  }

  return null;
}

/**
 * Hitung label predikat dan seluruh kunci pencocokan Bank Catatan Diniyah
 * (mencakup label Arab-Latin seperti Mumtaz serta label Indonesia/Arab dari konfigurasi unit).
 *
 * @param {number} score
 * @param {Array<any>} [kriteriaArray=[]]
 * @param {boolean} [hasNilai=true]
 * @returns {{ predikat: string, canonical: string, matchKeys: string[] }}
 */
export function resolveDiniyahPredicateCandidates(score, kriteriaArray = [], hasNilai = true) {
  if (!hasNilai) {
    return { predikat: '', canonical: '', matchKeys: [] };
  }

  const matched = resolveDiniyahKriteriaItem(score, kriteriaArray);
  const rawSources = matched
    ? [matched.arab, matched.indo]
    : [fallbackPredicateByScore(score)];

  let canonical = '';
  const keys = new Set();

  for (const src of rawSources) {
    const trimmed = String(src || '').trim();
    if (!trimmed) continue;
    keys.add(trimmed.toLowerCase());
    const norm = normalizePredicateRuleLabel(trimmed);
    if (norm) {
      if (!canonical) canonical = norm;
      keys.add(norm.toLowerCase());
    }
  }

  if (!canonical && matched) {
    canonical = fallbackPredicateByScore(score);
  }

  const predikat = canonical || String(matched?.indo || matched?.arab || '').trim() || fallbackPredicateByScore(score);
  return {
    predikat,
    canonical: canonical || predikat,
    matchKeys: Array.from(keys)
  };
}

/**
 * Ringkas nilai Diniyah seorang siswa dari respons /rapor-diniyah-masal untuk kebutuhan catatan masal.
 *
 * @param {any} item
 * @param {Array<any>} [kriteriaArray=[]]
 * @param {Record<number, string>} [existingCatatanMap={}]
 * @returns {any}
 */
export function summarizeSiswaDiniyahScores(item, kriteriaArray = [], existingCatatanMap = {}) {
  const mapelNilai = Array.isArray(item?.mapel_nilai) ? item.mapel_nilai : [];
  let total = 0;
  let count = 0;
  let highestMapel = null;
  let lowestMapel = null;

  for (const mn of mapelNilai) {
    if (!isScoredDiniyahMapel(mn)) continue;
    const nr = mn.nilai.nilai_rapor;
    total += nr;
    count++;
    if (!highestMapel || nr > highestMapel.nilai.nilai_rapor) highestMapel = mn;
    if (!lowestMapel || nr < lowestMapel.nilai.nilai_rapor) lowestMapel = mn;
  }

  const hasNilai = count > 0;
  const rataRata = hasNilai ? total / count : 0;
  const predInfo = resolveDiniyahPredicateCandidates(rataRata, kriteriaArray, hasNilai);
  const siswaId = item?.siswa?.id;
  const initialCatatan = existingCatatanMap?.[siswaId] || '';

  return {
    siswa_id: siswaId,
    nama: item?.siswa?.nama_lengkap || '',
    nisn: item?.siswa?.nisn || '',
    hasNilai,
    jumlahMapel: count,
    rata_rata: rataRata,
    mapelTertinggi: highestMapel,
    mapelTerendah: lowestMapel,
    catatan: initialCatatan,
    savedCatatan: initialCatatan,
    predikat: predInfo.predikat,
    predicateMatchKeys: predInfo.matchKeys
  };
}

/**
 * Generate teks catatan otomatis untuk satu siswa Diniyah menggunakan Bank Catatan Admin
 * (serta mengganti placeholder [MAPEL_TERTINGGI] dan [MAPEL_TERENDAH]).
 * Siswa yang belum memiliki nilai dipertahankan catatannya agar tidak dilabeli predikat terbawah.
 *
 * @param {any} student
 * @param {Array<any>} [bankCatatanList=[]]
 * @param {{ kriteriaPenilaian?: Array<any>, pickRandom?: () => number }} [options={}]
 * @returns {{ updated: boolean, catatan: string }}
 */
export function generateDiniyahCatatanForStudent(student, bankCatatanList = [], options = {}) {
  if (!student?.hasNilai) {
    return { updated: false, catatan: student?.catatan || '' };
  }

  const { kriteriaPenilaian = [], pickRandom = Math.random } = options;
  const predInfo = resolveDiniyahPredicateCandidates(student.rata_rata, kriteriaPenilaian, true);
  const matchKeys = new Set(
    (predInfo.matchKeys.length > 0 ? predInfo.matchKeys : student.predicateMatchKeys || []).map((k) =>
      String(k || '').trim().toLowerCase()
    )
  );

  const bank = Array.isArray(bankCatatanList) ? bankCatatanList : [];
  const matchingBank = bank.filter((b) => {
    const raw = String(b?.predikat || '').trim().toLowerCase();
    const norm = normalizePredicateRuleLabel(b?.predikat || '').toLowerCase();
    return (raw && matchKeys.has(raw)) || (norm && matchKeys.has(norm));
  });

  let cat;
  if (matchingBank.length > 0) {
    const rawIdx = Math.floor(Number(pickRandom() || 0) * matchingBank.length);
    const safeIdx = Math.min(matchingBank.length - 1, Math.max(0, rawIdx));
    cat = matchingBank[safeIdx]?.teks_catatan || '';
  } else {
    cat = fallbackTextByScore(student.rata_rata);
  }

  if (cat) {
    const mapelTertinggi = student.mapelTertinggi?.mapel?.nama_mapel || '-';
    const mapelTerendah = student.mapelTerendah?.mapel?.nama_mapel || '-';
    cat = cat
      .replaceAll('[MAPEL_TERTINGGI]', mapelTertinggi)
      .replaceAll('[MAPEL_TERENDAH]', mapelTerendah);
  }

  return { updated: true, catatan: cat };
}
