const REGENERABLE_CACHE_PREFIXES = [
  'siakad_offline_materi_tahfiz_',
  'siakad_offline_indikator_tahfiz_',
  'siakad_offline_kelas_',
  'siakad_offline_tahfiz_kelas_',
  'siakad_offline_tasmi_kelas_',
  'siakad_offline_diniyah_mapel_kelas_',
  'siakad_offline_keseharian_indikator_',
  'siakad_offline_sekolahList',
  'siakad_offline_aksesMap',
  'siakad_offline_tahunList',
  'siakad_offline_guru_profil'
];

function isQuotaError(error) {
  return Boolean(
    error &&
      (error.name === 'QuotaExceededError' || error.code === 22 || error.code === 1014)
  );
}

/**
 * Drop only read-only caches which can be downloaded again. Drafts, saved
 * detail snapshots, and the sync queue are intentionally left untouched.
 */
export function purgeRegenerableOfflineCaches(exceptKey = '') {
  if (typeof window === 'undefined' || !window.localStorage) return 0;
  let removed = 0;
  try {
    const keys = [];
    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i);
      if (
        key &&
        key !== exceptKey &&
        REGENERABLE_CACHE_PREFIXES.some((prefix) => key.startsWith(prefix))
      ) {
        keys.push(key);
      }
    }
    for (const key of keys) {
      localStorage.removeItem(key);
      removed++;
    }
  } catch {
    // Cache cleanup must never stop the grading screen from opening.
  }
  return removed;
}

/** Save a regenerable cache without allowing browser storage limits to break input. */
export function safeSetOfflineCache(key, value) {
  if (typeof window === 'undefined' || !window.localStorage) return false;
  try {
    localStorage.setItem(key, value);
    return true;
  } catch (error) {
    if (!isQuotaError(error)) return false;
  }

  purgeRegenerableOfflineCaches(key);
  try {
    localStorage.setItem(key, value);
    return true;
  } catch {
    // Offline caching is optional; grading and queued writes remain available.
    return false;
  }
}
