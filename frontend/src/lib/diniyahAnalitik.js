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
 * Mengevaluasi paket dan izin modul Analitik Terpadu yang tersedia bagi guru pada jenjang aktif.
 */
export function resolveAnalitikAccess(selectedSekolah, aksesMap, role) {
  const schoolFitur = selectedSekolah ? parseFiturList(selectedSekolah.fitur) : [];
  const hasSchoolId = selectedSekolah && selectedSekolah.id != null;
  const hasKey =
    !hasSchoolId ||
    Object.prototype.hasOwnProperty.call(aksesMap || {}, selectedSekolah.id) ||
    Object.prototype.hasOwnProperty.call(aksesMap || {}, String(selectedSekolah.id));

  if (hasSchoolId && !hasKey) {
    return {
      aksesLoaded: false,
      hasAnyAnalitik: true,
      hasCombinedAlquran: true,
      allowedModules: ['diniyah', 'tahsin', 'tahfiz', 'keseharian'],
      moduleSet: { diniyah: true, tahsin: true, tahfiz: true, keseharian: true }
    };
  }

  const userFitur = hasSchoolId
    ? aksesMap?.[selectedSekolah.id] || aksesMap?.[String(selectedSekolah.id)] || []
    : [];

  const extractSet = (list) => {
    const set = { diniyah: false, tahsin: false, tahfiz: false, keseharian: false };
    for (const raw of list) {
      const f = String(raw || '').toLowerCase().trim();
      if (f === 'input_diniyah' || f.includes('diniyah')) set.diniyah = true;
      if (f === 'paket_alquran') {
        set.tahsin = true;
        set.tahfiz = true;
      }
      if (f === 'input_tahsin' || f === 'input_tahsin_v2') set.tahsin = true;
      if (f === 'input_tahfiz' || f === 'input_tahfiz_v2' || f === 'input_tasmi' || f === 'input_tasmi_v2') {
        set.tahfiz = true;
      }
      if (f === 'rapor_keseharian' || f.includes('keseharian')) set.keseharian = true;
    }
    return set;
  };

  const schoolSet = hasSchoolId ? extractSet(schoolFitur) : { diniyah: true, tahsin: true, tahfiz: true, keseharian: true };
  const userSet = role === 'admin' || role === 'superadmin' ? schoolSet : extractSet(userFitur);

  const moduleSet = {
    diniyah: schoolSet.diniyah && userSet.diniyah,
    tahsin: schoolSet.tahsin && userSet.tahsin,
    tahfiz: schoolSet.tahfiz && userSet.tahfiz,
    keseharian: schoolSet.keseharian && userSet.keseharian
  };
  const allowedModules = ['diniyah', 'tahsin', 'tahfiz', 'keseharian'].filter((k) => moduleSet[k]);

  return {
    aksesLoaded: true,
    hasAnyAnalitik: allowedModules.length > 0,
    hasCombinedAlquran: Boolean(moduleSet.tahsin && moduleSet.tahfiz),
    allowedModules,
    moduleSet
  };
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
    remidi_pts: row?.remidi_pts != null ? Number(row.remidi_pts) : null,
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
