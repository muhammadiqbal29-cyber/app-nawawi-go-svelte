/**
 * Helper klien Web Push (VAPID) dan deteksi dukungan PWA/iOS untuk pengingat presensi guru.
 */

export function urlBase64ToUint8Array(base64String) {
  const padding = '='.repeat((4 - (base64String.length % 4)) % 4);
  const base64 = (base64String + padding).replace(/-/g, '+').replace(/_/g, '/');
  const rawData = window.atob(base64);
  const outputArray = new Uint8Array(rawData.length);
  for (let i = 0; i < rawData.length; ++i) {
    outputArray[i] = rawData.charCodeAt(i);
  }
  return outputArray;
}

export function detectIOSSafari() {
  if (typeof navigator === 'undefined') return false;
  const ua = navigator.userAgent || '';
  const isIOS = /iPad|iPhone|iPod/.test(ua) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
  return isIOS;
}

export function isStandalonePWA() {
  if (typeof window === 'undefined') return false;
  return (
    window.matchMedia('(display-mode: standalone)').matches ||
    window.navigator.standalone === true
  );
}

export function isPushSupported() {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') return false;
  return 'Notification' in window && 'serviceWorker' in navigator && 'PushManager' in window;
}

async function getActiveServiceWorkerRegistration() {
  if (typeof navigator === 'undefined' || !('serviceWorker' in navigator)) return null;
  const existing = await navigator.serviceWorker.getRegistration();
  if (existing && (existing.active || existing.waiting || existing.installing)) {
    return existing;
  }
  return await Promise.race([
    navigator.serviceWorker.ready,
    new Promise((resolve) => setTimeout(() => resolve(null), 1500))
  ]);
}

function arrayBufferToBase64Url(buffer) {
  if (!buffer) return '';
  const bytes = new Uint8Array(buffer);
  let binary = '';
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]);
  }
  return window.btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

async function fetchJsonWithAuth(url, options = {}) {
  const token = typeof localStorage !== 'undefined' ? localStorage.getItem('token') : null;
  const headers = {
    'X-Requested-With': 'XMLHttpRequest',
    ...options.headers
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  return fetch(url, {
    ...options,
    credentials: 'include',
    headers
  });
}

export async function getPushState(apiUrl) {
  const ios = detectIOSSafari();
  const standalone = isStandalonePWA();
  const supported = isPushSupported();
  const iosNeedsInstall = ios && !standalone;
  const permission =
    typeof window !== 'undefined' && 'Notification' in window ? Notification.permission : 'unsupported';

  let localSubscribed = false;
  let endpoint = '';
  if (supported) {
    try {
      const reg = await getActiveServiceWorkerRegistration();
      if (reg?.pushManager) {
        const sub = await reg.pushManager.getSubscription();
        if (sub) {
          localSubscribed = true;
          endpoint = sub.endpoint;
        }
      }
    } catch {
      // Abaikan error membaca pushManager lokal
    }
  }

  let serverData = null;
  try {
    const res = await fetchJsonWithAuth(`${apiUrl}/api/guru/me/presensi/push/status`);
    if (res.ok) {
      serverData = await res.json();
    }
  } catch {
    // Fallback jika offline atau endpoint belum siap
  }

  return {
    supported,
    iosNeedsInstall,
    permission,
    localSubscribed,
    endpoint,
    serverSubscribedCount: serverData?.subscription_count ?? 0,
    serverAktif: serverData?.aktif ?? true,
    publicKey: serverData?.public_key ?? '',
    jamMasuk: serverData?.jam_masuk ?? '07:00',
    jamPulang: serverData?.jam_pulang ?? '16:00',
    isLiburToday: serverData?.is_libur_today ?? false,
    keteranganLibur: serverData?.keterangan_libur ?? ''
  };
}

export async function subscribeToPresensiPush(apiUrl, publicKeyOverride = '') {
  if (!isPushSupported()) {
    throw new Error('Browser ini belum mendukung notifikasi Web Push.');
  }

  const perm = await Notification.requestPermission();
  if (perm !== 'granted') {
    throw new Error('Izin notifikasi ditolak. Aktifkan izin notifikasi di pengaturan browser.');
  }

  const reg = await getActiveServiceWorkerRegistration();
  if (!reg || !reg.pushManager) {
    throw new Error('Service Worker PWA belum aktif di mode ini. Pastikan akses melalui HTTPS.');
  }

  let publicKey = publicKeyOverride;
  if (!publicKey) {
    const resKey = await fetchJsonWithAuth(`${apiUrl}/api/guru/me/presensi/push/vapid-public-key`);
    const body = await resKey.json().catch(() => ({}));
    if (!resKey.ok || !body.public_key) {
      throw new Error(body.message || 'Gagal mengambil kunci VAPID server.');
    }
    publicKey = body.public_key;
  }

  let sub = await reg.pushManager.getSubscription();
  if (!sub) {
    sub = await reg.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: urlBase64ToUint8Array(publicKey)
    });
  }

  const jsonSub = typeof sub.toJSON === 'function' ? sub.toJSON() : null;
  const p256dh = jsonSub?.keys?.p256dh || arrayBufferToBase64Url(sub.getKey('p256dh'));
  const authKey = jsonSub?.keys?.auth || arrayBufferToBase64Url(sub.getKey('auth'));

  const saveRes = await fetchJsonWithAuth(`${apiUrl}/api/guru/me/presensi/push/subscribe`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      endpoint: sub.endpoint,
      keys: {
        p256dh,
        auth: authKey
      },
      user_agent: typeof navigator !== 'undefined' ? navigator.userAgent : ''
    })
  });
  const saveData = await saveRes.json().catch(() => ({}));
  if (!saveRes.ok) {
    throw new Error(saveData.message || 'Gagal mendaftarkan perangkat ke server.');
  }

  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('siakad-push-updated'));
  }

  return saveData;
}

export async function unsubscribeFromPresensiPush(apiUrl) {
  const reg = await getActiveServiceWorkerRegistration();
  const sub = reg?.pushManager ? await reg.pushManager.getSubscription() : null;
  const endpoint = sub?.endpoint || '';

  if (endpoint) {
    const res = await fetchJsonWithAuth(`${apiUrl}/api/guru/me/presensi/push/unsubscribe`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ endpoint })
    });
    if (!res.ok) {
      const errBody = await res.json().catch(() => ({}));
      throw new Error(errBody.message || 'Gagal menonaktifkan pengingat di server.');
    }
  }

  if (sub) {
    await sub.unsubscribe();
  }

  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('siakad-push-updated'));
  }
}
