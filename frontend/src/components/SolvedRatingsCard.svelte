<script>
	import Chart from "./Chart.svelte";
	import {
		solvedStats,
		chartColors,
		ANIM_DURATION,
	} from "../chart-state.svelte.js";

	let show800 = $state(true);

	const data = $derived.by(() => {
		const counts = {};

		let prev = 700;
		Object.entries(solvedStats.ratings).forEach(([ratingStr, cnt]) => {
			const rating = Number(ratingStr);

			for (let i = prev + 100; i < rating; i += 100) counts[i] = 0;
			counts[rating] = cnt;
			prev = rating;
		});

		if (!show800) delete counts[800];

		return counts;
	});

	const config = $derived({
		type: "bar",
		data: {
			datasets: [
				{
					label: "# of Solved Problems",
					data: data,
					backgroundColor: chartColors.current.blue,
				},
			],
		},
		options: {
			scales: {
				y: {
					beginAtZero: true,
				},
			},
			elements: {
				bar: {
					borderRadius: 8,
				},
			},
			animation: {
				duration: ANIM_DURATION,
			},
			maintainAspectRatio: false,
			responsive: true,
		},
	});
</script>

<div class="card depth-2" style="grid-area: solved-ratings">
	{#if solvedStats.error}
		<div class="error-container">
			<h4>Error</h4>
			<p>{solvedStats.error}</p>
		</div>
	{:else}
		<header class="analytics-header">
			<h3>Rating distribution of solved problems</h3>
			<button
				class="depth-1 depth1-interactive"
				type="button"
				onclick={(show800 = !show800)}
			>
				{#if show800}
					Hide 800 Rating
				{:else}
					Show 800 Rating
				{/if}
			</button>
		</header>
		<div class="analytics-content">
			{#if solvedStats.ratings}
				<Chart {config} label="Chart of solved problem ratings" />
			{/if}
			{#if solvedStats.loading}<div class="loader"></div>{/if}
		</div>
	{/if}
</div>
