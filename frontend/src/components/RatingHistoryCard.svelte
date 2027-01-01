<script>
	import { MediaQuery } from "svelte/reactivity";
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import { observeAndAnimate } from "../entrance-anim.js";
	import {
		ANIM_DURATION,
		chartColors,
		performanceState,
		ratingRanges,
		ratingState,
		solvedStats,
	} from "../state/chart-state.svelte.js";

	const DATA_SOURCES = [
		{ title: "Couldn't load ratings", state: ratingState },
		{ title: "Couldn't load performance", state: performanceState },
		{ title: "Couldn't load solved problems", state: solvedStats },
	];

	const RANK_BAR_WIDTH = 5;
	const narrowScreen = new MediaQuery("max-width: 600px");

	// Draws the color of each rank along the sides of the chart.
	const rankBarsPlugin = {
		id: "rankBars",
		afterDraw: ({ ctx, chartArea: { top, bottom, left, right }, scales: { y } }) => {
			const leftBarX = left - RANK_BAR_WIDTH / 2;
			const rightBarX = right + RANK_BAR_WIDTH / 2;

			ctx.save();
			ctx.beginPath();
			ctx.rect(
				left - RANK_BAR_WIDTH,
				top,
				right - left + 2 * RANK_BAR_WIDTH,
				bottom - top,
			);
			ctx.clip();

			ctx.lineWidth = RANK_BAR_WIDTH;
			ratingRanges.forEach(({ min, max, color }) => {
				const minY = y.getPixelForValue(min);
				const maxY = y.getPixelForValue(max);

				ctx.beginPath();
				ctx.strokeStyle = color;
				ctx.moveTo(leftBarX, minY);
				ctx.lineTo(leftBarX, maxY);
				ctx.moveTo(rightBarX, minY);
				ctx.lineTo(rightBarX, maxY);
				ctx.stroke();
			});
			ctx.restore();
		},
	};

	const failed = $derived(DATA_SOURCES.filter(({ state }) => state.error));
	const ratings = $derived(loadedData(ratingState));
	const performance = $derived(loadedData(performanceState));
	const solvedPoints = $derived(
		loadedData(solvedStats)
			.filter((sub) => sub.problem.rating !== undefined)
			.map((sub) => ({
				x: sub.creationTimeSeconds * 1000,
				y: sub.problem.rating,
			})),
	);
	const contestTimes = $derived(
		ratings.map((rating) => rating.ratingUpdateTimeSeconds * 1000),
	);
	const timeRange = $derived(getTimeRange(contestTimes, solvedPoints));
	const config = $derived(timeRange && createConfig(timeRange, narrowScreen.current));

	function loadedData(state) {
		if (state.loading || state.error) return [];
		return state.data ?? [];
	}

	// Returns undefined if there is nothing to show.
	function getTimeRange(contestTimes, solvedPoints) {
		const firstTime = contestTimes[0] ?? solvedPoints[0]?.x;
		if (firstTime === undefined) return undefined;

		const lastTimes = [contestTimes.at(-1), solvedPoints.at(-1)?.x]
			.filter((time) => time !== undefined);
		const lastTime = Math.max(...lastTimes);
		const padding = (lastTime - firstTime) * 0.01;
		return { min: firstTime - padding, max: lastTime + padding };
	}

	function createConfig({ min, max }, isNarrow) {
		const { orange, green, blue } = chartColors.current;
		return {
			type: "line",
			data: {
				labels: contestTimes,
				datasets: [
					{
						label: "Rating",
						data: ratings.map((rating) => rating.newRating),
						tension: 0.25,
						borderColor: orange,
						backgroundColor: orange,
					},
					{
						label: "Performance",
						data: performance.map((p) => p.rating),
						tension: 0.25,
						borderColor: green,
						backgroundColor: green,
					},
					{
						label: "Solved Problems",
						type: "scatter",
						data: solvedPoints,
						borderColor: blue,
						backgroundColor: blue,
						pointRadius: 2.5,
					},
				],
			},
			options: {
				scales: {
					x: {
						type: "time",
						...(isNarrow && { ticks: { maxTicksLimit: 4, maxRotation: 0 } }),
						time: {
							unit: "month",
						},
						min,
						max,
					},
				},
				layout: {
					padding: {
						right: 10,
					},
				},
				animation: {
					duration: ANIM_DURATION,
				},
				maintainAspectRatio: false,
				responsive: true,
			},
			plugins: [rankBarsPlugin],
		};
	}
</script>

<div
	id="rating-history-card"
	class="card depth-2"
	style:grid-area="rating-history"
	{@attach observeAndAnimate}
>
	<header class="analytics-header">
		<h3>Rating History</h3>
		{#if performanceState.loading}
			<div class="performance-loader">
				<p>Calculating performance</p>
				<div>
					<div class="loader-small"></div>
				</div>
			</div>
		{/if}
	</header>
	{#if config || ratingState.loading || solvedStats.loading}
		<div class="analytics-content chart-content">
			{#if config}
				<Chart {config} label="Chart of rating history" />
			{:else}
				<div class="loader"></div>
			{/if}
		</div>
	{:else if failed.length === 0}
		<p class="mobile-chart-empty">No rating history yet.</p>
	{/if}
	{#each failed as { title, state } (title)}
		<Error {title} error={state.error} />
	{/each}
</div>

<style>
	.performance-loader {
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: 10px;
	}

	.performance-loader p {
		margin: 0;
		font-size: 14px;
	}

	.performance-loader div {
		position: relative;
	}
</style>
