<script>
	import { prefersReducedMotion } from "svelte/motion";
	import { MediaQuery } from "svelte/reactivity";
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import { observeAndAnimate } from "../entrance-anim.js";
	import { ANIM_DURATION, chartColors, solvedStats } from "../state/chart-state.svelte.js";

	const narrowScreen = new MediaQuery("max-width: 600px");

	// The compact version only has a short title and the chart.
	const { compact = false } = $props();

	let show800 = $state(true);

	const skipAnimation = $derived(compact && prefersReducedMotion.current);
	const data = $derived.by(() => {
		const counts = countByRating(solvedStats.data);
		if (!show800) delete counts[800];
		return counts;
	});

	const config = $derived({
		type: "bar",
		data: {
			datasets: [
				{
					label: "# of Solved Problems",
					data,
					backgroundColor: chartColors.current.blue,
				},
			],
		},
		options: {
			scales: {
				...(narrowScreen.current && {
					x: { ticks: { maxTicksLimit: 6, maxRotation: 0 } },
				}),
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

	// Counts the solved problems of every rating up to the hardest, including those without any.
	function countByRating(solved) {
		const ratings = solved
			.map((sub) => sub.problem.rating)
			.filter((rating) => rating !== undefined);

		const counts = {};
		const hardest = Math.max(...ratings);
		for (let rating = 800; rating <= hardest; rating += 100) counts[rating] = 0;
		ratings.forEach((rating) => counts[rating]++);
		return counts;
	}
</script>

<div
	id={compact ? undefined : "solved-ratings-card"}
	class="card depth-2"
	style:grid-area={compact ? undefined : "solved-ratings"}
	{@attach observeAndAnimate}
>
	{#if solvedStats.error}
		<Error error={solvedStats.error} />
	{:else}
		<header class="analytics-header">
			<h3>{compact ? "By rating" : "Rating distribution of solved problems"}</h3>
			{#if !compact}
				<button
					class="depth-1 depth1-interactive"
					type="button"
					onclick={() => (show800 = !show800)}
				>
					{#if show800}
						Hide 800 Rating
					{:else}
						Show 800 Rating
					{/if}
				</button>
			{/if}
		</header>
		<div
			class="analytics-content chart-content"
			class:empty-chart={!solvedStats.data?.length && !solvedStats.loading}
		>
			{#if solvedStats.data}
				<Chart {config} label="Chart of solved problem ratings" />
			{/if}
			{#if solvedStats.loading}<div class="loader"></div>{/if}
		</div>
		{#if solvedStats.data?.length === 0}
			<p class="mobile-chart-empty">No solved problems yet.</p>
		{/if}
	{/if}
</div>
