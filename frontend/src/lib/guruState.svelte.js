class GuruState {
  activeSekolahId = $state(null);
  activeSekolahName = $state('');
  sekolahList = $state([]);
  aksesMap = $state({});
  showJenjangModal = $state(false);

  // State untuk Tahun Ajaran & Semester
  activeTahunId = $state(null);
  activeSemesterId = $state(null);
  activeTahunName = $state('');
  tahunList = $state([]);
  showTahunModal = $state(false);

  reset() {
    this.activeSekolahId = null;
    this.activeSekolahName = '';
    this.sekolahList = [];
    this.aksesMap = {};
    this.showJenjangModal = false;
    this.activeTahunId = null;
    this.activeSemesterId = null;
    this.activeTahunName = '';
    this.tahunList = [];
    this.showTahunModal = false;
  }
}

export function clearGuruSessionStorage() {
  if (typeof window === 'undefined') return;
  [
    'siakad_role',
    'siakad_active_sekolah_id',
    'siakad_active_sekolah_name',
    'siakad_active_ta_id',
    'siakad_active_sem_id',
    'siakad_active_ta_name',
    'siakad_offline_sekolahList',
    'siakad_offline_aksesMap',
    'siakad_offline_tahunList'
  ].forEach((k) => localStorage.removeItem(k));
  for (let i = localStorage.length - 1; i >= 0; i--) {
    const key = localStorage.key(i);
    if (key && key.startsWith('siakad_offline_')) {
      localStorage.removeItem(key);
    }
  }
  if (window.sessionStorage) {
    for (let i = window.sessionStorage.length - 1; i >= 0; i--) {
      const key = window.sessionStorage.key(i);
      if (key && key.startsWith('siakad_precache_done_')) {
        window.sessionStorage.removeItem(key);
      }
    }
  }
}

export const guruState = new GuruState();
