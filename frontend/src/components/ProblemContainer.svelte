<script>
	import ProblemCard from "./ProblemCard.svelte";

	const { problems } = $props();
</script>

<div id="problem-container">
	{#each problems as problem}
		<ProblemCard {problem} />
	{/each}
</div>
