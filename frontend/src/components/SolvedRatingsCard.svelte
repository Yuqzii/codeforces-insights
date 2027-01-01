<script>
	import { prefersReducedMotion } from "svelte/motion";
	import { MediaQuery } from "svelte/reactivity";
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import SolvedChartHeader from "./SolvedChartHeader.svelte";
	import SolvedProblemsModal from "./SolvedProblemsModal.svelte";
	import { observeAndAnimate } from "../entrance-anim.js";
	import { SOLVED_RANGES, filterSolvedByRange, solvedByRating } from "../solved-problems.js";
	import { ANIM_DURATION, chartColors, solvedStats } from "../state/chart-state.svelte.js";

	const narrowScreen = new MediaQuery("max-width: 600px");

	// The compact version only has a short title and the chart.
	const { compact = false } = $props();

	let show800 = $state(true);
	let range = $state.raw(SOLVED_RANGES[2]);
	let selection = $state.raw(null);

	const skipAnimation = $derived(compact && prefersReducedMotion.current);
	const solved = $derived(filterSolvedByRange(solvedStats.data ?? [], range));
	const data = $derived.by(() => {
		const counts = countByRating(solved);
		if (!show800) delete counts[800];
		return counts;
	});
	const hasRatings = $derived(Object.values(data).some((count) => count > 0));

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
			...(!compact && { onClick: openRating, onHover: hoverRating }),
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

	function openRating(_event, [bar]) {
		if (!bar) return;
		const rating = Number(Object.keys(data)[bar.index]);
		if (data[rating]) selection = { rating, solved };
	}

	function hoverRating(_event, [bar], chart) {
		const rating = bar && Object.keys(data)[bar.index];
		chart.canvas.style.cursor = data[rating] ? "pointer" : "";
	}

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
	class="card depth-2"
	style:grid-area={compact ? undefined : "solved-ratings"}
	{@attach observeAndAnimate}
>
	{#if solvedStats.error}
		<Error error={solvedStats.error} />
	{:else}
		{#if compact}
			<header class="analytics-header"><h3>By rating</h3></header>
		{:else}
			<SolvedChartHeader
				title="Rating distribution of solved problems"
				{range}
				onRange={(option) => (range = option)}
			>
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
			</SolvedChartHeader>
		{/if}
		{#if compact || solvedStats.loading || hasRatings}
			<div
				class="analytics-content chart-content"
				class:empty-chart={compact && !solvedStats.data?.length && !solvedStats.loading}
			>
				{#if compact ? solvedStats.data : hasRatings && !solvedStats.loading}
					<Chart {config} label="Chart of solved problem ratings" />
				{/if}
				{#if solvedStats.loading}<div class="loader"></div>{/if}
			</div>
		{:else if solvedStats.data}
			<p class="empty-message">No solved problems to show with these filters.</p>
		{/if}
		{#if compact && solvedStats.data?.length === 0}
			<p class="mobile-chart-empty">No solved problems yet.</p>
		{/if}
		{#if !compact && !solvedStats.loading && selection?.solved === solved}
			<SolvedProblemsModal
				title="{selection.rating}-rated solved problems"
				{range}
				problems={solvedByRating(solved, selection.rating)}
				onClose={() => (selection = null)}
			/>
		{/if}
	{/if}
</div>

<style>
	.empty-message {
		margin: 0;
	}
</style>
