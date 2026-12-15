const REGENERABLE_CACHE_PREFIXES = [
  'siakad_offline_materi_tahfiz_',
  'siakad_offline_indikator_tahfiz_',
  'siakad_offline_kelas_',
  'siakad_offline_tahfiz_kelas_',
  'siakad_offline_tahsin_kelas_',
  'siakad_offline_tasmi_kelas_',
  'siakad_offline_diniyah_mapel_kelas_',
  'siakad_offline_diniyah_dashboard_',
  'siakad_offline_analitik_',
  'siakad_offline_keseharian_indikator_',
  'siakad_offline_sekolahList',
  'siakad_offline_aksesMap',
  'siakad_offline_tahunList',
  'siakad_offline_guru_profil'
];

const SYNCED_DETAIL_CACHE_PREFIXES = [
  'siakad_offline_tahfiz_detail_',
  'siakad_offline_tasmi_detail_',
  'siakad_offline_tahsin_detail_',
  'siakad_offline_nilai_tahfiz_v1_rows_',
  'siakad_offline_tahfiz_v2_detail_',
  'siakad_offline_tasmi_v1_detail_',
  'siakad_offline_tasmi_v2_detail_'
];

export function isQuotaError(error) {
  return Boolean(
    error &&
      (error.name === 'QuotaExceededError' || error.code === 22 || error.code === 1014)
  );
}

function getPendingSyncStudentIds() {
  const pendingIds = new Set();
  try {
    const raw = localStorage.getItem('siakad_sync_queue');
    if (!raw) return pendingIds;
    const queue = JSON.parse(raw);
    if (!Array.isArray(queue)) return pendingIds;
    for (const item of queue) {
      if (item?.payload?.siswa_id != null) {
        pendingIds.add(String(item.payload.siswa_id));
      }
      if (typeof item?.url === 'string') {
        const match = item.url.match(/\/siswa\/(\d+)\b/);
        if (match?.[1]) pendingIds.add(match[1]);
      }
    }
  } catch {
    // Ignore malformed queue while freeing space
  }
  return pendingIds;
}

function extractDetailStudentId(key) {
  for (const prefix of SYNCED_DETAIL_CACHE_PREFIXES) {
    if (key.startsWith(prefix)) {
      const rest = key.slice(prefix.length);
      return rest.split('_')[0] || '';
    }
  }
  return '';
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

/**
 * Evict detail snapshots of students who have NO pending items in siakad_sync_queue.
 * Used only as a secondary fallback when regenerable list caches were not enough.
 */
export function purgeSyncedStudentDetailSnapshots(exceptKey = '') {
  if (typeof window === 'undefined' || !window.localStorage) return 0;
  let removed = 0;
  try {
    const pendingIds = getPendingSyncStudentIds();
    const exceptStudentId = exceptKey ? extractDetailStudentId(exceptKey) : '';
    const keys = [];
    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i);
      if (!key || key === exceptKey) continue;
      if (!SYNCED_DETAIL_CACHE_PREFIXES.some((prefix) => key.startsWith(prefix))) continue;
      const studentId = extractDetailStudentId(key);
      if (studentId && (pendingIds.has(studentId) || studentId === exceptStudentId)) {
        continue;
      }
      keys.push(key);
    }
    for (const key of keys) {
      localStorage.removeItem(key);
      removed++;
    }
  } catch {
    // Never throw from storage cleanup
  }
  return removed;
}

/** Free storage before retrying a critical siakad_sync_queue write. */
export function ensureSyncQueueStorageSpace(exceptKey = 'siakad_sync_queue') {
  const stage1 = purgeRegenerableOfflineCaches(exceptKey);
  const stage2 = purgeSyncedStudentDetailSnapshots(exceptKey);
  return stage1 + stage2;
}

/** Save a regenerable cache without allowing browser storage limits to break input. */
export function safeSetOfflineCache(key, value, options = {}) {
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
  } catch (error) {
    if (!options?.allowDetailEviction || !isQuotaError(error)) {
      return false;
    }
  }

  purgeSyncedStudentDetailSnapshots(key);
  try {
    localStorage.setItem(key, value);
    return true;
  } catch {
    // Offline caching is optional; grading and queued writes remain available.
    return false;
  }
}
