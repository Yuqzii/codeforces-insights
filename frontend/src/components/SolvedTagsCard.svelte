<script>
	import { prefersReducedMotion } from "svelte/motion";
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import { observeAndAnimate } from "../entrance-anim.js";
	import { ANIM_DURATION, chartColors, solvedStats } from "../state/chart-state.svelte.js";

	const TOP_COUNT = 10;

	// The compact version only has a short title and the chart.
	const { compact = false } = $props();

	let showAll = $state(false);

	const skipAnimation = $derived(compact && prefersReducedMotion.current);
	const tagCounts = $derived.by(() => {
		const sorted = countTags(solvedStats.data).sort((a, b) => b.count - a.count);
		if (showAll) return sorted;

		let otherCount = 0;
		sorted.slice(TOP_COUNT).forEach(({ count }) => (otherCount += count));
		return [...sorted.slice(0, TOP_COUNT), { tag: "other", count: otherCount }];
	});

	const config = $derived({
		type: "pie",
		data: {
			datasets: [
				{
					data: tagCounts.map(({ count }) => count),
					backgroundColor: [
						chartColors.current.red,
						chartColors.current.green,
						chartColors.current.yellow,
						chartColors.current.blue,
						chartColors.current.purple,
						chartColors.current.orange,
						chartColors.current.aqua,
					],
				},
			],
			labels: tagCounts.map(({ tag }) => tag),
		},
		options: {
			animation: {
				duration: skipAnimation ? 0 : ANIM_DURATION,
			},
			plugins: {
				legend: {
					display: false,
				},
			},
			borderWidth: 0.5,
			responsive: true,
			maintainAspectRatio: true,
		},
	});

	function countTags(solved) {
		const counts = {};
		solved.flatMap((sub) => sub.problem.tags).forEach((tag) => {
			counts[tag] = (counts[tag] ?? 0) + 1;
		});
		return Object.entries(counts).map(([tag, count]) => ({ tag, count }));
	}
</script>

<div
	id={compact ? undefined : "solved-tags-card"}
	class="card depth-2"
	style:grid-area={compact ? undefined : "solved-tags"}
	{@attach observeAndAnimate}
>
	{#if solvedStats.error}
		<Error error={solvedStats.error} />
	{:else}
		<header class="analytics-header">
			<h3>{compact ? "By tag" : "Solved Tags"}</h3>
			{#if !compact}
				<button
					class="depth-1 depth1-interactive"
					type="button"
					onclick={() => (showAll = !showAll)}
				>
					{#if showAll}
						Show Top {TOP_COUNT}
					{:else}
						Show All
					{/if}
				</button>
			{/if}
		</header>
		<div
			class="analytics-content chart-content"
			class:empty-chart={!solvedStats.data?.length && !solvedStats.loading}
		>
			{#if solvedStats.data}
				<Chart {config} label="Chart of solved tags" square />
			{/if}
			{#if solvedStats.loading}<div class="loader"></div>{/if}
		</div>
		{#if solvedStats.data?.length === 0}
			<p class="mobile-chart-empty">No solved problems yet.</p>
		{/if}
	{/if}
</div>
