<script>
	import { prefersReducedMotion } from "svelte/motion";
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import SolvedChartHeader from "./SolvedChartHeader.svelte";
	import SolvedProblemsModal from "./SolvedProblemsModal.svelte";
	import { observeAndAnimate } from "../entrance-anim.js";
	import { SOLVED_RANGES, filterSolvedByRange, solvedByTag } from "../solved-problems.js";
	import { ANIM_DURATION, chartColors, solvedStats } from "../state/chart-state.svelte.js";

	const TOP_COUNT = 10;

	// The compact version only has a short title and the chart.
	const { compact = false } = $props();

	let showAll = $state(false);
	let range = $state.raw(SOLVED_RANGES[2]);
	let selection = $state.raw(null);

	const skipAnimation = $derived(compact && prefersReducedMotion.current);
	const solved = $derived(filterSolvedByRange(solvedStats.data ?? [], range));
	const tagCounts = $derived.by(() => {
		const sorted = countTags(solved).sort((a, b) => b.count - a.count);
		if (showAll || (!compact && sorted.length <= TOP_COUNT)) return sorted;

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
			...(!compact && { onClick: openTag, onHover: hoverTag }),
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

	function openTag(_event, [slice]) {
		if (!slice) return;
		const { tag } = tagCounts[slice.index];
		const topTags = !showAll && slice.index === TOP_COUNT
			? tagCounts.slice(0, TOP_COUNT).map(({ tag }) => tag)
			: undefined;
		selection = { tag, topTags, solved };
	}

	function hoverTag(_event, slices, chart) {
		chart.canvas.style.cursor = slices.length ? "pointer" : "";
	}

	function countTags(solved) {
		const counts = {};
		solved.flatMap((sub) => sub.problem.tags).forEach((tag) => {
			counts[tag] = (counts[tag] ?? 0) + 1;
		});
		return Object.entries(counts).map(([tag, count]) => ({ tag, count }));
	}
</script>

<div
	class="card depth-2"
	style:grid-area={compact ? undefined : "solved-tags"}
	{@attach observeAndAnimate}
>
	{#if solvedStats.error}
		<Error error={solvedStats.error} />
	{:else}
		{#if compact}
			<header class="analytics-header"><h3>By tag</h3></header>
		{:else}
			<SolvedChartHeader title="Solved Tags" {range} onRange={(option) => (range = option)}>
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
			</SolvedChartHeader>
		{/if}
		{#if compact || solvedStats.loading || tagCounts.length}
			<div
				class="analytics-content chart-content"
				class:empty-chart={compact && !solvedStats.data?.length && !solvedStats.loading}
			>
				{#if compact ? solvedStats.data : tagCounts.length && !solvedStats.loading}
					<Chart {config} label="Chart of solved tags" square />
				{/if}
				{#if solvedStats.loading}<div class="loader"></div>{/if}
			</div>
		{:else if solvedStats.data}
			<p class="empty-message">No tagged solved problems in this range.</p>
		{/if}
		{#if compact && solvedStats.data?.length === 0}
			<p class="mobile-chart-empty">No solved problems yet.</p>
		{/if}
		{#if !compact && !solvedStats.loading && selection?.solved === solved}
			<SolvedProblemsModal
				title="{selection.tag} solved problems"
				{range}
				problems={solvedByTag(solved, selection.tag, selection.topTags)}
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
