<script>
	import { getRatingColor } from "../state/chart-state.svelte.js";

	const { value } = $props();
</script>

{#if value === undefined}
	<span>–</span>
{:else}
	<span
		class="glow-color weight-450"
		style:--text-color={getRatingColor(value)}
	>{value}</span>
{/if}
