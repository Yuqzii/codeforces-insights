<script>
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import { observeAndAnimate } from "../entrance-anim";
	import {
		solvedStats,
		chartColors,
		ratingRanges,
		ANIM_DURATION,
		ratingState,
		performanceState,
	} from "../chart-state.svelte";

	const states = [
		{ title: "Couldn't load ratings", state: ratingState },
		{ title: "Couldn't load performance", state: performanceState },
		{ title: "Couldn't load solved problems", state: solvedStats },
	];
	const failed = $derived(states.filter(({ state }) => state.error));

	function ready(state) {
		if (state.loading || state.error) return [];
		return state.data ?? [];
	}

	const ratingData = $derived({
		ratings: ready(ratingState).map((r) => r.newRating),
		labels: ready(ratingState).map((r) => r.ratingUpdateTimeSeconds * 1000),
	});
	const performanceData = $derived({
		performance: ready(performanceState).map((p) => p.rating),
	});
	const solvedData = $derived(
		ready(solvedStats)
			.filter((sub) => sub.problem.rating !== undefined)
			.map((sub) => ({
				x: sub.creationTimeSeconds * 1000,
				y: sub.problem.rating,
			})),
	);

	const config = $derived.by(() => {
		let xAxisMin, xAxisMax;
		if (ratingData.labels.length == 0) {
			if (solvedData.length == 0) return;
			xAxisMin = solvedData[0].x;
			xAxisMax = solvedData[solvedData.length - 1].x;
		} else {
			xAxisMin = ratingData.labels[0];
			xAxisMax = ratingData.labels[ratingData.labels.length - 1];
			if (solvedData.length > 0)
				xAxisMax = Math.max(
					xAxisMax,
					solvedData[solvedData.length - 1].x,
				);
		}

		const xAxisPad = (xAxisMax - xAxisMin) * 0.01;
		return {
			type: "line",
			data: {
				labels: ratingData.labels,
				datasets: [
					{
						label: "Rating",
						data: ratingData.ratings,
						tension: 0.25,
						borderColor: chartColors.current.orange,
						backgroundColor: chartColors.current.orange,
					},
					{
						label: "Performance",
						data: performanceData.performance,
						tension: 0.25,
						borderColor: chartColors.current.green,
						backgroundColor: chartColors.current.green,
					},
					{
						label: "Solved Problems",
						type: "scatter",
						data: solvedData,
						borderColor: chartColors.current.blue,
						backgroundColor: chartColors.current.blue,
						pointRadius: 2.5,
					},
				],
			},
			options: {
				scales: {
					x: {
						type: "time",
						time: {
							unit: "month",
						},
						min: xAxisMin - xAxisPad,
						max: xAxisMax + xAxisPad,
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
			plugins: [
				{
					id: "rankVisualPlugin",
					afterDraw: (chart) => {
						const {
							ctx,
							chartArea: { top, bottom, left, right },
							scales: { y },
						} = chart;
						const lineWidth = 5;

						ctx.save();
						ctx.beginPath();
						ctx.rect(
							left - lineWidth,
							top,
							right - left + 2 * lineWidth,
							bottom - top,
						);
						ctx.clip();

						ratingRanges.forEach((range) => {
							const yMin = y.getPixelForValue(range.min);
							const yMax = y.getPixelForValue(range.max);

							ctx.save();
							ctx.beginPath();
							ctx.strokeStyle = range.color;
							ctx.lineWidth = lineWidth;
							ctx.moveTo(left - lineWidth / 2, yMin);
							ctx.lineTo(left - lineWidth / 2, yMax);
							ctx.moveTo(right + lineWidth / 2, yMin);
							ctx.lineTo(right + lineWidth / 2, yMax);
							ctx.stroke();

							ctx.restore();
						});

						ctx.restore();
					},
				},
			],
		};
	});
</script>

<div
	class="card depth-2"
	style="grid-area: rating-history"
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
		<div class="analytics-content">
			{#if config}
				<Chart {config} label="Chart of rating history" />
			{:else}
				<div class="loader"></div>
			{/if}
		</div>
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
