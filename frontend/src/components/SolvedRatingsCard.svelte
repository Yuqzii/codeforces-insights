<script>
	import { prefersReducedMotion } from "svelte/motion";
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import { observeAndAnimate } from "../entrance-anim";
	import {
		solvedStats,
		chartColors,
		ANIM_DURATION,
	} from "../chart-state.svelte.js";

	// The compact version only has the chart.
	const { compact = false } = $props();

	let show800 = $state(true);

	const skipAnimation = $derived(compact && prefersReducedMotion.current);
	const data = $derived.by(() => {
		const counts = {};
		solvedStats.data.forEach((sub) => {
			if (sub.problem.rating !== undefined) {
				counts[sub.problem.rating] =
					(counts[sub.problem.rating] || 0) + 1;
			}
		});

		let prev = 700;
		Object.entries(counts).forEach(([ratingStr]) => {
			const rating = Number(ratingStr);

			for (let i = prev + 100; i < rating; i += 100) counts[i] = 0;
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
				duration: skipAnimation ? 0 : ANIM_DURATION,
			},
			plugins: {
				legend: {
					display: !compact,
				},
			},
			maintainAspectRatio: false,
			responsive: true,
		},
	});
</script>

<div
	class="card depth-2"
	style:grid-area={compact ? undefined : "solved-ratings"}
	{@attach observeAndAnimate}
>
	{#if solvedStats.error}
		<Error error={solvedStats.error} />
	{:else}
		<header class="analytics-header">
			<h3>Rating distribution of solved problems</h3>
			{#if !compact}
				<button
					class="depth-1 depth1-interactive"
					type="button"
					onclick={() => {
						show800 = !show800;
					}}
				>
					{#if show800}
						Hide 800 Rating
					{:else}
						Show 800 Rating
					{/if}
				</button>
			{/if}
		</header>
		<div class="analytics-content">
			{#if solvedStats.data}
				<Chart {config} label="Chart of solved problem ratings" />
			{/if}
			{#if solvedStats.loading}<div class="loader"></div>{/if}
		</div>
	{/if}
</div>
