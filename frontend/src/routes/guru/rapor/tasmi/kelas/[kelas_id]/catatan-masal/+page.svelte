<script>
  import AlquranCatatanMasalPage from '$lib/components/rapor/AlquranCatatanMasalPage.svelte';
</script>

<AlquranCatatanMasalPage
  headTitle="Catatan Ujian Tasmi'"
  title="Catatan Ujian Tasmi'"
  backPath="/guru/rapor/tasmi"
  masalEndpoint="tasmi-masal"
  mode="tasmi"
  version="v1"
  hasTahapSelector={true}
  emptyEntityError="Gagal memuat data rapor tasmi"
/>
