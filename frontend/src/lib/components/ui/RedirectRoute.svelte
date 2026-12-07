<script>
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';

  let { to = '/guru' } = $props();

  onMount(() => {
    goto(to, { replaceState: true });
  });
</script>

<div style="padding: 2rem; text-align: center; color: #64748b; font-size: 0.9rem;">
  Mengalihkan ke halaman penilaian terpadu...
</div>
