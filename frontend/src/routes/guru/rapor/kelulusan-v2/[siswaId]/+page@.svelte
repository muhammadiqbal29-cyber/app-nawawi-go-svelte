<script>
  import { page } from '$app/stores';
  import RedirectRoute from '$lib/components/ui/RedirectRoute.svelte';
</script>

<RedirectRoute to={`/guru/rapor/kelulusan/${$page.params.siswaId}${$page.url.search}`} />
