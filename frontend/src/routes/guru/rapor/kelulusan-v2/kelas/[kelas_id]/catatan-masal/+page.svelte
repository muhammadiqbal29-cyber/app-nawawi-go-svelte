<script>
  import AlquranCatatanMasalPage from '$lib/components/rapor/AlquranCatatanMasalPage.svelte';
</script>

<AlquranCatatanMasalPage
  headTitle="Catatan Kelulusan"
  title="Catatan Kelulusan"
  backPath="/guru/rapor/kelulusan-v2"
  masalEndpoint="siswa"
  mode="kelulusan"
  version="v2"
  jenisRapor="kelulusan"
  emptyEntityError="Gagal memuat data siswa"
/>
