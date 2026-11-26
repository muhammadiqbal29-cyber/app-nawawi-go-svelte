<script>
  import RaporStudentBrowser from '$lib/components/rapor/RaporStudentBrowser.svelte';
  import {
    createCatatanMasalHrefBuilder,
    createTasmiSiswaHrefBuilder,
    createTasmiStatusLoader
  } from '$lib/components/rapor/raporBrowserUtils.js';
</script>

<RaporStudentBrowser
  headTitle="Rapor Ujian Tasmi' - SIAKAD"
  title="Rapor Ujian Tasmi'"
  subtitle="Pilih kelas lalu pilih siswa untuk melihat rapor ujian tasmi'."
  sessionKey="rapor_tasmi_v2_kelas"
  unscoredLabel="Belum Tasmi"
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('tasmi-v2')}
  buildSiswaHref={createTasmiSiswaHrefBuilder('tasmi-v2')}
  loadStatusMap={createTasmiStatusLoader({ version: 'v2' })}
/>
