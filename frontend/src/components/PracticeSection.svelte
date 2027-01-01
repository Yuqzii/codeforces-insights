<script>
	import Error from "./Error.svelte";
	import ProblemContainer from "./ProblemContainer.svelte";
	import RatingSlider from "./RatingSlider.svelte";
	import { problemState, rangeReason } from "../state/recommendation.svelte.js";
</script>

<section id="practice-section" class="main-section" tabindex="-1" aria-labelledby="practice-heading">
	<h2 id="practice-heading" class="glow-text">Practice</h2>
	{#if rangeReason.text}
		<p>{rangeReason.text}</p>
	{/if}
	<RatingSlider />
	{#if problemState.error}
		<Error error={problemState.error} />
	{:else if problemState.data}
		{#key problemState.data}
			<ProblemContainer
				problems={problemState.data}
				stale={problemState.loading}
			/>
		{/key}
	{/if}
</section>

<style>
	p {
		text-align: center;
		text-wrap: pretty;
	}
</style>
