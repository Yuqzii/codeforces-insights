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
			grid-template-columns: minmax(0, 1fr);
			grid-auto-rows: auto;
			grid-template-areas:
				"user-info"
				"solved-tags"
				"solved-ratings"
				"rating-history";
		}
	}
</style>
