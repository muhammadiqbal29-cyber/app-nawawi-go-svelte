import { toastStore } from './toast.svelte.js';

class SyncManager {
  queue = $state([]);
  isOffline = $state(false);
  isSyncing = $state(false);
  lastError = $state(null);
  isUnauthorized = $state(false);

  constructor() {
    if (typeof window !== 'undefined') {
      this.isOffline = !navigator.onLine;

      window.addEventListener('online', () => {
        this.isOffline = false;
        this.processQueue();
      });

      window.addEventListener('offline', () => {
        this.isOffline = true;
      });

      // 1. Advanced Stability: visibilitychange listener (wake up from sleep/background)
      document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible' && !this.isOffline && !this.isUnauthorized) {
          this.processQueue();
        }
      });

      // 2. Advanced Stability: beforeunload listener (warn if closing with pending queue)
      window.addEventListener('beforeunload', (e) => {
        if (this.queue.length > 0) {
          e.preventDefault();
          e.returnValue = 'Anda memiliki data yang belum tersimpan ke server. Yakin ingin keluar?';
        }
      });

      const stored = localStorage.getItem('siakad_sync_queue');
      if (stored) {
        try {
          this.queue = JSON.parse(stored);
        } catch {
          this.queue = [];
        }
      }

      setInterval(() => {
        if (!this.isOffline && !this.isSyncing && !this.isUnauthorized && this.queue.length > 0) {
          this.processQueue();
        }
      }, 5000);
    }
  }

  saveQueue() {
    if (typeof window !== 'undefined') {
      // 3. Advanced Stability: QuotaExceededError handling
      try {
        localStorage.setItem('siakad_sync_queue', JSON.stringify(this.queue));
      } catch (err) {
        if (err.name === 'QuotaExceededError' || err.code === 22) {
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

  enqueue(url, payload, options = {}) {
    const item = {
      id: Date.now() + Math.random().toString(36).substr(2, 9),
      url,
      payload,
      options,
      timestamp: Date.now()
    };

    // Deduplication logic:
    // Prevent overwriting distinct records of the same student unless explicit dedupe === false
    const siswaId = payload?.siswa_id;
    const allowDedupe = options?.dedupe !== false;
    let replaced = false;

    if (allowDedupe && siswaId) {
      const distinctKeys = [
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

      for (let i = 0; i < this.queue.length; i++) {
        const existing = this.queue[i];
        if (existing.options?.dedupe === false) continue;
        if (existing.url !== url || existing.payload?.siswa_id !== siswaId) continue;

        let isDifferentRecord = false;
        for (const key of distinctKeys) {
          if (payload?.[key] !== undefined && existing.payload?.[key] !== payload[key]) {
            isDifferentRecord = true;
            break;
          }
        }
        if (isDifferentRecord) continue;

        this.queue[i] = item;
        replaced = true;
        break;
      }
    }

    if (!replaced) {
      this.queue.push(item);
    }

    this.saveQueue();
    this.processQueue();
    return item.id;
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

  retrySync() {
    this.isUnauthorized = false;
    this.lastError = null;
    if (typeof navigator !== 'undefined') {
      this.isOffline = !navigator.onLine;
    }
    return this.processQueue();
  }

  async processQueue() {
    if (this.isSyncing || this.queue.length === 0 || this.isOffline || this.isUnauthorized) return;

    this.isSyncing = true;
    this.lastError = null;

    while (this.queue.length > 0) {
      if (this.isOffline || this.isUnauthorized) break;
      const item = this.queue[0];

      try {
        const fetchOptions = {
          method: item.options.method || 'POST',
          headers: { 'Content-Type': 'application/json', ...item.options.headers },
          body: JSON.stringify(item.payload),
          credentials: 'include'
        };

        const res = await window.fetch(item.url, fetchOptions);

        if (res.status === 401 || res.status === 403) {
          // Token expired or unauthorized! DO NOT delete the queue!
          this.isUnauthorized = true;
          this.lastError = 'Sesi berakhir. Harap login kembali.';
          break;
        }

        if (res.status === 429) {
          // Terlalu banyak request, sistem rate limiter menolak. Break loop agar tidak kehapus
          this.lastError = 'Terlalu banyak permintaan. Menunggu sejenak...';
          break;
        }

        if (res.ok) {
          this.queue.shift();
          this.saveQueue();
        } else if (res.status >= 400 && res.status < 500) {
          // Client validation/bad request error: drop invalid payload so queue isn't permanently wedged,
          // AND explicitly notify user so they are never misled by optimistic UI.
          let serverMsg = `Data ditolak server (${res.status}).`;
          try {
            const errJson = await res.json();
            if (errJson?.message || errJson?.error) {
              serverMsg = errJson.message || errJson.error;
            }
          } catch {}
          this.lastError = serverMsg;
          toastStore.show(`Gagal sinkronisasi ke server: ${serverMsg}`, 'error', 6000);
          this.queue.shift();
          this.saveQueue();
        } else {
          // Server error (5xx), keep in queue to retry later
          this.lastError = `Server error ${res.status}`;
          break;
        }
      } catch (err) {
        // Network error
        this.isOffline = true;
        this.lastError = 'Jaringan terputus. Menunggu koneksi...';
        break;
      }

      // Memberikan jeda (delay) antar request untuk menghindari spamming / 429 dari Cloudflare
      await new Promise((r) => setTimeout(r, 300));
    }

    this.isSyncing = false;
  }
}

export const syncManager = new SyncManager();
