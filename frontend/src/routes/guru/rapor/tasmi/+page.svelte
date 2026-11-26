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
  sessionKey="rapor_tasmi_kelas"
  unscoredLabel="Belum Tasmi"
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('tasmi')}
  buildSiswaHref={createTasmiSiswaHrefBuilder('tasmi')}
  loadStatusMap={createTasmiStatusLoader({ version: 'v1' })}
/>
