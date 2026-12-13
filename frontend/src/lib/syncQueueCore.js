export const SYNC_FETCH_TIMEOUT_MS = 12000;

export const QUEUE_DISTINCT_KEYS = [
  'mapel_diniyah_id',
  'indikator_id',
  'kode',
  'surah_id',
  'nama_materi',
  'tahap',
  'jenis_penilaian',
  'jilid',
  'tahun_ajaran_id',
  'semester_id',
  'jenis_pelanggaran_id',
  'jenis_iqob_id'
];

export function computeRetryBackoffMs(consecutiveErrors) {
  const errCount = Math.max(1, Number(consecutiveErrors) || 1);
  return Math.min(15000, 3000 * Math.pow(2, errCount - 1));
}

export function getQueueLaneKey(item) {
  if (item?.payload?.siswa_id != null && item.payload.siswa_id !== '') {
    return `siswa:${item.payload.siswa_id}`;
  }
  if (typeof item?.url === 'string') {
    const match = item.url.match(/\/siswa\/(\d+)\b/);
    if (match?.[1]) return `siswa:${match[1]}`;
    return `url:${item.url.split('?')[0]}`;
  }
  return 'default';
}

/**
 * Pick the next queued item eligible to run right now.
 * Preserves strict FIFO order per student/lane while allowing healthy lanes
 * to proceed ahead of a temporarily failing/backed-off lane.
 */
export function findNextReadyQueueItem(queue, blockedLanes, laneBackoff, now = Date.now()) {
  if (!Array.isArray(queue) || queue.length === 0) return null;
  for (const item of queue) {
    const lane = getQueueLaneKey(item);
    if (blockedLanes?.has(lane)) continue;
    const failure = laneBackoff?.get(lane);
    if (failure && failure.retryAt > now) {
      blockedLanes?.add(lane);
      continue;
    }
    return item;
  }
  return null;
}

/**
 * Menambahkan atau memperbarui item antrean secara aman.
 * Tidak pernah menimpa item yang sedang aktif dikirim (`activeItemId`)
 * agar edit terbaru guru tidak terhapus saat request sebelumnya selesai.
 */
export function upsertQueueItem(queue, item, activeItemId = null) {
  const nextQueue = Array.isArray(queue) ? [...queue] : [];
  const siswaId = item?.payload?.siswa_id;
  const allowDedupe = item?.options?.dedupe !== false;

  if (allowDedupe && siswaId) {
    for (let i = 0; i < nextQueue.length; i++) {
      const existing = nextQueue[i];
      if (existing.id === activeItemId) continue;
      if (existing.options?.dedupe === false) continue;
      if (existing.url !== item.url || existing.payload?.siswa_id !== siswaId) continue;

      let isDifferentRecord = false;
      for (const key of QUEUE_DISTINCT_KEYS) {
        if (item.payload?.[key] !== undefined && existing.payload?.[key] !== item.payload[key]) {
          isDifferentRecord = true;
          break;
        }
      }
      if (isDifferentRecord) continue;

      nextQueue[i] = item;
      return nextQueue;
    }
  }

  nextQueue.push(item);
  return nextQueue;
}

export async function fetchWithTimeout(fetchFn, url, options = {}, timeoutMs = SYNC_FETCH_TIMEOUT_MS) {
  const controller = typeof AbortController !== 'undefined' ? new AbortController() : null;
  let timeoutId = null;

  if (controller && timeoutMs > 0) {
    timeoutId = setTimeout(() => {
      controller.abort();
    }, timeoutMs);
  }

  try {
    const fetchOpts = controller ? { ...options, signal: controller.signal } : { ...options };
    return await fetchFn(url, fetchOpts);
  } finally {
    if (timeoutId !== null) {
      clearTimeout(timeoutId);
    }
  }
}
