<script>
  import { onMount, onDestroy } from 'svelte';
  import { goto } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let lokasiList = $state([]);
  let currentConfig = $state(null);
  let errorMsg = $state('');
  let successMsg = $state('');
  let loading = $state(true);
  let saving = $state(false);
  let showModal = $state(false);
  let modalConfigError = $state('');
  let sekolahInfo = $state(null);
  let pdfRows = $state([]);
  let downloadingTemplate = $state(false);

  let currentTab = $state('lokasi'); // 'lokasi' | 'riwayat' | 'pengingat'
  let riwayatList = $state([]);
  let loadingRiwayat = $state(false);
  let errorRiwayat = $state('');

  // State Pengingat Notif (Web Push VAPID)
  let loadingPengingat = $state(false);
  let savingPengingat = $state(false);
  let sendingPengingatType = $state('');
  let pengingatError = $state('');
  let pengingatRingkasan = $state({
    total_guru_aktif: 0,
    guru_terdaftar_notif: 0,
    total_perangkat: 0,
    terkirim_masuk_hari_ini: 0,
    terkirim_pulang_hari_ini: 0
  });
  let pengingatJamKerja = $state({ jam_masuk: '07:00', jam_pulang: '16:00' });
  let pengingatDaftarGuru = $state([]);
  let pengingatForm = $state({
    aktif: true,
    ingatkan_masuk: true,
    offset_masuk_menit: 0,
    ingatkan_pulang: true,
    offset_pulang_menit: 5,
    vapid_public_key: ''
  });

  // Import State
  let fileInputPresensi = $state(null);
  let loadingImport = $state(false);

  // Riwayat Filter & Pagination
  let filterMonth = $state((new Date().getMonth() + 1).toString().padStart(2, '0'));
  let filterYear = $state(new Date().getFullYear().toString());
  let riwayatPage = $state(1);
  let riwayatTotalPages = $state(1);
  let limit = 50;

  // Manual Upsert Modal
  let showManualModal = $state(false);
  let savingManual = $state(false);
  let isEditingManual = $state(false);
  let modalManualError = $state('');
  let guruList = $state([]);
  let manualForm = $state({
    guru_id: 0,
    nama_lengkap: '',
    tanggal: '',
    waktu_masuk: '',
    waktu_pulang: '',
    status: 'Hadir'
  });

  let mapElement = $state(null);
  let mapInstance = null;
  let mapReady = false;
  let mapLayers = [];

  let form = $state({
    jam_masuk: '07:00',
    jam_pulang: '16:00',
    batas_telat: 15,
    latitude: -6.2,
    longitude: 106.816666,
    radius_meter: 50
  });

  onMount(() => {
    loadConfig();
    loadRiwayat();
    loadGuru();
    loadSekolahInfo();
  });

  function handleWindowKeydown(e) {
    if (e.key !== 'Escape') return;
    if (showExportModal && !isExporting) showExportModal = false;
    else if (showManualModal && !savingManual) showManualModal = false;
    else if (showModal && !saving) closeModal();
  }

  async function loadSekolahInfo() {
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/sekolah?limit=1`, { credentials: 'include' });
      if (res.ok) {
        const payload = await res.json();
        const rows = Array.isArray(payload) ? payload : (payload.data || []);
        if (rows.length > 0) sekolahInfo = rows[0];
      }
    } catch {
      // Optional header metadata for PDF export
    }
  }

  function changeTab(tab) {
    currentTab = tab;
    if (tab === 'lokasi') {
      if (mapReady && mapInstance) {
        setTimeout(() => mapInstance.invalidateSize(), 100);
      } else {
        setTimeout(initMainMap, 200);
      }
    } else if (tab === 'riwayat') {
      loadRiwayat();
    } else if (tab === 'pengingat') {
      loadPengingatKonfigurasi();
    }
  }

  function formatJadwalMenit(hhmm, offsetMin) {
    const parts = (hhmm || '07:00').split(':').map((v) => parseInt(v, 10));
    if (parts.length !== 2 || Number.isNaN(parts[0]) || Number.isNaN(parts[1])) {
      return `${hhmm || '--:--'} WIB`;
    }
    const total = parts[0] * 60 + parts[1] + (parseInt(offsetMin, 10) || 0);
    const wrapped = ((total % 1440) + 1440) % 1440;
    const h = String(Math.floor(wrapped / 60)).padStart(2, '0');
    const m = String(wrapped % 60).padStart(2, '0');
    return `${h}:${m} WIB`;
  }

  async function loadPengingatKonfigurasi() {
    loadingPengingat = true;
    pengingatError = '';
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/pengingat/konfigurasi`, {
        credentials: 'include'
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal memuat pengaturan pengingat.');
      }
      const data = await res.json();
      if (data.konfigurasi) {
        pengingatForm = {
          aktif: Boolean(data.konfigurasi.aktif),
          ingatkan_masuk: Boolean(data.konfigurasi.ingatkan_masuk),
          offset_masuk_menit: Number(data.konfigurasi.offset_masuk_menit ?? 0),
          ingatkan_pulang: Boolean(data.konfigurasi.ingatkan_pulang),
          offset_pulang_menit: Number(data.konfigurasi.offset_pulang_menit ?? 5),
          vapid_public_key: data.konfigurasi.vapid_public_key || ''
        };
      }
      if (data.jam_kerja) {
        pengingatJamKerja = {
          jam_masuk: data.jam_kerja.jam_masuk || '07:00',
          jam_pulang: data.jam_kerja.jam_pulang || '16:00'
        };
      }
      if (data.ringkasan) {
        pengingatRingkasan = data.ringkasan;
      }
      pengingatDaftarGuru = Array.isArray(data.daftar_guru) ? data.daftar_guru : [];
    } catch (err) {
      pengingatError = err.message || 'Gagal terhubung ke server.';
    } finally {
      loadingPengingat = false;
    }
  }

  async function savePengingatKonfigurasi() {
    savingPengingat = true;
    pengingatError = '';
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/pengingat/konfigurasi`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          aktif: pengingatForm.aktif,
          ingatkan_masuk: pengingatForm.ingatkan_masuk,
          offset_masuk_menit: parseInt(pengingatForm.offset_masuk_menit, 10) || 0,
          ingatkan_pulang: pengingatForm.ingatkan_pulang,
          offset_pulang_menit: parseInt(pengingatForm.offset_pulang_menit, 10) || 0
        })
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal menyimpan konfigurasi pengingat.');
      }
      toastStore.show(body.message || 'Konfigurasi pengingat disimpan.', 'success');
      await loadPengingatKonfigurasi();
    } catch (err) {
      pengingatError = err.message || 'Gagal menyimpan konfigurasi pengingat.';
      toastStore.show(pengingatError, 'error');
    } finally {
      savingPengingat = false;
    }
  }

  async function triggerPengingatManual(tipe, guruId = null) {
    sendingPengingatType = guruId ? `${tipe}-${guruId}` : tipe;
    pengingatError = '';
    try {
      const payload = guruId ? { tipe, guru_id: guruId } : { tipe };
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/pengingat/kirim-sekarang`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify(payload)
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal mengirim notifikasi pengingat.');
      }
      toastStore.show(body.message || 'Pengingat berhasil diproses.', body.terkirim > 0 ? 'success' : 'info');
      await loadPengingatKonfigurasi();
    } catch (err) {
      pengingatError = err.message || 'Gagal memproses pengiriman pengingat.';
      toastStore.show(pengingatError, 'error');
    } finally {
      sendingPengingatType = '';
    }
  }

  async function loadRiwayat() {
    loadingRiwayat = true;
    errorRiwayat = '';
    try {
      const qs = `month=${filterMonth}&year=${filterYear}&page=${riwayatPage}&limit=${limit}`;
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/riwayat?${qs}`, {
        credentials: 'include'
      });
      if (res.ok) {
        const data = await res.json();
        riwayatList = data.data || [];
        riwayatTotalPages = data.meta?.total_pages || 1;
      } else {
        const body = await res.json().catch(() => ({}));
        errorRiwayat = body.message || 'Gagal memuat riwayat presensi.';
      }
    } catch (err) {
      errorRiwayat = 'Koneksi ke server gagal.';
    } finally {
      loadingRiwayat = false;
    }
  }

  async function handleDownloadTemplate() {
    downloadingTemplate = true;
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/template-import`, {
        credentials: 'include'
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal mengunduh template presensi.');
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'template_import_presensi_guru.xlsx';
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
      toastStore.show('Template import berhasil diunduh.', 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal mengunduh template.', 'error');
    } finally {
      downloadingTemplate = false;
    }
  }

  async function handleImportExcel(event) {
    const file = event.target.files[0];
    if (!file) return;

    loadingImport = true;
    errorRiwayat = '';
    const formData = new FormData();
    formData.append('file', file);

    try {
      const res = await fetch(`${apiUrl}/api/presensi/import`, {
        method: 'POST',
        credentials: 'include',
        body: formData
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.message || 'Gagal melakukan import');
      }
      toastStore.show(data.message || 'Import berhasil.', 'success');
      await loadRiwayat();
    } catch (err) {
      errorRiwayat = err.message;
      toastStore.show(err.message || 'Gagal melakukan import.', 'error');
    } finally {
      loadingImport = false;
      if (fileInputPresensi) {
        fileInputPresensi.value = '';
      }
    }
  }

  async function loadGuru() {
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/guru?limit=1000`, { credentials: 'include' });
      if (res.ok) {
        const data = await res.json();
        guruList = Array.isArray(data) ? data : (data.data || []);
      }
    } catch (e) {
      console.error("Gagal memuat daftar guru", e);
    }
  }

  function formatSuspiciousReasons(jsonStr) {
    if (!jsonStr) return 'Indikasi kecurangan terdeteksi';
    try {
      const arr = JSON.parse(jsonStr);
      if (Array.isArray(arr)) {
        return arr.map(a => a.replace(/_/g, ' ')).join(', ');
      }
    } catch (e) {
      // do nothing
    }
    return jsonStr;
  }

  function openManualModal(riwayat = null) {
    modalManualError = '';
    if (riwayat) {
      isEditingManual = true;
      manualForm = {
        guru_id: riwayat.guru_id,
        nama_lengkap: riwayat.nama_lengkap,
        tanggal: (riwayat.tanggal || '').split('T')[0], // format YYYY-MM-DD
        waktu_masuk: riwayat.waktu_masuk || '',
        waktu_pulang: riwayat.waktu_pulang || '',
        status: riwayat.status || 'Hadir'
      };
    } else {
      isEditingManual = false;
      const d = new Date();
      const localDate = d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
      
      manualForm = {
        guru_id: guruList.length > 0 ? guruList[0].id : 0,
        nama_lengkap: '',
        tanggal: localDate,
        waktu_masuk: '07:00',
        waktu_pulang: '16:00',
        status: 'Hadir'
      };
    }
    showManualModal = true;
  }

  async function handleSaveManual() {
    modalManualError = '';
    if (!manualForm.guru_id || manualForm.guru_id == 0) {
      modalManualError = 'Silakan pilih guru terlebih dahulu.';
      return;
    }
    if (!manualForm.tanggal) {
      modalManualError = 'Tanggal presensi wajib diisi.';
      return;
    }
    savingManual = true;
    try {
      const payload = {
        guru_id: parseInt(manualForm.guru_id),
        tanggal: manualForm.tanggal,
        waktu_masuk: manualForm.waktu_masuk ? manualForm.waktu_masuk : null,
        waktu_pulang: manualForm.waktu_pulang ? manualForm.waktu_pulang : null,
        status: manualForm.status
      };
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/manual`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify(payload)
      });
      const data = await res.json();
      if (res.ok) {
        showManualModal = false;
        toastStore.show('Presensi berhasil diperbarui.', 'success');
        loadRiwayat();
      } else {
        modalManualError = data.message || 'Gagal menyimpan presensi manual.';
      }
    } catch (err) {
      modalManualError = 'Terjadi kesalahan koneksi.';
    } finally {
      savingManual = false;
    }
  }

  async function generateAcak() {
    const isConfirm = await modalStore.show({
      title: 'Generate Presensi Acak Hari Ini',
      message: 'Generate presensi acak HARI INI untuk semua guru aktif?\nCatatan: Data presensi hari ini yang sudah tercatat akan ditimpa.',
      confirmText: 'Ya, Generate',
      variant: 'warning'
    });
    if (!isConfirm) return;

    loadingRiwayat = true;
    errorRiwayat = '';
    const d = new Date();
    const hariIni = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/generate-acak`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ tanggal: hariIni }),
        credentials: 'include'
      });
      if (res.ok) {
        toastStore.show('Berhasil men-generate presensi acak hari ini.', 'success');
        loadRiwayat();
      } else {
        const body = await res.json().catch(() => ({}));
        toastStore.show(body.message || 'Gagal men-generate presensi.', 'error');
      }
    } catch (err) {
      toastStore.show('Terjadi kesalahan koneksi.', 'error');
    } finally {
      loadingRiwayat = false;
    }
  }

  function goToGenerateBulan() {
    goto('/presensi/generate-bulan');
  }

  let isExporting = $state(false);
  let showExportModal = $state(false);
  let exportStartDate = $state('');
  let exportEndDate = $state('');
  let modalExportError = $state('');

  function openExportModal() {
    const d = new Date();
    const today = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
    exportStartDate = today;
    exportEndDate = today;
    modalExportError = '';
    showExportModal = true;
  }

  async function eksporExcel() {
    modalExportError = '';
    if (!exportStartDate || !exportEndDate) {
      modalExportError = 'Harap pilih rentang tanggal.';
      return;
    }
    if (exportStartDate > exportEndDate) {
      modalExportError = 'Tanggal mulai tidak boleh melebihi tanggal akhir.';
      return;
    }
    
    isExporting = true;
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/riwayat?start_date=${exportStartDate}&end_date=${exportEndDate}&limit=all`, {
        credentials: 'include'
      });
      if (!res.ok) throw new Error('Gagal mengambil data.');
      const data = await res.json();
      const list = data.data || [];
      
      if (list.length === 0) {
        modalExportError = 'Tidak ada data pada rentang tanggal tersebut.';
        return;
      }

      const headers = ["Tanggal", "Nama Lengkap", "Waktu Masuk", "Waktu Pulang", "Status Kehadiran"];
      const rows = list.map(r => {
        const tanggal = new Date(r.tanggal).toLocaleDateString('id-ID');
        const nama = `"${String(r.nama_lengkap || '').replace(/"/g, '""')}"`;
        const masuk = r.waktu_masuk || '-';
        const pulang = r.waktu_pulang || '-';
        const status = r.is_suspicious ? `${r.status} (Suspicious)` : r.status;
        return [tanggal, nama, masuk, pulang, status].join(',');
      });
      
      const csvContent = headers.join(',') + '\n' + rows.join('\n');
      const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', `Laporan_Kehadiran_Guru_${exportStartDate}_sd_${exportEndDate}.csv`);
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      URL.revokeObjectURL(url);
      showExportModal = false;
      toastStore.show(`Berhasil mengekspor ${list.length} baris presensi.`, 'success');
    } catch (err) {
      modalExportError = 'Terjadi kesalahan saat mengekspor: ' + (err.message || 'koneksi gagal');
    } finally {
      isExporting = false;
    }
  }

  async function eksporPDF() {
    isExporting = true;
    try {
      const res = await fetchWithTimeout(
        `${apiUrl}/api/presensi/riwayat?month=${filterMonth}&year=${filterYear}&limit=all`,
        { credentials: 'include' }
      );
      if (res.ok) {
        const data = await res.json();
        pdfRows = data.data || [];
      } else {
        pdfRows = riwayatList;
      }

      if (pdfRows.length === 0) {
        toastStore.show('Tidak ada data presensi pada bulan/tahun tersebut untuk dicetak.', 'warning');
        return;
      }

      const html2pdf = (await import('html2pdf.js')).default;
      await new Promise((resolve) => setTimeout(resolve, 0));
      const element = document.getElementById('kop-surat-tabel');
      if (!element) throw new Error('Elemen laporan PDF tidak ditemukan.');
      
      // Munculkan sementara div laporan
      element.style.display = 'block';

      const opt = {
        margin:       [10, 10, 10, 10], // top, left, bottom, right
        filename:     `Laporan_Presensi_Guru_${filterMonth}_${filterYear}.pdf`,
        image:        { type: 'jpeg', quality: 0.98 },
        html2canvas:  { scale: 2, useCORS: true },
        jsPDF:        { unit: 'mm', format: 'a4', orientation: 'landscape' }
      };

      await html2pdf().set(opt).from(element).save();
      toastStore.show('Laporan PDF berhasil diunduh.', 'success');
    } catch (err) {
      toastStore.show('Gagal mengekspor PDF: ' + (err.message || 'Terjadi kesalahan'), 'error');
    } finally {
      const element = document.getElementById('kop-surat-tabel');
      if (element) element.style.display = 'none';
      isExporting = false;
    }
  }

  onDestroy(() => {
    if (mapInstance) {
      mapInstance.remove();
      mapInstance = null;
    }
  });

  async function fetchWithTimeout(url, options, timeoutMs = 10000) {
    const ctrl = new AbortController();
    const t = setTimeout(() => ctrl.abort(), timeoutMs);
    try {
      return await fetch(url, { ...options, signal: ctrl.signal });
    } finally {
      clearTimeout(t);
    }
  }

  async function loadConfig() {
    if (!currentConfig) loading = true;
    errorMsg = '';
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/konfigurasi`, {
        credentials: 'include'
      });
      if (res.ok) {
        const data = await res.json();
        lokasiList = [data];
        currentConfig = data;
        // Re-render map: jika sudah siap render ulang, jika belum init
        if (mapReady && mapInstance) {
          setTimeout(() => renderAllLocations(), 100);
        } else {
          setTimeout(() => initMainMap(), 200);
        }
      } else if (res.status === 401 || res.status === 403) {
        errorMsg = 'Akses ditolak. Silakan login ulang.';
      } else {
        const body = await res.json().catch(() => ({}));
        errorMsg = body.message || 'Gagal memuat konfigurasi.';
      }
    } catch (err) {
      errorMsg = err.name === 'AbortError' ? 'Koneksi timeout.' : 'Koneksi ke server gagal.';
    } finally {
      loading = false;
    }
  }

  function initMainMap() {
    if (mapReady || !mapElement) return;
    if (!window.L) {
      setTimeout(initMainMap, 100);
      return;
    }
    mapReady = true;
    const lat = lokasiList[0]?.latitude ?? -6.2;
    const lng = lokasiList[0]?.longitude ?? 106.816666;
    mapInstance = window.L.map(mapElement).setView([lat, lng], 15);
    window.L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
      maxZoom: 19
    }).addTo(mapInstance);
    renderAllLocations();
    setTimeout(() => mapInstance.invalidateSize(), 400);
  }

  function renderAllLocations() {
    if (!mapInstance) return;
    mapLayers.forEach((l) => mapInstance.removeLayer(l));
    mapLayers = [];
    if (lokasiList.length === 0) return;
    const bounds = [];
    lokasiList.forEach((lok, i) => {
      const m = window.L.marker([lok.latitude, lok.longitude]).addTo(mapInstance);
      m.bindPopup(
        `<b>Lokasi #${i + 1}</b><br>⏰ ${lok.jam_masuk} – ${lok.jam_pulang}<br>🔵 Radius: ${lok.radius_meter}m`
      );
      mapLayers.push(m);
      const c = window.L.circle([lok.latitude, lok.longitude], {
        radius: lok.radius_meter,
        color: '#22c55e',
        fillColor: '#22c55e',
        fillOpacity: 0.12,
        weight: 2,
        dashArray: '6 4'
      }).addTo(mapInstance);
      mapLayers.push(c);
      bounds.push([lok.latitude, lok.longitude]);
    });
    if (bounds.length > 1) {
      mapInstance.fitBounds(bounds, { padding: [50, 50] });
    } else if (bounds.length === 1) {
      mapInstance.setView(bounds[0], 15);
    }
  }

  function openEditModal() {
    if (!currentConfig) return;
    form = {
      jam_masuk: currentConfig.jam_masuk || '07:00',
      jam_pulang: currentConfig.jam_pulang || '16:00',
      batas_telat: currentConfig.batas_telat ?? 15,
      latitude: currentConfig.latitude,
      longitude: currentConfig.longitude,
      radius_meter: currentConfig.radius_meter ?? 50
    };
    modalConfigError = '';
    errorMsg = '';
    successMsg = '';
    showModal = true;
    setTimeout(() => initModalMap(), 300);
  }

  function closeModal() {
    modalConfigError = '';
    showModal = false;
    if (window._modalMap) {
      window._modalMap.remove();
      window._modalMap = null;
    }
    window._modalMarker = null;
  }

  function initModalMap() {
    const el = document.getElementById('modal-map');
    if (!el || !window.L) {
      setTimeout(initModalMap, 150);
      return;
    }
    if (window._modalMap) window._modalMap.remove();
    const map = window.L.map(el).setView([form.latitude, form.longitude], 16);
    window._modalMap = map;
    window.L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
      maxZoom: 19
    }).addTo(map);
    const marker = window.L.marker([form.latitude, form.longitude], { draggable: true }).addTo(map);
    window._modalMarker = marker;
    marker.on('dragend', () => {
      const p = marker.getLatLng();
      form.latitude = p.lat;
      form.longitude = p.lng;
    });
    map.on('click', (e) => {
      marker.setLatLng(e.latlng);
      form.latitude = e.latlng.lat;
      form.longitude = e.latlng.lng;
    });
    setTimeout(() => map.invalidateSize(), 300);
  }

  async function handleSave() {
    modalConfigError = '';
    if (!form.jam_masuk || !form.jam_pulang) {
      modalConfigError = 'Jam masuk dan jam pulang wajib diisi.';
      return;
    }
    if (form.jam_masuk >= form.jam_pulang) {
      modalConfigError = 'Jam pulang harus lebih akhir dari jam masuk.';
      return;
    }
    saving = true;
    errorMsg = '';
    successMsg = '';
    try {
      const res = await fetchWithTimeout(`${apiUrl}/api/presensi/konfigurasi`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify(form)
      });
      const data = await res.json();
      if (res.ok) {
        successMsg = data.message;
        toastStore.show(data.message || 'Konfigurasi presensi berhasil disimpan.', 'success');
        closeModal();
        await loadConfig();
      } else {
        modalConfigError = data.message || 'Gagal menyimpan.';
      }
    } catch {
      modalConfigError = 'Terjadi kesalahan sistem.';
    } finally {
      saving = false;
    }
  }

  function handleCoordinateInput() {
    if (window._modalMarker && window._modalMap) {
      const lat = parseFloat(form.latitude);
      const lng = parseFloat(form.longitude);
      if (!isNaN(lat) && !isNaN(lng)) {
        window._modalMarker.setLatLng([lat, lng]);
        window._modalMap.panTo([lat, lng]);
      }
    }
  }
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
  <title>Presensi - SIAKAD Nawawi</title>
  <link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css" />
  <script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
</svelte:head>

{#if loading && currentTab === 'lokasi'}
  <div class="loading-state"><p class="text-muted">Memuat konfigurasi presensi...</p></div>
{:else}
  <div class="master-container">
    <div class="page-header" style="margin-bottom: 0.5rem;">
      <div>
        <h2>Presensi</h2>
        <p class="page-subtitle">Kelola lokasi, riwayat kehadiran, dan pengingat notifikasi guru.</p>
      </div>
    </div>

    <div class="card-tabs" role="tablist" aria-label="Menu presensi">
      <button
        type="button"
        role="tab"
        aria-selected={currentTab === 'lokasi'}
        class="tab-btn"
        class:active={currentTab === 'lokasi'}
        onclick={() => changeTab('lokasi')}
      >
        Atur Lokasi
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={currentTab === 'riwayat'}
        class="tab-btn"
        class:active={currentTab === 'riwayat'}
        onclick={() => changeTab('riwayat')}
      >
        Lihat Riwayat
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={currentTab === 'pengingat'}
        class="tab-btn"
        class:active={currentTab === 'pengingat'}
        onclick={() => changeTab('pengingat')}
      >
        Pengingat Notif
      </button>
    </div>

    {#if errorMsg}<div class="alert-error">{errorMsg}</div>{/if}
    {#if successMsg}<div class="alert-success">{successMsg}</div>{/if}

    {#if currentTab === 'lokasi'}
      <div class="page-header" style="margin-bottom: 1rem;">
        <div>
          <h3 style="margin: 0; font-size: 1.1rem;">Lokasi Presensi</h3>
          <p class="page-subtitle">
            Titik lokasi dan radius area yang disetujui untuk absensi guru.
          </p>
        </div>
        <button class="btn-primary" onclick={openEditModal}>
          <Icon name="settings" size={16} /> Atur Konfigurasi
        </button>
      </div>

      <!-- MAP UTAMA -->
      <div class="card map-card">
        <div bind:this={mapElement} class="main-map"></div>
      </div>

      <!-- TABEL LOKASI -->
      <div class="card" style="margin-top: 1.5rem;">
        <h3 style="margin:0 0 1rem;font-size:1rem;color:var(--color-text-main)">
          Daftar Lokasi Terdaftar
        </h3>
        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>#</th><th>Jam Masuk</th><th>Jam Pulang</th><th>Batas Telat</th><th>Radius</th
                ><th>Koordinat</th>
              </tr>
            </thead>
            <tbody>
              {#each lokasiList as lok, i (i)}
                <tr>
                  <td><span class="badge-loc">{i + 1}</span></td>
                  <td class="font-medium">{lok.jam_masuk}</td>
                  <td class="font-medium">{lok.jam_pulang}</td>
                  <td>{lok.batas_telat} menit</td>
                  <td><span class="badge badge-radius">{lok.radius_meter} m</span></td>
                  <td class="text-sm text-muted"
                    >{lok.latitude.toFixed(6)}, {lok.longitude.toFixed(6)}</td
                  >
                </tr>
              {/each}
              {#if lokasiList.length === 0}
                <tr
                  ><td colspan="6" class="text-muted text-center">Belum ada lokasi terdaftar.</td
                  ></tr
                >
              {/if}
            </tbody>
          </table>
        </div>
      </div>
    {:else if currentTab === 'riwayat'}
      <div class="card">
        <div class="page-header" style="margin-bottom: 1rem;">
          <div>
            <h3 style="margin: 0; font-size: 1.1rem;">Riwayat Presensi Guru</h3>
            <p class="page-subtitle">Data presensi seluruh guru terbaru.</p>
          </div>
          <div class="riwayat-toolbar">
            <div class="toolbar-group">
              <button type="button" class="btn-primary" onclick={() => openManualModal(null)}>
                <Icon name="plus" size={16} /> Tambah Manual
              </button>
              <button type="button" class="btn-secondary btn-amber" onclick={generateAcak} disabled={loadingRiwayat}>
                <Icon name="zap" size={16} /> Generate Acak Harian
              </button>
              <button type="button" class="btn-secondary btn-purple" onclick={goToGenerateBulan} disabled={loadingRiwayat}>
                <Icon name="calendar" size={16} /> Generate 1 Bulan
              </button>
            </div>
            <div class="toolbar-group">
              <button type="button" class="btn-secondary btn-emerald" onclick={openExportModal} disabled={loadingRiwayat}>
                <Icon name="download" size={16} /> Ekspor Excel
              </button>
              <button type="button" class="btn-secondary btn-danger-solid" onclick={eksporPDF} disabled={isExporting}>
                <Icon name="printer" size={16} /> {isExporting ? 'Mengekspor...' : 'Ekspor PDF'}
              </button>
              <button type="button" class="btn-secondary" onclick={handleDownloadTemplate} disabled={downloadingTemplate}>
                <Icon name="download" size={16} /> {downloadingTemplate ? 'Mengunduh...' : 'Template'}
              </button>
              <button
                type="button"
                class="btn-secondary"
                title="Mendukung template Siakad & file export dari Finjer Online"
                onclick={() => fileInputPresensi.click()}
                disabled={loadingImport}
              >
                <Icon name="import" size={16} />
                {loadingImport ? 'Mengimport...' : 'Import Excel'}
              </button>
              <input
                type="file"
                accept=".xlsx"
                bind:this={fileInputPresensi}
                onchange={handleImportExcel}
                aria-label="Pilih file Excel presensi"
                style="display: none;"
              />
              <button type="button" class="btn-secondary" onclick={loadRiwayat} disabled={loadingRiwayat}>
                <Icon name="refreshCw" size={16} /> Segarkan
              </button>
            </div>
          </div>
        </div>

        <!-- FILTER -->
        <div class="card-tabs" style="display:flex; align-items:center; gap: 1rem; flex-wrap:wrap">
          <div class="form-group" style="margin: 0;">
            <label for="filter-month-presensi" class="sr-only">Bulan</label>
            <select id="filter-month-presensi" class="form-input" style="padding: 0.4rem; font-size:0.9rem;" bind:value={filterMonth} onchange={() => {riwayatPage=1; loadRiwayat();}}>
              <option value="01">Januari</option>
              <option value="02">Februari</option>
              <option value="03">Maret</option>
              <option value="04">April</option>
              <option value="05">Mei</option>
              <option value="06">Juni</option>
              <option value="07">Juli</option>
              <option value="08">Agustus</option>
              <option value="09">September</option>
              <option value="10">Oktober</option>
              <option value="11">November</option>
              <option value="12">Desember</option>
            </select>
          </div>
          <div class="form-group" style="margin: 0;">
            <label for="filter-year-presensi" class="sr-only">Tahun</label>
            <input id="filter-year-presensi" type="number" class="form-input" style="padding: 0.4rem; font-size:0.9rem; width: 100px;" bind:value={filterYear} onchange={() => {riwayatPage=1; loadRiwayat();}} placeholder="Tahun" />
          </div>
          <span class="text-sm text-muted">Halaman {riwayatPage} dari {riwayatTotalPages}</span>
        </div>

        {#if errorRiwayat}
          <div class="alert-error">{errorRiwayat}</div>
        {/if}

        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>Tanggal</th>
                <th>Nama Guru</th>
                <th>Jam Masuk</th>
                <th>Jam Pulang</th>
                <th>Status</th>
                <th>Aksi</th>
              </tr>
            </thead>
            <tbody>
              {#if loadingRiwayat && riwayatList.length === 0}
                <tr><td colspan="6" class="text-center text-muted">Memuat data...</td></tr>
              {:else if riwayatList.length === 0}
                <tr><td colspan="6" class="text-center text-muted">Belum ada data riwayat presensi.</td></tr>
              {:else}
                {#each riwayatList as r, index (r.id || index)}
                  <tr>
                    <td>{new Date(r.tanggal).toLocaleDateString('id-ID')}</td>
                    <td class="font-medium">{r.nama_lengkap}</td>
                    <td>{r.waktu_masuk ? r.waktu_masuk : '-'}</td>
                    <td>{r.waktu_pulang ? r.waktu_pulang : '-'}</td>
                    <td>
                      <span
                        class="status-badge"
                        class:hadir={r.status === 'Hadir'}
                        class:telat={r.status === 'Terlambat'}
                      >
                        {r.status}
                      </span>
                      {#if r.is_suspicious}
                        <div style="margin-top: 6px;">
                          <span class="status-badge" style="background: #fee2e2; color: #dc2626; border-color: #fca5a5; font-size: 0.7rem;" title={formatSuspiciousReasons(r.suspicious_reasons)}>
                            ⚠️ Suspicious
                          </span>
                        </div>
                      {/if}
                    </td>
                    <td>
                      <button type="button" class="btn-secondary" style="padding: 0.3rem 0.6rem; font-size: 0.8rem;" onclick={() => openManualModal(r)}>
                        Edit
                      </button>
                    </td>
                  </tr>
                {/each}
              {/if}
            </tbody>
          </table>
        </div>

        <!-- PAGINATION CONTROLS -->
        <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 1rem;">
          <button 
            type="button"
            class="btn-secondary" 
            disabled={riwayatPage <= 1} 
            onclick={() => { riwayatPage--; loadRiwayat(); }}
          >
            ← Sebelumnya
          </button>
          <span class="text-muted text-sm">Hal {riwayatPage} / {riwayatTotalPages}</span>
          <button 
            type="button"
            class="btn-secondary" 
            disabled={riwayatPage >= riwayatTotalPages} 
            onclick={() => { riwayatPage++; loadRiwayat(); }}
          >
            Selanjutnya →
          </button>
        </div>
      </div>
    {:else if currentTab === 'pengingat'}
      <div class="page-header" style="margin-bottom: 1rem;">
        <div>
          <h3 style="margin: 0; font-size: 1.1rem;">Pengingat Notifikasi Presensi (Web Push VAPID)</h3>
          <p class="page-subtitle">
            Atur pengingat otomatis ke HP/browser guru agar tidak lupa absen masuk dan pulang (Minggu &amp; Hari Libur dilewati otomatis).
          </p>
        </div>
        <div class="toolbar-group">
          <button
            type="button"
            class="btn-primary btn-amber"
            disabled={sendingPengingatType !== '' || loadingPengingat}
            onclick={() => triggerPengingatManual('masuk')}
          >
            <Icon name="bell" size={16} />
            {sendingPengingatType === 'masuk' ? 'Mengirim...' : 'Ingatkan Belum Masuk'}
          </button>
          <button
            type="button"
            class="btn-primary btn-purple"
            disabled={sendingPengingatType !== '' || loadingPengingat}
            onclick={() => triggerPengingatManual('pulang')}
          >
            <Icon name="clock" size={16} />
            {sendingPengingatType === 'pulang' ? 'Mengirim...' : 'Ingatkan Belum Pulang'}
          </button>
          <button
            type="button"
            class="btn-secondary"
            disabled={sendingPengingatType !== '' || loadingPengingat}
            onclick={() => triggerPengingatManual('test')}
          >
            <Icon name="send" size={16} />
            {sendingPengingatType === 'test' ? 'Mengirim...' : 'Kirim Notif Uji Coba'}
          </button>
        </div>
      </div>

      {#if pengingatError}
        <div class="alert-error">{pengingatError}</div>
      {/if}

      <div class="reminder-kpi-grid">
        <div class="card reminder-kpi-card">
          <span class="kpi-label">Status Otomatis</span>
          <strong class="kpi-value" class:kpi-active={pengingatForm.aktif}>
            {pengingatForm.aktif ? 'Aktif (WIB)' : 'Nonaktif'}
          </strong>
          <span class="kpi-sub">Jam kerja: {pengingatJamKerja.jam_masuk} – {pengingatJamKerja.jam_pulang} WIB</span>
        </div>
        <div class="card reminder-kpi-card">
          <span class="kpi-label">Guru Terdaftar Notif HP</span>
          <strong class="kpi-value">
            {pengingatRingkasan.guru_terdaftar_notif} / {pengingatRingkasan.total_guru_aktif}
          </strong>
          <span class="kpi-sub">{pengingatRingkasan.total_perangkat} perangkat aktif</span>
        </div>
        <div class="card reminder-kpi-card">
          <span class="kpi-label">Terkirim Otomatis Hari Ini</span>
          <strong class="kpi-value">
            {pengingatRingkasan.terkirim_masuk_hari_ini + pengingatRingkasan.terkirim_pulang_hari_ini}
          </strong>
          <span class="kpi-sub">
            Masuk: {pengingatRingkasan.terkirim_masuk_hari_ini} · Pulang: {pengingatRingkasan.terkirim_pulang_hari_ini}
          </span>
        </div>
      </div>

      <div class="card" style="margin-bottom: 1.5rem;">
        {#if loadingPengingat}
          <p class="text-muted text-center" style="padding: 1.5rem 0;">Memuat konfigurasi pengingat...</p>
        {:else}
          <div class="reminder-switch-row">
            <div>
              <strong style="font-size: 0.95rem; color: var(--color-text-main);">
                Aktifkan Pengingat Otomatis
              </strong>
              <p class="page-subtitle" style="margin-top: 0.2rem;">
                Jika aktif, server mengirim push notification otomatis ke guru yang belum absen.
              </p>
            </div>
            <label class="toggle-pill">
              <input type="checkbox" bind:checked={pengingatForm.aktif} />
              <span>{pengingatForm.aktif ? 'Aktif' : 'Nonaktif'}</span>
            </label>
          </div>

          <div class="form-grid" style="margin-top: 1.25rem;">
            <div class="reminder-rule-box">
              <label class="rule-check">
                <input type="checkbox" bind:checked={pengingatForm.ingatkan_masuk} />
                <span>Pengingat Absen Masuk</span>
              </label>
              <div class="form-group" style="margin-top: 0.75rem;">
                <label for="offset-masuk">Selisih dari Jam Masuk (menit)</label>
                <input
                  id="offset-masuk"
                  type="number"
                  min="-60"
                  max="120"
                  class="form-input"
                  bind:value={pengingatForm.offset_masuk_menit}
                />
                <small class="text-muted">
                  Contoh: 0 = tepat {pengingatJamKerja.jam_masuk}, -5 = 5 menit sebelum, 10 = 10 menit setelah.
                  <br />
                  Estimasi kirim: <strong>{formatJadwalMenit(pengingatJamKerja.jam_masuk, pengingatForm.offset_masuk_menit)}</strong>
                </small>
              </div>
            </div>

            <div class="reminder-rule-box">
              <label class="rule-check">
                <input type="checkbox" bind:checked={pengingatForm.ingatkan_pulang} />
                <span>Pengingat Absen Pulang</span>
              </label>
              <div class="form-group" style="margin-top: 0.75rem;">
                <label for="offset-pulang">Selisih dari Jam Pulang (menit)</label>
                <input
                  id="offset-pulang"
                  type="number"
                  min="-60"
                  max="180"
                  class="form-input"
                  bind:value={pengingatForm.offset_pulang_menit}
                />
                <small class="text-muted">
                  Hanya dikirim ke guru yang sudah absen masuk hari ini namun belum absen pulang.
                  <br />
                  Estimasi kirim: <strong>{formatJadwalMenit(pengingatJamKerja.jam_pulang, pengingatForm.offset_pulang_menit)}</strong>
                </small>
              </div>
            </div>
          </div>

          <div class="reminder-footer-bar">
            <span class="text-sm text-muted">
              VAPID Public Key:
              <code>{pengingatForm.vapid_public_key ? `${pengingatForm.vapid_public_key.slice(0, 18)}...` : 'Belum tersedia'}</code>
            </span>
            <button
              type="button"
              class="btn-primary"
              onclick={savePengingatKonfigurasi}
              disabled={savingPengingat}
            >
              <Icon name="save" size={16} />
              {savingPengingat ? 'Menyimpan...' : 'Simpan Pengaturan Pengingat'}
            </button>
          </div>
        {/if}
      </div>

      <div class="card">
        <div class="page-header" style="margin-bottom: 1rem;">
          <div>
            <h3 style="margin: 0; font-size: 1rem;">Status Perangkat Notifikasi Guru</h3>
            <p class="page-subtitle">Guru mengaktifkan pengingat melalui tombol "Aktifkan Notif" di Beranda Guru.</p>
          </div>
          <button type="button" class="btn-secondary" onclick={loadPengingatKonfigurasi} disabled={loadingPengingat}>
            <Icon name="refreshCw" size={15} /> Refresh
          </button>
        </div>

        <div class="table-wrapper">
          <table class="data-table">
            <thead>
              <tr>
                <th>#</th>
                <th>Nama Guru</th>
                <th>Status Perangkat</th>
                <th>Terakhir Diperbarui</th>
                <th>Aksi</th>
              </tr>
            </thead>
            <tbody>
              {#if pengingatDaftarGuru.length === 0}
                <tr>
                  <td colspan="5" class="text-center text-muted" style="padding: 1.5rem;">
                    Belum ada data guru aktif.
                  </td>
                </tr>
              {:else}
                {#each pengingatDaftarGuru as g, idx (g.guru_id)}
                  <tr>
                    <td>{idx + 1}</td>
                    <td class="font-medium">{g.nama_lengkap}</td>
                    <td>
                      {#if g.jumlah_perangkat > 0}
                        <span class="status-badge hadir">{g.jumlah_perangkat} perangkat aktif</span>
                      {:else}
                        <span class="status-badge muted-badge">Belum diaktifkan</span>
                      {/if}
                    </td>
                    <td class="text-sm text-muted">
                      {g.terakhir_aktif ? new Date(g.terakhir_aktif).toLocaleString('id-ID') : '-'}
                    </td>
                    <td>
                      {#if g.jumlah_perangkat > 0}
                        <button
                          type="button"
                          class="btn-secondary btn-xs"
                          disabled={sendingPengingatType !== ''}
                          onclick={() => triggerPengingatManual('test', g.guru_id)}
                        >
                          {sendingPengingatType === `test-${g.guru_id}` ? 'Mengirim...' : 'Tes Notif'}
                        </button>
                      {:else}
                        <span class="text-sm text-muted">—</span>
                      {/if}
                    </td>
                  </tr>
                {/each}
              {/if}
            </tbody>
          </table>
        </div>
      </div>
    {/if}
  </div>
{/if}

<!-- MODAL -->
{#if showModal}
  <div
    class="modal-overlay"
    role="presentation"
    onclick={(e) => {
      if (e.target === e.currentTarget && !saving) closeModal();
    }}
  >
    <div class="modal-content" role="dialog" aria-modal="true" aria-labelledby="modal-config-title">
      <div class="modal-header">
        <h3 id="modal-config-title">Atur Konfigurasi Presensi</h3>
        <button type="button" class="btn-close" aria-label="Tutup modal" onclick={closeModal}>
          <Icon name="x" size={20} />
        </button>
      </div>
      <div class="modal-body">
        {#if modalConfigError}
          <div class="alert-error">{modalConfigError}</div>
        {/if}
        <div class="form-grid">
          <div class="form-group">
            <label for="cfg-jam-masuk">Jam Masuk</label><input
              id="cfg-jam-masuk"
              type="time"
              class="form-input"
              bind:value={form.jam_masuk}
            />
          </div>
          <div class="form-group">
            <label for="cfg-jam-pulang">Jam Pulang</label><input
              id="cfg-jam-pulang"
              type="time"
              class="form-input"
              bind:value={form.jam_pulang}
            />
          </div>
          <div class="form-group">
            <label for="cfg-batas-telat">Batas Telat (menit)</label><input
              id="cfg-batas-telat"
              type="number"
              class="form-input"
              bind:value={form.batas_telat}
              min="0"
              max="120"
            />
          </div>
          <div class="form-group">
            <label for="cfg-radius-meter">Radius (meter)</label><input
              id="cfg-radius-meter"
              type="number"
              class="form-input"
              bind:value={form.radius_meter}
              min="1"
              max="500"
            />
          </div>
        </div>
        <div class="form-group" style="margin-top:1.5rem">
          <p class="field-hint-label">Pilih Titik Lokasi atau Masukkan Manual</p>
          <div id="modal-map" class="modal-map"></div>

          <div class="form-grid" style="margin-top: 1rem;">
            <div class="form-group">
              <label for="cfg-lat">Latitude</label>
              <input
                id="cfg-lat"
                type="number"
                step="any"
                class="form-input"
                bind:value={form.latitude}
                oninput={handleCoordinateInput}
              />
            </div>
            <div class="form-group">
              <label for="cfg-lng">Longitude</label>
              <input
                id="cfg-lng"
                type="number"
                step="any"
                class="form-input"
                bind:value={form.longitude}
                oninput={handleCoordinateInput}
              />
            </div>
          </div>
        </div>
      </div>
      <div class="modal-footer">
        <button type="button" class="btn-secondary" onclick={closeModal} disabled={saving}>Batal</button>
        <button type="button" class="btn-primary" onclick={handleSave} disabled={saving}
          >{saving ? 'Menyimpan...' : 'Simpan'}</button
        >
      </div>
    </div>
  </div>
{/if}

<!-- MODAL MANUAL UPSERT -->
{#if showManualModal}
  <div class="modal-overlay" role="presentation" onclick={(e) => { if (e.target === e.currentTarget && !savingManual) showManualModal = false; }}>
    <div class="modal-content" style="max-width: 400px;" role="dialog" aria-modal="true" aria-labelledby="modal-manual-title">
      <div class="modal-header">
        <h3 id="modal-manual-title">{isEditingManual ? 'Edit Presensi' : 'Tambah Presensi Manual'}</h3>
        <button type="button" class="btn-close" aria-label="Tutup modal" onclick={() => showManualModal = false}>
          <Icon name="x" size={20} />
        </button>
      </div>
      <div class="modal-body">
        {#if modalManualError}
          <div class="alert-error">{modalManualError}</div>
        {/if}
        <div class="form-group" style="margin-bottom: 1rem;">
          <label for="manual-guru">Guru</label>
          {#if isEditingManual}
            <input id="manual-guru" type="text" class="form-input" disabled value={manualForm.nama_lengkap} />
          {:else}
            <select id="manual-guru" class="form-input" bind:value={manualForm.guru_id}>
              <option value={0}>-- Pilih Guru --</option>
              {#each guruList as g}
                <option value={g.id}>{g.nama_lengkap}</option>
              {/each}
            </select>
          {/if}
        </div>
        <div class="form-group" style="margin-bottom: 1rem;">
          <label for="manual-tanggal">Tanggal</label>
          <input id="manual-tanggal" type="date" class="form-input" disabled={isEditingManual} bind:value={manualForm.tanggal} />
        </div>
        <div class="form-group" style="margin-bottom: 1rem;">
          <label for="manual-jam-masuk">Jam Masuk</label>
          <input id="manual-jam-masuk" type="time" class="form-input" bind:value={manualForm.waktu_masuk} />
        </div>
        <div class="form-group" style="margin-bottom: 1rem;">
          <label for="manual-jam-pulang">Jam Pulang</label>
          <input id="manual-jam-pulang" type="time" class="form-input" bind:value={manualForm.waktu_pulang} />
        </div>
        <div class="form-group" style="margin-bottom: 1rem;">
          <label for="manual-status">Status</label>
          <select id="manual-status" class="form-input" bind:value={manualForm.status}>
            <option value="Hadir">Hadir</option>
            <option value="Terlambat">Terlambat</option>
            <option value="Izin">Izin</option>
            <option value="Sakit">Sakit</option>
            <option value="Alpha">Alpha</option>
          </select>
        </div>
      </div>
      <div class="modal-footer">
        <button type="button" class="btn-secondary" onclick={() => showManualModal = false} disabled={savingManual}>Batal</button>
        <button type="button" class="btn-primary" onclick={handleSaveManual} disabled={savingManual}>
          {savingManual ? 'Menyimpan...' : 'Simpan'}
        </button>
      </div>
    </div>
  </div>
{/if}

  <!-- KOP SURAT HIDDEN UNTUK EKSPOR PDF -->
  <div id="kop-surat-tabel" style="display: none; background: white; padding: 20px; color: black; width: 100%;">
    <div style="display: flex; align-items: center; border-bottom: 3px solid black; padding-bottom: 10px; margin-bottom: 20px;">
      <div style="flex: 1; text-align: center;">
        <h2 style="margin: 0; font-size: 20px; text-transform: uppercase;">{sekolahInfo?.nama_sekolah || 'SIAKAD NAWAWI'}</h2>
        {#if sekolahInfo?.alamat}
          <p style="margin: 4px 0 0; font-size: 13px;">{sekolahInfo.alamat}{sekolahInfo.kode_pos ? ` (${sekolahInfo.kode_pos})` : ''}</p>
        {/if}
        {#if sekolahInfo?.email || sekolahInfo?.website}
          <p style="margin: 2px 0 0; font-size: 12px;">
            {[sekolahInfo.email ? `Email: ${sekolahInfo.email}` : '', sekolahInfo.website ? `Web: ${sekolahInfo.website}` : ''].filter(Boolean).join(' | ')}
          </p>
        {/if}
      </div>
    </div>
    <div style="text-align: center; margin-bottom: 20px;">
      <h3 style="margin: 0; font-size: 18px; text-decoration: underline;">LAPORAN PRESENSI GURU</h3>
      <p style="margin: 5px 0 0 0; font-size: 14px;">Periode: {filterMonth}/{filterYear} (Total {pdfRows.length} catatan)</p>
    </div>
    
    <table style="width: 100%; border-collapse: collapse; font-size: 12px;">
      <thead>
        <tr>
          <th style="border: 1px solid black; padding: 8px; background-color: #f3f4f6;">Tanggal</th>
          <th style="border: 1px solid black; padding: 8px; background-color: #f3f4f6;">Nama Guru</th>
          <th style="border: 1px solid black; padding: 8px; background-color: #f3f4f6;">Jam Masuk</th>
          <th style="border: 1px solid black; padding: 8px; background-color: #f3f4f6;">Jam Pulang</th>
          <th style="border: 1px solid black; padding: 8px; background-color: #f3f4f6;">Status</th>
        </tr>
      </thead>
      <tbody>
        {#each pdfRows as r, idx (`${r.tanggal}-${r.nama_lengkap}-${idx}`)}
          <tr>
            <td style="border: 1px solid black; padding: 8px;">{new Date(r.tanggal).toLocaleDateString('id-ID')}</td>
            <td style="border: 1px solid black; padding: 8px;">{r.nama_lengkap}</td>
            <td style="border: 1px solid black; padding: 8px; text-align: center;">{r.waktu_masuk || '-'}</td>
            <td style="border: 1px solid black; padding: 8px; text-align: center;">{r.waktu_pulang || '-'}</td>
            <td style="border: 1px solid black; padding: 8px; text-align: center;">
              {r.status}
              {#if r.is_suspicious}
                <br><small style="color: red;">⚠️ Suspicious</small>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
    
    <div style="margin-top: 40px; text-align: right; font-size: 14px; padding-right: 40px;">
      <p style="margin-bottom: 55px;">Mengetahui,</p>
      <p style="font-weight: bold; text-decoration: underline; margin: 0;">{sekolahInfo?.kepala_sekolah || 'Kepala Sekolah'}</p>
    </div>
  </div>



<!-- MODAL EKSPOR -->
{#if showExportModal}
  <div
    class="modal-overlay"
    role="presentation"
    onclick={(e) => {
      if (e.target === e.currentTarget && !isExporting) showExportModal = false;
    }}
  >
    <div class="modal-content" style="max-width: 400px;" role="dialog" aria-modal="true" aria-labelledby="modal-export-title">
      <div class="modal-header">
        <h3 id="modal-export-title">Ekspor Riwayat Absensi</h3>
        <button type="button" class="btn-close" aria-label="Tutup modal" onclick={() => showExportModal = false}>
          <Icon name="x" size={20} />
        </button>
      </div>
      <div class="modal-body">
        {#if modalExportError}
          <div class="alert-error">{modalExportError}</div>
        {/if}
        <p class="text-sm text-muted" style="margin-bottom: 1rem;">
          Pilih rentang tanggal riwayat absensi yang ingin Anda unduh (format Excel / CSV).
        </p>
        <div class="form-group">
          <label for="export-start-date">Dari Tanggal</label>
          <input id="export-start-date" type="date" class="form-input" bind:value={exportStartDate} />
        </div>
        <div class="form-group">
          <label for="export-end-date">Sampai Tanggal</label>
          <input id="export-end-date" type="date" class="form-input" bind:value={exportEndDate} />
        </div>
        
        <div style="display: flex; gap: 0.5rem; justify-content: flex-end; margin-top: 1.5rem;">
          <button type="button" class="btn-secondary" onclick={() => showExportModal = false} disabled={isExporting}>Batal</button>
          <button type="button" class="btn-primary" onclick={eksporExcel} disabled={isExporting}>
            {isExporting ? 'Mengekspor...' : 'Unduh File'}
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .card-tabs {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1.5rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    padding-bottom: 0.5rem;
  }
  .tab-btn {
    padding: 0.5rem 1.2rem;
    border-radius: 8px;
    border: none;
    background: transparent;
    font-weight: 600;
    font-size: 0.95rem;
    color: var(--color-text-muted, #64748b);
    cursor: pointer;
    transition: all 0.2s;
  }
  .tab-btn:hover {
    background: var(--color-surface-hover, #f1f5f9);
    color: var(--color-text-main, #1e293b);
  }
  .tab-btn.active {
    background: var(--color-primary, #22c55e);
    color: white;
  }
  .status-badge {
    padding: 0.2rem 0.6rem;
    border-radius: 9999px;
    font-size: 0.75rem;
    font-weight: 600;
  }
  .status-badge.hadir {
    background: #dcfce7;
    color: #15803d;
  }
  .status-badge.telat {
    background: #fef9c3;
    color: #a16207;
  }

  .master-container {
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
    font-family: inherit;
  }
  .loading-state {
    text-align: center;
    padding: 3rem;
  }
  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 1.5rem;
    flex-wrap: wrap;
    gap: 1rem;
  }
  .page-header h2 {
    margin: 0;
    font-size: 1.25rem;
    color: var(--color-text-main, #1e293b);
  }
  .page-subtitle {
    margin: 0.25rem 0 0;
    font-size: 0.85rem;
    color: var(--color-text-muted, #64748b);
  }
  .alert-error {
    background: #fee2e2;
    color: #b91c1c;
    padding: 1rem;
    border-radius: 8px;
    margin-bottom: 1rem;
    font-size: 0.9rem;
  }
  .alert-success {
    background: #dcfce7;
    color: #15803d;
    padding: 1rem;
    border-radius: 8px;
    margin-bottom: 1rem;
    font-size: 0.9rem;
  }
  .card {
    background: var(--color-surface, #fff);
    border-radius: 12px;
    box-shadow: var(--shadow-sm, 0 1px 2px rgba(0, 0, 0, 0.05));
    padding: 1.5rem;
  }
  .map-card {
    padding: 0;
    overflow: hidden;
  }
  .main-map {
    height: 420px;
    width: 100%;
    z-index: 1;
  }
  .table-wrapper {
    overflow-x: auto;
  }
  .data-table {
    width: 100%;
    border-collapse: collapse;
    min-width: 500px;
  }
  .data-table th,
  .data-table td {
    padding: 0.75rem 1rem;
    text-align: left;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    font-size: 0.9rem;
  }
  .data-table th {
    font-weight: 600;
    color: var(--color-text-muted);
    background: var(--color-surface-hover, #f1f5f9);
    text-transform: uppercase;
    font-size: 0.75rem;
    letter-spacing: 0.05em;
  }
  .data-table tbody tr:hover {
    background: var(--color-background, #f8fafc);
  }
  .font-medium {
    font-weight: 600;
    color: var(--color-text-main, #1e293b);
  }
  .text-sm {
    font-size: 0.85rem;
  }
  .text-muted {
    color: var(--color-text-muted, #64748b);
  }
  .text-center {
    text-align: center;
  }
  .badge-loc {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    background: var(--color-primary, #22c55e);
    color: white;
    border-radius: 50%;
    font-size: 0.75rem;
    font-weight: 700;
  }
  .badge-radius {
    padding: 0.2rem 0.6rem;
    border-radius: 9999px;
    font-size: 0.75rem;
    font-weight: 600;
    background: rgba(34, 197, 94, 0.1);
    color: var(--color-primary, #22c55e);
  }
  .btn-primary {
    background: var(--color-primary, #22c55e);
    color: white;
    border: none;
    padding: 0.6rem 1.2rem;
    border-radius: 8px;
    font-weight: 600;
    font-family: inherit;
    font-size: 0.9rem;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    cursor: pointer;
    transition: background 0.2s;
  }
  .btn-primary:hover {
    background: var(--color-primary-hover, #16a34a);
  }
  .btn-primary:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
  .btn-secondary {
    background: transparent;
    border: 1px solid var(--color-border, #e2e8f0);
    padding: 0.6rem 1.2rem;
    border-radius: 8px;
    font-weight: 600;
    font-family: inherit;
    font-size: 0.9rem;
    cursor: pointer;
    color: var(--color-text-muted);
  }
  .btn-secondary:hover {
    background: var(--color-surface-hover, #f1f5f9);
  }
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(15, 23, 42, 0.6);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    animation: fadeIn 0.2s ease-out;
  }
  .modal-content {
    background: white;
    border-radius: 16px;
    width: 100%;
    max-width: 640px;
    box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1);
    display: flex;
    flex-direction: column;
    max-height: 90vh;
  }
  .modal-header {
    padding: 1.25rem 1.5rem;
    border-bottom: 1px solid #e2e8f0;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .modal-header h3 {
    margin: 0;
    color: #1e293b;
    font-size: 1.1rem;
  }
  .btn-close {
    background: transparent;
    border: none;
    color: #94a3b8;
    cursor: pointer;
    padding: 0.25rem;
    border-radius: 4px;
  }
  .btn-close:hover {
    color: #334155;
    background: #f1f5f9;
  }
  .modal-body {
    padding: 1.5rem;
    overflow-y: auto;
  }
  .modal-footer {
    padding: 1.25rem 1.5rem;
    border-top: 1px solid #e2e8f0;
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
  }
  .form-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1.25rem;
  }
  @media (max-width: 500px) {
    .form-grid {
      grid-template-columns: 1fr;
    }
    .modal-content {
      max-width: 95vw;
    }
  }
  .form-group label,
  .field-hint-label {
    display: block;
    font-size: 0.85rem;
    font-weight: 600;
    color: var(--color-text-main, #1e293b);
    margin: 0 0 0.4rem;
  }
  .riwayat-toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    align-items: center;
  }
  .toolbar-group {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    align-items: center;
  }
  .btn-amber {
    background: #d97706 !important;
    color: white !important;
    border-color: #d97706 !important;
  }
  .btn-purple {
    background: #9333ea !important;
    color: white !important;
    border-color: #9333ea !important;
  }
  .btn-emerald {
    background: #059669 !important;
    color: white !important;
    border-color: #059669 !important;
  }
  .btn-danger-solid {
    background: #dc2626 !important;
    color: white !important;
    border-color: #dc2626 !important;
  }
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }
  .form-input {
    width: 100%;
    box-sizing: border-box;
    padding: 0.65rem 0.85rem;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 8px;
    background: white;
    color: var(--color-text-main, #1e293b);
    font-family: inherit;
    font-size: 0.9rem;
    transition: all 0.2s;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
  }
  .form-input:focus {
    outline: none;
    border-color: var(--color-primary, #22c55e);
    box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.1);
  }
  .modal-map {
    height: 250px;
    width: 100%;
    border-radius: 10px;
    border: 1px solid var(--color-border, #e2e8f0);
    z-index: 1;
    overflow: hidden;
    margin-top: 0.4rem;
  }
  .coordinates-info {
    display: inline-flex;
    gap: 1rem;
    margin-top: 0.5rem;
    font-size: 0.8rem;
    color: var(--color-text-muted);
    background: var(--color-surface-hover, #f1f5f9);
    padding: 0.4rem 0.75rem;
    border-radius: 6px;
  }
  @keyframes fadeIn {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }
  .reminder-kpi-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 1rem;
    margin-bottom: 1.5rem;
  }
  .reminder-kpi-card {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }
  .kpi-label {
    font-size: 0.78rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--color-text-muted, #64748b);
  }
  .kpi-value {
    font-size: 1.35rem;
    font-weight: 800;
    color: var(--color-text-main, #1e293b);
  }
  .kpi-value.kpi-active {
    color: #16a34a;
  }
  .kpi-sub {
    font-size: 0.8rem;
    color: var(--color-text-muted, #64748b);
  }
  .reminder-switch-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding-bottom: 1rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    flex-wrap: wrap;
  }
  .toggle-pill {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.45rem 0.9rem;
    border-radius: 9999px;
    background: #f1f5f9;
    font-weight: 700;
    font-size: 0.85rem;
    cursor: pointer;
    color: var(--color-text-main, #1e293b);
  }
  .reminder-rule-box {
    background: #f8fafc;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 10px;
    padding: 1rem;
  }
  .rule-check {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    font-weight: 700;
    font-size: 0.92rem;
    color: var(--color-text-main, #1e293b);
    cursor: pointer;
  }
  .reminder-footer-bar {
    margin-top: 1.25rem;
    padding-top: 1rem;
    border-top: 1px solid var(--color-border, #e2e8f0);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    flex-wrap: wrap;
  }
  .status-badge.muted-badge {
    background: #f1f5f9;
    color: #64748b;
  }
  .btn-xs {
    padding: 0.35rem 0.7rem;
    font-size: 0.78rem;
  }
</style>
