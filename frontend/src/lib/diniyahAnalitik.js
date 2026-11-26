/**
 * Utilitas bersama untuk modul Analitik Diniyah (akses fitur, normalisasi data, dan error API).
 */

/**
 * Mengurai daftar fitur sekolah baik berbentuk array maupun JSON string.
 * @param {unknown} raw
 * @returns {string[]}
 */
export function parseFiturList(raw) {
  if (Array.isArray(raw)) {
    return raw.map((item) => String(item));
  }
  if (typeof raw === 'string' && raw.trim() !== '') {
    try {
      const parsed = JSON.parse(raw);
      return Array.isArray(parsed) ? parsed.map((item) => String(item)) : [];
    } catch {
      return [];
    }
  }
  return [];
}

/**
 * Memeriksa apakah daftar fitur mencakup modul Diniyah (`input_diniyah` atau varian `diniyah`).
 * @param {string[]} fiturList
 * @returns {boolean}
 */
export function hasDiniyahFeature(fiturList) {
  return Array.isArray(fiturList) && fiturList.some((f) => String(f).toLowerCase().includes('diniyah'));
}

/**
 * Mengevaluasi status akses Analitik Diniyah pada jenjang sekolah terpilih.
 */
export function resolveDiniyahAccess(selectedSekolah, aksesMap, role) {
  if (!selectedSekolah) {
    return { aksesLoaded: true, hasDiniyahAccess: true };
  }
  const hasKey =
    Object.prototype.hasOwnProperty.call(aksesMap || {}, selectedSekolah.id) ||
    Object.prototype.hasOwnProperty.call(aksesMap || {}, String(selectedSekolah.id));
  if (!hasKey) {
    return { aksesLoaded: false, hasDiniyahAccess: true };
  }

  const schoolFitur = parseFiturList(selectedSekolah.fitur);
  const userFitur = aksesMap?.[selectedSekolah.id] || aksesMap?.[String(selectedSekolah.id)] || [];
  const schoolSupports = hasDiniyahFeature(schoolFitur) || hasDiniyahFeature(userFitur);
  const actorAllowed = role === 'admin' || hasDiniyahFeature(userFitur);

  return {
    aksesLoaded: true,
    hasDiniyahAccess: schoolSupports && actorAllowed
  };
}

/**
 * Menormalkan label tingkat agar pengelompokan dan pencocokan parameter URL konsisten.
 * @param {unknown} val
 * @returns {string}
 */
export function normalizeTingkat(val) {
  const cleaned = String(val ?? '').trim();
  if (!cleaned || cleaned === '-') return 'Belum ada Kelas';
  return cleaned;
}

/**
 * Menormalkan satu baris skor Diniyah dari endpoint dashboard agar tipe numerik selalu valid.
 * @param {Record<string, any>} row
 */
export function normalizeDiniyahRow(row) {
  return {
    ...row,
    id: Number(row?.id) || 0,
    kelas_id: Number(row?.kelas_id) || 0,
    tingkat: normalizeTingkat(row?.tingkat),
    tingkat_level: Number(row?.tingkat_level) || 0,
    rombel: row?.rombel && String(row.rombel).trim() !== '' ? String(row.rombel).trim() : '-',
    mapel: row?.mapel && String(row.mapel).trim() !== '' ? String(row.mapel).trim() : 'Tanpa Mapel',
    rata_uh: Number(row?.rata_uh) || 0,
    murni_pts: Number(row?.murni_pts) || 0,
    na_pts: Number(row?.na_pts) || 0,
    pas: Number(row?.pas) || 0,
    nilai: Number(row?.nilai) || 0
  };
}

/**
 * Mengambil pesan error dari respons API JSON jika tersedia.
 * @param {Response} res
 * @param {string} fallbackMessage
 * @returns {Promise<string>}
 */
export async function extractApiError(res, fallbackMessage) {
  try {
    const body = await res.json();
    if (body?.message) return body.message;
    if (body?.error) return body.error;
  } catch {
    // Abaikan respons error non-JSON
  }
  return fallbackMessage;
}
