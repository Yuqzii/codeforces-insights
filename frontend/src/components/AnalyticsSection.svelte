<script>
	import { performanceState, ratingState, solvedStats } from "../state/chart-state.svelte.js";
	import { practiceFromAnalytics } from "../state/recommendation.svelte.js";
	import { user } from "../state/user.svelte.js";
	import UserInfoCard from "./UserInfoCard.svelte";
	import SolvedRatingsCard from "./SolvedRatingsCard.svelte";
	import SolvedTagsCard from "./SolvedTagsCard.svelte";
	import RatingHistoryCard from "./RatingHistoryCard.svelte";

	const practiceReady = $derived(
		user.data && !user.loading && !user.error &&
		solvedStats.data && !solvedStats.loading && !solvedStats.error &&
		(user.data.rating === undefined || (!ratingState.loading && !performanceState.loading)),
	);

	function startPractice() {
		practiceFromAnalytics({
			rating: user.data.rating,
			performance: performanceState.data,
			solved: solvedStats.data,
		});
		const target = document.getElementById("practice-section");
		target.focus({ preventScroll: true });
		target.scrollIntoView({
			behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth",
		});
	}
</script>

<section id="analytics-section" class="main-section">
	<header>
		<h2 class="glow-text">Analytics</h2>
		<button
			type="button"
			class="depth-1 depth1-interactive"
			disabled={!practiceReady}
			onclick={startPractice}
		>
			Practice from here
		</button>
	</header>
	<div>
		<UserInfoCard />
		<SolvedRatingsCard />
		<SolvedTagsCard />
		<RatingHistoryCard />
	</div>
</section>

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 1rem 1.5rem;
		margin-bottom: 2.9rem;
	}

	h2 {
		margin: 0;
	}

	button {
		min-height: 44px;
	}

	button:disabled {
		opacity: 0.5;
		cursor: default;
	}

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
