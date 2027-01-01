<script>
	import { MediaQuery } from "svelte/reactivity";
	import ContestPopup from "./ContestPopup.svelte";
	import Error from "./Error.svelte";
	import { loadChart } from "../chart/load-chart.js";
	import { drawPickedContest } from "../chart/rating-chart-marks.js";
	import { observeAndAnimate } from "../entrance-anim.js";
	import { formatDate } from "../format-date.js";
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

	let chart = $state.raw();
	let container = $state();
	let contestPopup = $state.raw();
	let picked = $state.raw();

	const failed = $derived(DATA_SOURCES.filter(({ state }) => state.error));
	const contests = $derived.by(() => {
		const performance = loadedData(performanceState);
		const performanceByTime = new Map(performance.map(p => [p.timestamp, p.rating]));
		return loadedData(ratingState).map(rating => ({
			contestId: rating.contestId,
			time: rating.ratingUpdateTimeSeconds * 1000,
			name: rating.contestName,
			rank: rating.rank,
			rating: rating.newRating,
			performance: performanceByTime.get(rating.ratingUpdateTimeSeconds),
		}));
	});
	const solvedPoints = $derived(
		loadedData(solvedStats)
			.filter((sub) => sub.problem.rating !== undefined)
			.map((sub) => ({
				x: sub.creationTimeSeconds * 1000,
				y: sub.problem.rating,
			})),
	);
	const timeRange = $derived(getTimeRange(contests, solvedPoints));
	const selected = $derived(picked && contests.includes(picked) ? picked : undefined);
	const ariaContest = $derived(selected ?? contests.at(-1));
	const activeIndex = $derived(contests.indexOf(ariaContest));
	const ariaText = $derived(ariaContest && describe(ariaContest));

	function mountChart(canvas) {
		const colors = chartColors.current;
		const config = createConfig(timeRange, narrowScreen.current, colors);
		let cancelled = false;

		loadChart(colors).then((Chart) => {
			if (!cancelled) chart = new Chart(canvas, config);
		});

		return () => {
			cancelled = true;
			chart?.destroy();
			chart = undefined;
		};
	}

	function pickNearest(e) {
		if (!chart || contests.length === 0) return;

		const time = chart.scales.x.getValueForPixel(e.offsetX);
		let nearest = contests[0];
		for (const contest of contests) {
			if (Math.abs(contest.time - time) < Math.abs(nearest.time - time)) nearest = contest;
		}
		picked = nearest;
	}

	function handleKey(e) {
		if (contests.length === 0) return;
		if (e.key === "Escape") picked = undefined;

		const last = contests.length - 1;
		const next = {
			ArrowLeft: activeIndex - 1,
			ArrowDown: activeIndex - 1,
			ArrowRight: activeIndex + 1,
			ArrowUp: activeIndex + 1,
			Home: 0,
			End: last,
		}[e.key];
		if (next === undefined) return;

		e.preventDefault();
		picked = contests[Math.max(0, Math.min(last, next))];
	}

	function handleLeave(e) {
		if (e.pointerType === "mouse") picked = undefined;
	}

	function handleFocus(e) {
		if (e.target.matches(":focus-visible")) picked = contests.at(-1);
	}

	function handleFocusOut(e) {
		if (!container.contains(e.relatedTarget)) picked = undefined;
	}

	function describe(contest) {
		return [
			contest.name,
			formatDate(contest.time),
			`rank ${contest.rank}`,
			`rating ${contest.rating}`,
			`performance ${contest.performance ?? "unknown"}`,
		].join(", ");
	}

	function loadedData(state) {
		if (state.loading || state.error) return [];
		return state.data ?? [];
	}

	// Returns undefined if there is nothing to show.
	function getTimeRange(contests, solvedPoints) {
		const firstTime = contests[0]?.time ?? solvedPoints[0]?.x;
		if (firstTime === undefined) return undefined;

		const lastTimes = [contests.at(-1)?.time, solvedPoints.at(-1)?.x]
			.filter((time) => time !== undefined);
		const lastTime = Math.max(...lastTimes);
		const padding = (lastTime - firstTime) * 0.01;
		return { min: firstTime - padding, max: lastTime + padding };
	}

	function createConfig({ min, max }, isNarrow, colors) {
		const { orange, green, blue } = colors;
		return {
			type: "line",
			data: {
				datasets: [
					{
						label: "Rating",
						data: contests.map(c => ({ x: c.time, y: c.rating })),
						tension: 0.25,
						borderColor: orange,
						backgroundColor: orange,
					},
					{
						label: "Performance",
						data: contests
							.filter(c => c.performance !== undefined)
							.map(c => ({ x: c.time, y: c.performance })),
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
				plugins: {
					tooltip: { enabled: false },
				},
				animation: {
					duration: ANIM_DURATION,
				},
				maintainAspectRatio: false,
				responsive: true,
			},
			plugins: [
				rankBarsPlugin,
				{
					id: "pickedContest",
					afterDatasetsDraw(chart) {
						if (selected) drawPickedContest(chart, selected, colors);
					},
				},
				{
					id: "contestPopup",
					afterDatasetsDraw(chart) {
						contestPopup?.place(chart);
					},
				},
			],
		};
	}

	$effect(() => {
		void selected;
		chart?.draw();
	});
</script>

<div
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
	{#if timeRange || ratingState.loading || solvedStats.loading}
		<div class="analytics-content chart-content">
			{#if timeRange}
				<div
					class="chart"
					role="group"
					bind:this={container}
					onpointerleave={handleLeave}
					onfocusout={handleFocusOut}
				>
					<canvas
						class:selectable={contests.length > 0}
						tabindex={contests.length > 0 ? 0 : undefined}
						role={contests.length > 0 ? "slider" : "img"}
						aria-label="Rating history"
						aria-valuemin={ariaContest ? 1 : undefined}
						aria-valuemax={ariaContest ? contests.length : undefined}
						aria-valuenow={ariaContest ? activeIndex + 1 : undefined}
						aria-valuetext={ariaText}
						onpointermove={pickNearest}
						onpointerdown={pickNearest}
						onfocus={handleFocus}
						onkeydown={handleKey}
						{@attach mountChart}
					></canvas>
					<ContestPopup contest={selected} {container} showRating link bind:this={contestPopup} />
				</div>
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
	.chart {
		position: relative;
		flex: 1;
		min-height: 0;
		max-width: 100%;
		max-height: 100%;
	}

	canvas {
		display: block;
		max-width: 100%;
		max-height: 100%;
	}

	canvas.selectable {
		touch-action: pan-y;
		cursor: crosshair;
	}

	canvas:focus-visible {
		outline: 2px solid var(--blue);
		outline-offset: -2px;
	}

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
