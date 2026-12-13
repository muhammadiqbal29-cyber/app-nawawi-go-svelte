import { SvelteSet } from 'svelte/reactivity';
import { toastStore } from './toast.svelte.js';
import { ensureSyncQueueStorageSpace, isQuotaError } from './offlineCacheStorage.js';
import {
  SYNC_FETCH_TIMEOUT_MS,
  computeRetryBackoffMs,
  fetchWithTimeout,
  findNextReadyQueueItem,
  getQueueLaneKey,
  upsertQueueItem
} from './syncQueueCore.js';

class SyncManager {
  queue = $state([]);
  isOffline = $state(false);
  isSyncing = $state(false);
  lastError = $state(null);
  isUnauthorized = $state(false);
  consecutiveErrors = $state(0);

  activeItemId = null;
  nextRetryAt = 0;
  laneBackoff = new Map();
  ackListeners = new Set();
  drainWaiters = new Set();

  constructor() {
    if (typeof window !== 'undefined') {
      this.isOffline = !navigator.onLine;

      window.addEventListener('online', () => {
        this.isOffline = false;
        this.resetBackoff();
        this.processQueue();
      });

      window.addEventListener('offline', () => {
        this.isOffline = true;
      });

      // Wake up from sleep/tab switch and flush immediately
      document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible') {
          this.isOffline = typeof navigator !== 'undefined' ? !navigator.onLine : false;
          if (!this.isOffline && !this.isUnauthorized && this.queue.length > 0) {
            this.resetBackoff();
            this.processQueue();
          }
        }
      });

      window.addEventListener('beforeunload', (e) => {
        if (this.queue.length > 0) {
          e.preventDefault();
          e.returnValue = 'Anda memiliki data yang belum tersimpan ke server. Yakin ingin keluar?';
        }
      });

      const stored = localStorage.getItem('siakad_sync_queue');
      if (stored) {
        try {
          const parsed = JSON.parse(stored);
          this.queue = Array.isArray(parsed) ? parsed : [];
        } catch {
          this.queue = [];
        }
      }

      setInterval(() => {
        if (typeof navigator !== 'undefined') {
          this.isOffline = !navigator.onLine;
        }
        if (
          !this.isOffline &&
          !this.isSyncing &&
          !this.isUnauthorized &&
          this.queue.length > 0 &&
          Date.now() >= this.nextRetryAt
        ) {
          this.processQueue();
        }
      }, 2000);
    }
  }

  subscribeAck(listener) {
    if (typeof listener !== 'function') return () => {};
    this.ackListeners.add(listener);
    return () => {
      this.ackListeners.delete(listener);
    };
  }

  emitAck(event) {
    for (const listener of this.ackListeners) {
      try {
        listener(event);
      } catch (err) {
        console.error('Sync ack listener error:', err);
      }
    }
  }

  resolveDrainWaiters() {
    if (this.drainWaiters.size === 0) return;
    for (const resolve of this.drainWaiters) {
      resolve(this.queue.length === 0);
    }
    this.drainWaiters.clear();
  }

  hasPendingMatch(predicate) {
    if (typeof predicate !== 'function') return false;
    return this.queue.some((item) => predicate(item));
  }

  saveQueue() {
    if (typeof window !== 'undefined') {
      const serialized = JSON.stringify(this.queue);
      try {
        localStorage.setItem('siakad_sync_queue', serialized);
      } catch (err) {
        if (isQuotaError(err)) {
          ensureSyncQueueStorageSpace('siakad_sync_queue');
          try {
            localStorage.setItem('siakad_sync_queue', serialized);
            return;
          } catch {
            // Fall through to user alert if storage stays completely exhausted
          }
          this.lastError = 'Memori perangkat penuh! Data cadangan lokal gagal disimpan.';
          toastStore.show(
            'Memori penyimpanan perangkat penuh. Harap hapus beberapa file agar nilai offline tidak hilang.',
            'error',
            7000
          );
        } else {
          this.lastError = 'Gagal menyimpan antrean lokal.';
        }
      }
    }
  }

  resetBackoff(lane = null) {
    if (lane) {
      this.laneBackoff.delete(lane);
      this.nextRetryAt = this.computeNextLaneRetryAt();
      if (this.laneBackoff.size === 0) {
        this.consecutiveErrors = 0;
      }
      return;
    }
    this.laneBackoff.clear();
    this.nextRetryAt = 0;
    this.consecutiveErrors = 0;
  }

  computeNextLaneRetryAt() {
    let earliest = 0;
    for (const entry of this.laneBackoff.values()) {
      if (entry?.retryAt > 0 && (earliest === 0 || entry.retryAt < earliest)) {
        earliest = entry.retryAt;
      }
    }
    return earliest;
  }

  enqueue(url, payload, options = {}) {
    const item = {
      id: Date.now() + Math.random().toString(36).substr(2, 9),
      url,
      payload,
      options,
      timestamp: Date.now()
    };

    this.queue = upsertQueueItem(this.queue, item, this.activeItemId);
    this.saveQueue();
    this.laneBackoff.delete(getQueueLaneKey(item));
    this.nextRetryAt = 0;
    this.processQueue();
    return item.id;
  }

  enqueueBatch(items) {
    if (!Array.isArray(items) || items.length === 0) return 0;
    let added = 0;
    for (const entry of items) {
      if (!entry || typeof entry.url !== 'string' || !entry.payload) continue;
      const item = {
        id: `${Date.now()}_${added}_${Math.random().toString(36).slice(2, 8)}`,
        url: entry.url,
        payload: entry.payload,
        options: entry.options || { method: 'POST' },
        timestamp: Date.now()
      };
      this.queue = upsertQueueItem(this.queue, item, this.activeItemId);
      this.laneBackoff.delete(getQueueLaneKey(item));
      added += 1;
    }
    if (added > 0) {
      this.saveQueue();
      this.isUnauthorized = false;
      this.resetBackoff();
      this.processQueue();
    }
    return added;
  }

  reloadFromStorage() {
    if (typeof window === 'undefined') return;
    const stored = localStorage.getItem('siakad_sync_queue');
    if (stored) {
      try {
        const parsed = JSON.parse(stored);
        this.queue = Array.isArray(parsed) ? parsed : [];
      } catch {
        this.queue = [];
      }
    } else {
      this.queue = [];
    }
    this.isUnauthorized = false;
    this.resetBackoff();
    if (this.queue.length > 0 && !this.isOffline) {
      this.processQueue();
    }
  }

  removeById(id) {
    const prevLen = this.queue.length;
    this.queue = this.queue.filter((item) => item.id !== id);
    if (this.queue.length !== prevLen) {
      this.saveQueue();
      return true;
    }
    return false;
  }

  removeMatching(predicate) {
    if (typeof predicate !== 'function') return 0;
    const prevLen = this.queue.length;
    this.queue = this.queue.filter((item) => !predicate(item));
    const removed = prevLen - this.queue.length;
    if (removed > 0) {
      this.saveQueue();
      if (this.queue.length === 0) {
        this.resolveDrainWaiters();
      }
    }
    return removed;
  }

  retrySync() {
    this.isUnauthorized = false;
    this.lastError = null;
    this.resetBackoff();
    if (typeof navigator !== 'undefined') {
      this.isOffline = !navigator.onLine;
    }
    return this.processQueue();
  }

  async flushWait(maxWaitMs = 1500) {
    if (typeof navigator !== 'undefined') {
      this.isOffline = !navigator.onLine;
    }
    if (this.queue.length === 0) return true;
    if (this.isOffline || this.isUnauthorized) return false;

    this.resetBackoff();
    this.processQueue();

    return new Promise((resolve) => {
      if (this.queue.length === 0) {
        resolve(true);
        return;
      }
      const timer = setTimeout(() => {
        this.drainWaiters.delete(onDone);
        resolve(this.queue.length === 0);
      }, maxWaitMs);

      const onDone = (drained) => {
        clearTimeout(timer);
        resolve(drained);
      };
      this.drainWaiters.add(onDone);
    });
  }

  async processQueue() {
    if (this.isSyncing || this.queue.length === 0 || this.isOffline || this.isUnauthorized) {
      if (this.queue.length === 0) {
        this.resolveDrainWaiters();
      }
      return;
    }

    const fetchFn =
      typeof window !== 'undefined' && typeof window.fetch === 'function'
        ? window.fetch.bind(window)
        : globalThis.fetch;
    if (typeof fetchFn !== 'function') return;

    this.isSyncing = true;
    this.lastError = null;
    const blockedLanes = new SvelteSet();

    try {
      while (this.queue.length > 0) {
        if (this.isOffline || this.isUnauthorized) break;
        const item = findNextReadyQueueItem(this.queue, blockedLanes, this.laneBackoff);
        if (!item) break;
        const lane = getQueueLaneKey(item);
        this.activeItemId = item.id;

        try {
          const fetchOptions = {
            method: item.options?.method || 'POST',
            headers: { 'Content-Type': 'application/json', ...item.options?.headers },
            body: JSON.stringify(item.payload),
            credentials: 'include'
          };

          const res = await fetchWithTimeout(fetchFn, item.url, fetchOptions, SYNC_FETCH_TIMEOUT_MS);

          if (res.status === 401 || res.status === 403) {
            this.isUnauthorized = true;
            this.lastError = 'Sesi berakhir. Harap login kembali.';
            this.emitAck({
              id: item.id,
              ok: false,
              dropped: false,
              status: res.status,
              url: item.url,
              payload: item.payload,
              method: fetchOptions.method,
              error: this.lastError
            });
            break;
          }

          if (res.status === 429) {
            this.consecutiveErrors += 1;
            this.nextRetryAt = Date.now() + computeRetryBackoffMs(this.consecutiveErrors);
            this.lastError = 'Terlalu banyak permintaan. Mencoba ulang otomatis...';
            this.emitAck({
              id: item.id,
              ok: false,
              dropped: false,
              status: 429,
              url: item.url,
              payload: item.payload,
              method: fetchOptions.method,
              error: this.lastError
            });
            break;
          }

          if (res.ok) {
            let data = null;
            try {
              data = await res.json();
            } catch {
              data = null;
            }
            this.removeById(item.id);
            this.laneBackoff.delete(lane);
            if (this.laneBackoff.size === 0) {
              this.consecutiveErrors = 0;
              this.nextRetryAt = 0;
              this.lastError = null;
            } else {
              this.nextRetryAt = this.computeNextLaneRetryAt();
            }
            this.emitAck({
              id: item.id,
              ok: true,
              dropped: false,
              status: res.status,
              url: item.url,
              payload: item.payload,
              method: fetchOptions.method,
              data
            });
          } else if (res.status >= 400 && res.status < 500) {
            let serverMsg = `Data ditolak server (${res.status}).`;
            try {
              const errJson = await res.json();
              if (errJson?.message || errJson?.error) {
                serverMsg = errJson.message || errJson.error;
              }
            } catch {
              // ignore non-json body
            }
            this.lastError = serverMsg;
            this.laneBackoff.delete(lane);
            this.consecutiveErrors = this.laneBackoff.size === 0 ? 0 : this.consecutiveErrors;
            this.nextRetryAt = this.computeNextLaneRetryAt();
            toastStore.show(`Gagal sinkronisasi ke server: ${serverMsg}`, 'error', 6000);
            this.removeById(item.id);
            this.emitAck({
              id: item.id,
              ok: false,
              dropped: true,
              status: res.status,
              url: item.url,
              payload: item.payload,
              method: fetchOptions.method,
              error: serverMsg
            });
          } else {
            const laneErrors = (this.laneBackoff.get(lane)?.consecutiveErrors || 0) + 1;
            const retryAt = Date.now() + computeRetryBackoffMs(laneErrors);
            this.laneBackoff.set(lane, { consecutiveErrors: laneErrors, retryAt });
            blockedLanes.add(lane);
            this.consecutiveErrors += 1;
            this.nextRetryAt = this.computeNextLaneRetryAt();
            this.lastError = `Server sibuk (${res.status}). Mencoba ulang otomatis...`;
            this.emitAck({
              id: item.id,
              ok: false,
              dropped: false,
              status: res.status,
              url: item.url,
              payload: item.payload,
              method: fetchOptions.method,
              error: this.lastError
            });
            continue;
          }
        } catch (err) {
          const browserOffline = typeof navigator !== 'undefined' && navigator.onLine === false;
          this.isOffline = browserOffline;
          if (browserOffline) {
            this.lastError = 'Perangkat sedang offline. Menunggu koneksi...';
          } else {
            const laneErrors = (this.laneBackoff.get(lane)?.consecutiveErrors || 0) + 1;
            const retryAt = Date.now() + computeRetryBackoffMs(laneErrors);
            this.laneBackoff.set(lane, { consecutiveErrors: laneErrors, retryAt });
            blockedLanes.add(lane);
            this.consecutiveErrors += 1;
            this.nextRetryAt = this.computeNextLaneRetryAt();
            this.lastError =
              err?.name === 'AbortError'
                ? 'Koneksi ke server lambat (timeout). Mencoba ulang otomatis...'
                : 'Gangguan jaringan sementara. Mencoba ulang otomatis...';
          }
          this.emitAck({
            id: item.id,
            ok: false,
            dropped: false,
            status: 0,
            url: item.url,
            payload: item.payload,
            method: item.options?.method || 'POST',
            error: this.lastError
          });
          if (browserOffline) break;
          continue;
        } finally {
          this.activeItemId = null;
        }

        await new Promise((r) => setTimeout(r, 150));
      }
    } finally {
      this.activeItemId = null;
      if (this.queue.length === 0) {
        this.resetBackoff();
      } else if (this.laneBackoff.size > 0 && this.nextRetryAt === 0) {
        this.nextRetryAt = this.computeNextLaneRetryAt();
      }
      this.isSyncing = false;
      this.resolveDrainWaiters();
    }
  }
}

export const syncManager = new SyncManager();
