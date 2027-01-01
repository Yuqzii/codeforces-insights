<script>
	import UserInfoCard from "./UserInfoCard.svelte";
	import SolvedRatingsCard from "./SolvedRatingsCard.svelte";
	import SolvedTagsCard from "./SolvedTagsCard.svelte";
	import RatingHistoryCard from "./RatingHistoryCard.svelte";
	import PracticeSection from "./PracticeSection.svelte";

	const { sections } = $props();
</script>

<div class="results">
	<section id="analytics-section" aria-label="Handle overview">
		<UserInfoCard />
	</section>
	<nav aria-label="Analytics sections" class="depth-2">
		{#each sections as { id, label } (id)}
			<a href="#{id}" class="depth-1 depth1-interactive">{label}</a>
		{/each}
	</nav>
	<div class="charts">
		<SolvedRatingsCard />
		<SolvedTagsCard />
		<RatingHistoryCard />
	</div>
	<PracticeSection />
</div>

<style>
	.results {
		--links-height: 56px;
		--links-top: var(--nav-height);

		padding-top: 3rem;
	}

	section,
	nav,
	.charts {
		width: var(--content-width);
		margin-inline: auto;
	}

	nav {
		position: sticky;
		top: var(--links-top);
		z-index: 1;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		box-sizing: border-box;
		height: var(--links-height);
		margin-block: 0.75rem 1rem;
		padding: 6px;
		border-radius: 0.65rem;
	}

	nav a {
		display: grid;
		align-items: center;
		flex: none;
		min-height: 44px;
		padding-inline: 0.75rem;
		border-radius: 0.45rem;
		color: var(--fg);
		text-decoration: none;
		white-space: nowrap;
	}

	.charts {
		display: grid;
		gap: 1rem;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		grid-auto-rows: clamp(400px, 32.5vw, 45vh);
		grid-template-areas:
			"solved-ratings solved-ratings solved-tags"
			"rating-history rating-history rating-history";
	}

	.results :global(:is(#solved-ratings-card, #solved-tags-card, #rating-history-card, #practice-section)) {
		scroll-margin-top: calc(var(--links-height) + 2.95rem);
	}

	@media (max-width: 1200px) {
		.charts {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			grid-auto-rows: 55vh;
			grid-template-areas:
				"solved-ratings solved-tags"
				"rating-history rating-history";
		}
	}

	@media (max-width: 600px) {
		.results {
			--links-top: var(--mobile-nav-height);
		}

		nav {
			display: grid;
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}

		nav a {
			padding-inline: 0;
			text-align: center;
			white-space: normal;
		}

		.results :global(:is(#solved-ratings-card, #solved-tags-card, #rating-history-card, #practice-section)) {
			scroll-margin-top: calc(var(--links-height) + 0.75rem);
		}

		.charts {
			grid-template-columns: minmax(0, 1fr);
			grid-auto-rows: auto;
			grid-template-areas:
				"solved-ratings"
				"solved-tags"
				"rating-history";
		}
	}
</style>
