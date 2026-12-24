<script>
	import UserInfoCard from "./UserInfoCard.svelte";
	import SolvedRatingsCard from "./SolvedRatingsCard.svelte";
	import SolvedTagsCard from "./SolvedTagsCard.svelte";
	import RatingHistoryCard from "./RatingHistoryCard.svelte";
</script>

<section id="analytics-section" class="main-section">
	<h2 class="glow-text">Analytics</h2>
	<div>
		<UserInfoCard />
		<SolvedRatingsCard />
		<SolvedTagsCard />
		<RatingHistoryCard />
	</div>
</section>

<style>
	div {
		display: grid;
		gap: 1rem;
		grid-template-columns: repeat(3, 1fr);
		grid-auto-rows: clamp(400px, 32.5vw, 45vh);
		grid-template-areas:
			"user-info solved-ratings solved-ratings"
			"rating-history rating-history solved-tags";
		margin-bottom: 3rem;
	}

	section :global(.analytics-header) {
		display: flex;
		justify-content: space-between;
	}

	section :global(.analytics-header h3) {
		margin: 0;
		font-size: 1.5rem;
	}

	section :global(.analytics-content) {
		position: relative;
		display: flex;
		min-height: 0;
		flex: 1;
		flex-direction: column;
	}

	@media (max-width: 1200px) {
		div {
			grid-template-columns: 1fr 1fr;
			grid-auto-rows: 55vh;
			grid-template-areas:
				"user-info solved-tags"
				"solved-ratings solved-ratings"
				"rating-history rating-history";
		}
	}

	@media (max-width: 600px) {
		div {
			grid-template-columns: 1fr;
			grid-auto-rows: 55vh;
			grid-template-areas:
				"user-info"
				"solved-tags"
				"solved-ratings"
				"rating-history";
		}
	}
</style>
