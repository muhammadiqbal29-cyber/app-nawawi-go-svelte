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
  sessionKey="rapor_kelulusan_v2_kelas"
  unscoredLabel="Belum Ujian"
  kelasQueryParams={{ jenis_penilaian: 'kelulusan' }}
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('kelulusan-v2')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('kelulusan-v2')}
  buildSiswaHref={createTahfizSiswaHrefBuilder('kelulusan-v2')}
  loadStatusMap={createTahfizStatusLoader({ version: 'v2', jenisPenilaian: 'kelulusan' })}
/>
