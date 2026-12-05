import { hasScoredSambungAyat } from '../rapor/raporUtils.js';

export const TAHFIZ_V1_FIELDS = ['hafalan', 'kelancaran', 'mad', 'tajwid', 'makharijulHuruf'];
export const TAHFIZ_V2_FIELDS = ['kelancaran', 'tajwid', 'makharijulHuruf'];

export function isScoreFilled(value) {
  return value !== '' && value !== null && value !== undefined;
}

export function isRowComplete(row, fields) {
  return fields.every((field) => isScoreFilled(row?.[field]));
}

export function hasRowAnyScore(row, fields) {
  return fields.some((field) => isScoreFilled(row?.[field]));
}

function isDetailV1Complete(d) {
  return (
    d &&
    d.skor_hafalan != null &&
    d.skor_kelancaran != null &&
    d.skor_mad != null &&
    d.skor_tajwid != null &&
    d.skor_makharijul_huruf != null
  );
}

function hasDetailV1AnyScore(d) {
  return (
    d &&
    (d.skor_hafalan != null ||
      d.skor_kelancaran != null ||
      d.skor_mad != null ||
      d.skor_tajwid != null ||
      d.skor_makharijul_huruf != null)
  );
}

function isDetailV2Complete(d) {
  return (
    d &&
    d.skor_kelancaran != null &&
    d.skor_tajwid != null &&
    d.skor_makharijul_huruf != null
  );
}

function hasDetailV2AnyScore(d) {
  return (
    d &&
    (d.skor_kelancaran != null || d.skor_tajwid != null || d.skor_makharijul_huruf != null)
  );
}

export function getTahfizV1StudentStatus(details, nilaiHeader = null) {
  if (Array.isArray(details)) {
    if (details.some(isDetailV1Complete)) return 'graded';
    if (details.some(hasDetailV1AnyScore)) return 'draft';
    return 'ungraded';
  }
  return Number(nilaiHeader?.jumlah_materi || 0) > 0 ? 'graded' : 'ungraded';
}

export function getTahfizV2StudentStatus(details, sambungAyat, nilaiHeader = null) {
  const hasSambung = hasScoredSambungAyat(sambungAyat);
  if (Array.isArray(details)) {
    if (hasSambung || details.some(isDetailV2Complete)) return 'graded';
    if (details.some(hasDetailV2AnyScore)) return 'draft';
    return 'ungraded';
  }
  if (hasSambung) return 'graded';
  return Number(nilaiHeader?.jumlah_materi || 0) > 0 ? 'graded' : 'ungraded';
}

export function hasPendingDetailInQueue(queue, endpointSegment, siswaId, jenisPenilaian, namaMateri) {
  if (!Array.isArray(queue) || queue.length === 0) return false;
  return queue.some(
    (item) =>
      typeof item?.url === 'string' &&
      item.url.includes(endpointSegment) &&
      Number(item.payload?.siswa_id) === Number(siswaId) &&
      (!jenisPenilaian || item.payload?.jenis_penilaian === jenisPenilaian) &&
      item.payload?.nama_materi === namaMateri
  );
}

export function hasPendingJuzInQueue(queue, endpointSegment, siswaId, jenisPenilaian) {
  if (!Array.isArray(queue) || queue.length === 0) return false;
  return queue.some(
    (item) =>
      typeof item?.url === 'string' &&
      item.url.includes(endpointSegment) &&
      Number(item.payload?.siswa_id) === Number(siswaId) &&
      (!jenisPenilaian || item.payload?.jenis_penilaian === jenisPenilaian)
  );
}

export function flushDebounceTimers(timersMap, onFlushKey) {
  if (!timersMap || typeof timersMap.entries !== 'function') return;
  const entries = Array.from(timersMap.entries());
  for (const [key, entry] of entries) {
    if (entry && typeof entry === 'object' && 'timer' in entry) {
      clearTimeout(entry.timer);
      timersMap.delete(key);
      if (typeof entry.flush === 'function') {
        entry.flush();
      } else if (typeof onFlushKey === 'function') {
        onFlushKey(key);
      }
    } else if (entry) {
      clearTimeout(entry);
      timersMap.delete(key);
      if (typeof onFlushKey === 'function') {
        onFlushKey(key);
      }
    }
  }
}

export async function flushAndLeaveSheet({ flushFn, syncManager, navigateFn, maxWaitMs = 1500 }) {
  if (typeof flushFn === 'function') {
    flushFn();
  }
  if (syncManager && typeof syncManager.flushWait === 'function') {
    try {
      await syncManager.flushWait(maxWaitMs);
    } catch {
      // Tetap lanjut navigasi agar guru tidak terjebak di halaman
    }
  }
  if (typeof navigateFn === 'function') {
    navigateFn();
  }
}

export function setupSheetLifecycleListeners({ flushFn }) {
  if (typeof window === 'undefined' || typeof document === 'undefined') {
    return () => {};
  }

  const handleVisibility = () => {
    if (document.visibilityState === 'hidden' && typeof flushFn === 'function') {
      flushFn();
    }
  };
  const handlePageHide = () => {
    if (typeof flushFn === 'function') {
      flushFn();
    }
  };

  document.addEventListener('visibilitychange', handleVisibility);
  window.addEventListener('pagehide', handlePageHide);

  return () => {
    document.removeEventListener('visibilitychange', handleVisibility);
    window.removeEventListener('pagehide', handlePageHide);
  };
}

export function getLoadedDetailStatus(complete, anyScore) {
  if (complete) return 'Tersimpan';
  if (anyScore) return 'Draft (belum lengkap)';
  return '';
}

export function getPostEnqueueRowStatus(syncManager, complete, anyScore) {
  if (syncManager?.isOffline) {
    return anyScore ? 'Tersimpan di HP (Offline)' : 'Menunggu sinkron (Offline)';
  }
  if (!complete && anyScore) return 'Mengirim draft...';
  return 'Mengirim...';
}

export function getAckRowStatus(evt, complete, anyScore, isOffline = false) {
  if (evt?.ok) {
    if (complete) return '✓ Tersimpan';
    if (anyScore) return 'Draft (belum lengkap)';
    return '';
  }
  if (evt?.dropped) return 'Gagal dikirim';
  return isOffline ? 'Tersimpan di HP (Offline)' : 'Menunggu kirim ulang...';
}

export function isRowSavedTag(saveStatus) {
  return (
    saveStatus === '✓ Tersimpan' ||
    saveStatus === 'Tersimpan' ||
    saveStatus === 'Tersimpan (Auto)'
  );
}

export function isRowBusyStatus(saveStatus) {
  return (
    saveStatus === 'Menunggu...' ||
    saveStatus === 'Menyimpan...' ||
    saveStatus === 'Mengirim...' ||
    saveStatus === 'Mengirim draft...'
  );
}
