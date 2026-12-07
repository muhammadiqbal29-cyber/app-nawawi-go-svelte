<script>
  import { page } from '$app/stores';
  import RedirectRoute from '$lib/components/ui/RedirectRoute.svelte';
</script>

<RedirectRoute to={`/guru/rapor/ujian-tahfiz/${$page.params.siswaId}${$page.url.search}`} />
