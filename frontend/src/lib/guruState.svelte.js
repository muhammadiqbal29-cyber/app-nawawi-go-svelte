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
  lastSyncedAt = $state(0);
  lastSyncedUserKey = $state('');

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
    this.lastSyncedAt = 0;
    this.lastSyncedUserKey = '';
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
    if (key && (key.startsWith('siakad_offline_') || key.startsWith('siakad_precache_done_'))) {
      localStorage.removeItem(key);
    }
  }
  guruState.reset();
}

export const guruState = new GuruState();
