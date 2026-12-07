<script>
  import RaporStudentBrowser from '$lib/components/rapor/RaporStudentBrowser.svelte';
  import {
    createCatatanMasalHrefBuilder,
    createPrintMasalHrefBuilder,
    createTahfizSiswaHrefBuilder,
    createTahfizStatusLoader
  } from '$lib/components/rapor/raporBrowserUtils.js';
</script>

<RaporStudentBrowser
  headTitle="Rapor Ujian Kelulusan - SIAKAD"
  title="Rapor Ujian Kelulusan"
  subtitle="Pilih kelas lalu pilih siswa untuk melihat rapor ujian kelulusan."
  sessionKey="rapor_kelulusan_kelas"
  unscoredLabel="Belum Ujian"
  kelasQueryParams={{ jenis_penilaian: 'kelulusan' }}
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('kelulusan')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('ujian-tahfiz', {
    jenis_penilaian: 'kelulusan',
    back: '/guru/rapor/kelulusan'
  })}
  buildSiswaHref={createTahfizSiswaHrefBuilder('kelulusan')}
  loadStatusMap={createTahfizStatusLoader({ jenisPenilaian: 'kelulusan' })}
/>
