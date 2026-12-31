<script>
	import ProblemCard from "./ProblemCard.svelte";

	const { problems, stale = false } = $props();
</script>

<div class="problem-container" class:stale>
	{#each problems as problem (`${problem.contestId}${problem.index}`)}
		<ProblemCard {problem} />
	{/each}
</div>

<style>
	.problem-container {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 400px), 1fr));
		gap: 1rem;
		/* Stops the browser from scrolling to follow cards that move when the list changes. */
		overflow-anchor: none;
	}

	.stale {
		opacity: 0.2;
	}
</style>
