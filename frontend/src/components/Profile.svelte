<script>
	import ContestList from "./ContestList.svelte";
	import PracticeSection from "./PracticeSection.svelte";
	import ProfileCard from "./ProfileCard.svelte";
	import ProfileChart from "./ProfileChart.svelte";
	import RatingCard from "./RatingCard.svelte";
	import SolvedRatingsCard from "./SolvedRatingsCard.svelte";
	import SolvedTagsCard from "./SolvedTagsCard.svelte";
	import { performanceState, ratingState, submissionState } from "../chart-state.svelte.js";
	import { buildTimeline, findBranchPoint, isPlotted, ratingsAt } from "../contest-timeline.js";
	import { contestState, virtualState } from "../profile.svelte.js";

	const DATA_SOURCES = [
		{ title: "Couldn't load ratings", state: ratingState },
		{ title: "Couldn't load performance", state: performanceState },
		{ title: "Couldn't load virtual ratings", state: virtualState },
		{ title: "Couldn't load submissions", state: submissionState },
		{ title: "Couldn't load contest details", state: contestState },
	];

	const { handle } = $props();

	let scope = $state("all");
	let pickedId = $state();
	let cards = $state();

	const contests = $derived(buildTimeline({
		ratings: ratingState.data ?? [],
		performance: performanceState.data ?? [],
		virtual: virtualState.data ?? [],
		submissions: submissionState.data ?? [],
		details: contestState.data ?? new Map(),
	}));
	const branch = $derived(findBranchPoint(contests, virtualState.data ?? []));
	const picked = $derived(contests.find((contest) => contest.id === pickedId));
	const ratings = $derived(ratingsAt(contests, picked));
	const errors = $derived(DATA_SOURCES.filter(({ state }) => state.error));

	const hasChart = $derived(contests.some(isPlotted));
	const isListLoading = $derived(
		ratingState.loading || submissionState.loading || contestState.loading,
	);

	function pick(contest) {
		pickedId = contest?.id;
	}

	function toggleScope(value) {
		scope = scope === value ? "all" : value;
	}

	function clearIfOutside(target) {
		if (!target.closest(".chart, .contest-card")) pickedId = undefined;
	}
</script>

<svelte:window onclick={(e) => clearIfOutside(e.target)} />

<main>
	<section class="overview">
		{#if hasChart && cards}
			<ProfileChart {contests} {branch} {scope} {cards} {picked} onPick={pick} />
		{/if}
		<header>
			<div bind:this={cards}>
				<ProfileCard {handle} contest={picked} />
				<div class="ratings" role="group" aria-label="Show contests">
					<RatingCard
						label="Rating"
						color="var(--orange)"
						{...ratings.official}
						loading={ratingState.loading}
						failed={Boolean(ratingState.error)}
						pressed={scope === "official"}
						dimmed={scope === "virtual"}
						onclick={() => toggleScope("official")}
					/>
					<RatingCard
						label="Virtual rating"
						color="var(--aqua)"
						{...ratings.virtual}
						loading={virtualState.loading}
						failed={Boolean(virtualState.error)}
						pressed={scope === "virtual"}
						dimmed={scope === "official"}
						onclick={() => toggleScope("virtual")}
					/>
				</div>
			</div>
		</header>
	</section>

	<div class="details">
		<ContestList
			{contests}
			{scope}
			{picked}
			{errors}
			loading={isListLoading}
			onScope={(value) => (scope = value)}
			onPick={pick}
		/>
		<div class="solved">
			<SolvedRatingsCard compact />
			<SolvedTagsCard compact />
		</div>
	</div>

	<PracticeSection />
</main>

<style>
	.overview {
		position: relative;
		height: 100vh;
		height: 100svh;
		min-height: 36rem;
	}

	/* Bottom gradient and shadow */
	.overview::after {
		content: "";
		position: absolute;
		inset: 0;
		box-shadow: 0 2px 8px var(--bg1);
		background: linear-gradient(to bottom, transparent 85%, var(--bg));
		pointer-events: none;
	}

	header {
		position: absolute;
		z-index: 1;
		top: 0;
		left: calc((100% - var(--content-width)) / 2);
		width: var(--content-width);
		padding-top: calc(var(--nav-height) + 0.8rem);
		pointer-events: none;
	}

	header > div {
		width: min(100%, 48rem);
	}

	.ratings {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: clamp(0.6rem, 2vw, 1rem);
		margin-top: clamp(0.6rem, 2vw, 1rem);
	}

	.details {
		display: grid;
		gap: 1rem;
		width: var(--content-width);
		margin: 0 auto;
		padding-top: 3rem;
	}

	.solved {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		grid-auto-rows: clamp(340px, 27vw, 42vh);
		gap: 1rem;
	}

	.solved :global(h3) {
		font-size: 1.25rem;
	}

	/* Leaves room for the start of the contests on the first screen. */
	@media (max-width: 699px) {
		.overview {
			height: auto;
			min-height: 0;
		}

		header {
			position: relative;
			padding-bottom: clamp(200px, 32svh, 300px);
		}

		.details {
			padding-top: 0.25rem;
		}
	}

	@media (max-width: 900px) {
		.solved {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
