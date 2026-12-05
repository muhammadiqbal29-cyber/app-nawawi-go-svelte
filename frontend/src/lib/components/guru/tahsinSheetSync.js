import { syncManager } from '$lib/syncManager.svelte.js';
import {
  flushAndLeaveSheet,
  flushDebounceTimers,
  getPendingTahsinDetailMap,
  getPendingTahsinJilid,
  setupSheetLifecycleListeners
} from './tahfizSyncHelpers.js';

/**
 * Controller sinkronisasi serial untuk lembar input Tahsin (V1 & V2).
 * Semua pengiriman nilai indikator & perubahan jilid masuk ke FIFO queue syncManager
 * agar tidak ada POST paralel untuk siswa yang sama.
 */
export function createTahsinSheetSync({
  apiUrl,
  getSiswaId,
  getJenisPenilaian,
  detailSegment,
  jilidSegment,
  onRowStatus,
  onGlobalStatus,
  onHeaderUpdate,
  onSnapshot
}) {
  const saveTimers = new Map();

  function matchesStudentQueueItem(item, segmentFilter = null) {
    if (!item || typeof item.url !== 'string') return false;
    if (segmentFilter) {
      if (!item.url.includes(segmentFilter)) return false;
    } else if (!item.url.includes(detailSegment) && !item.url.includes(jilidSegment)) {
      return false;
    }
    if (Number(item.payload?.siswa_id) !== Number(getSiswaId())) return false;
    const jp = getJenisPenilaian();
    if (jp && item.payload?.jenis_penilaian && item.payload.jenis_penilaian !== jp) {
      return false;
    }
    return true;
  }

  function hasAnyStudentQueuePending() {
    return syncManager.hasPendingMatch((item) => matchesStudentQueueItem(item));
  }

  function hasPendingForKode(kode) {
    return syncManager.hasPendingMatch(
      (item) => matchesStudentQueueItem(item, detailSegment) && item.payload?.kode === kode
    );
  }

  function enqueueScore(kode, payload) {
    const siswaId = getSiswaId();
    syncManager.enqueue(`${apiUrl}/api/guru/siswa/${siswaId}${detailSegment}`, payload, {
      method: 'POST'
    });
    onRowStatus?.(kode, syncManager.isOffline ? 'Tersimpan di HP (Offline)' : 'Mengirim...');
    onGlobalStatus?.(syncManager.isOffline ? 'Tersimpan (Lokal)' : 'Menyimpan...');
    onSnapshot?.();
  }

  function enqueueJilid(payload) {
    const siswaId = getSiswaId();
    syncManager.enqueue(`${apiUrl}/api/guru/siswa/${siswaId}${jilidSegment}`, payload, {
      method: 'POST'
    });
    onGlobalStatus?.(syncManager.isOffline ? 'Tersimpan (Lokal)' : 'Menyimpan Iqro...');
    onSnapshot?.();
  }

  function scheduleAutosave(indikator, payload) {
    onRowStatus?.(indikator.kode, 'Menunggu...');
    onGlobalStatus?.('Menunggu...');
    onSnapshot?.();

    const prev = saveTimers.get(indikator.kode);
    if (prev?.timer) {
      clearTimeout(prev.timer);
    }

    const flush = () => {
      saveTimers.delete(indikator.kode);
      enqueueScore(indikator.kode, payload);
    };

    const timer = setTimeout(flush, 400);
    saveTimers.set(indikator.kode, { timer, flush });
  }

  function flushPendingSaves() {
    flushDebounceTimers(saveTimers);
  }

  function cancelPendingTimers() {
    for (const [kode, entry] of saveTimers.entries()) {
      if (entry?.timer) clearTimeout(entry.timer);
      saveTimers.delete(kode);
    }
  }

  async function clearStudentQueueBeforeReset() {
    cancelPendingTimers();
    const activeInFlightForStudent = syncManager.queue.some(
      (item) => item.id === syncManager.activeItemId && matchesStudentQueueItem(item)
    );
    if (activeInFlightForStudent) {
      await syncManager.flushWait(1500);
    }
    syncManager.removeMatching((item) => matchesStudentQueueItem(item));
  }

  function applyPendingOverrides(scoreMap, currentJilid) {
    const siswaId = getSiswaId();
    const jenisPenilaian = getJenisPenilaian();
    const pendingDetails = getPendingTahsinDetailMap(
      syncManager.queue,
      detailSegment,
      siswaId,
      jenisPenilaian
    );
    const pendingJilid = getPendingTahsinJilid(
      syncManager.queue,
      jilidSegment,
      siswaId,
      jenisPenilaian
    );

    const nextJilid = pendingJilid != null ? pendingJilid : currentJilid;
    const nextScoreMap = { ...scoreMap };
    let restoredPending = pendingJilid != null;

    for (const [kode, payload] of pendingDetails.entries()) {
      restoredPending = true;
      nextScoreMap[kode] = payload.nilai === null || payload.nilai === undefined ? '' : payload.nilai;
      onRowStatus?.(
        kode,
        syncManager.isOffline ? 'Tersimpan di HP (Offline)' : 'Menunggu kirim ulang...'
      );
    }

    if (restoredPending) {
      onGlobalStatus?.(syncManager.isOffline ? 'Tersimpan (Lokal)' : 'Menunggu sinkron...');
    }

    return { scoreMap: nextScoreMap, selectedJilid: nextJilid, hasPending: restoredPending };
  }

  async function flushAndNavigate(navigateFn) {
    await flushAndLeaveSheet({ flushFn: flushPendingSaves, syncManager, navigateFn });
  }

  function mount() {
    const unsubscribeAck = syncManager.subscribeAck((evt) => {
      if (!matchesStudentQueueItem(evt)) return;

      const isDetail = evt.url?.includes(detailSegment);
      const isJilid = evt.url?.includes(jilidSegment);
      if (!isDetail && !isJilid) return;

      if (evt.ok && evt.data?.header) {
        onHeaderUpdate?.(evt.data.header);
      }

      if (isDetail && evt.payload?.kode) {
        const kode = evt.payload.kode;
        if (evt.ok) {
          if (!hasPendingForKode(kode)) {
            onRowStatus?.(kode, 'Tersimpan');
          }
        } else if (evt.dropped) {
          onRowStatus?.(kode, 'Gagal dikirim');
        } else {
          onRowStatus?.(
            kode,
            syncManager.isOffline ? 'Tersimpan di HP (Offline)' : 'Menunggu kirim ulang...'
          );
        }
      }

      if (evt.ok) {
        if (saveTimers.size === 0 && !hasAnyStudentQueuePending()) {
          onGlobalStatus?.('Tersimpan');
        }
      } else if (evt.dropped) {
        onGlobalStatus?.('Gagal menyimpan');
      } else {
        onGlobalStatus?.(syncManager.isOffline ? 'Tersimpan (Lokal)' : 'Menunggu sinkron...');
      }

      onSnapshot?.();
    });

    const cleanupLifecycle = setupSheetLifecycleListeners({ flushFn: flushPendingSaves });

    return () => {
      flushPendingSaves();
      unsubscribeAck();
      cleanupLifecycle();
    };
  }

  return {
    scheduleAutosave,
    enqueueJilid,
    flushPendingSaves,
    cancelPendingTimers,
    clearStudentQueueBeforeReset,
    applyPendingOverrides,
    flushAndNavigate,
    mount
  };
}
