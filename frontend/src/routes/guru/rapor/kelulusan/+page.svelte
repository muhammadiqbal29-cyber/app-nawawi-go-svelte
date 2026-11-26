<script>
  import { goto } from '$app/navigation';
  import RaporStudentBrowser from '$lib/components/rapor/RaporStudentBrowser.svelte';
  import {
    createCatatanMasalHrefBuilder,
    createPrintMasalHrefBuilder,
    createTahfizSiswaHrefBuilder,
    createTahfizStatusLoader
  } from '$lib/components/rapor/raporBrowserUtils.js';

  async function redirectIfV2Enabled(sekolahId, state) {
    if (typeof window === 'undefined' || !sekolahId) return true;
    let isV2 = Boolean(state.aksesMap?.[sekolahId]?.includes('input_tahfiz_v2'));
    if (!isV2) {
      const sekolah = (state.sekolahList || []).find((s) => s.id == sekolahId);
      if (sekolah?.fitur) {
        try {
          isV2 = JSON.parse(sekolah.fitur).includes('input_tahfiz_v2');
        } catch {
          // ignore malformed json fitur
        }
      }
    }
    if (isV2) {
      goto(`/guru/rapor/kelulusan-v2${window.location.search}`, { replaceState: true });
      return false;
    }
    return true;
  }
</script>

<RaporStudentBrowser
  headTitle="Rapor Ujian Kelulusan - SIAKAD"
  title="Rapor Ujian Kelulusan"
  subtitle="Pilih kelas lalu pilih siswa untuk melihat rapor ujian kelulusan."
  sessionKey="rapor_kelulusan_kelas"
  unscoredLabel="Belum Ujian"
  kelasQueryParams={{ jenis_penilaian: 'kelulusan' }}
  beforeLoadClasses={redirectIfV2Enabled}
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('kelulusan')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('ujian-tahfiz', {
    jenis_penilaian: 'kelulusan',
    back: '/guru/rapor/kelulusan'
  })}
  buildSiswaHref={createTahfizSiswaHrefBuilder('kelulusan')}
  loadStatusMap={createTahfizStatusLoader({ version: 'v1', jenisPenilaian: 'kelulusan' })}
/>
