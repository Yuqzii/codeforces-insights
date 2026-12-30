<script>
	import Error from "./Error.svelte";
	import ProblemContainer from "./ProblemContainer.svelte";
	import RatingSlider from "./RatingSlider.svelte";
	import { problemState, refreshProblems } from "../state/recommendation.svelte.js";
</script>

<section id="practice-section" class="main-section">
	<h2 class="glow-text">Practice</h2>
	<RatingSlider onChange={refreshProblems} />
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
