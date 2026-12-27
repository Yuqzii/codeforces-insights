<script>
	import { prefersReducedMotion } from "svelte/motion";
	import Chart from "./Chart.svelte";
	import Error from "./Error.svelte";
	import { observeAndAnimate } from "../entrance-anim";
	import {
		solvedStats,
		chartColors,
		ANIM_DURATION,
	} from "../chart-state.svelte";

	const TOP_COUNT = 10;

	// The compact version only has the chart.
	const { compact = false } = $props();

	let showAll = $state(false);

	const skipAnimation = $derived(compact && prefersReducedMotion.current);
	const data = $derived.by(() => {
		let tagCnt = {};
		solvedStats.data.forEach((sub) => {
			sub.problem.tags.forEach((tag) => {
				tagCnt[tag] = (tagCnt[tag] || 0) + 1;
			});
		});

		tagCnt = Object.entries(tagCnt).sort((a, b) => b[1] - a[1]);

		if (!showAll) {
			const removed = tagCnt.splice(TOP_COUNT);
			let sum = 0;
			removed.forEach(([, cnt]) => {
				sum += cnt;
			});
			tagCnt.push(["other", sum]);
		}

		const tags = [];
		const counts = [];
		tagCnt.forEach(([tag, cnt]) => {
			tags.push(tag);
			counts.push(cnt);
		});

		return { tags, counts };
	});

	const config = $derived({
		type: "pie",
		data: {
			datasets: [
				{
					data: data.counts,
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
			labels: data.tags,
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
</script>

<div
	class="card depth-2"
	style:grid-area={compact ? undefined : "solved-tags"}
	{@attach observeAndAnimate}
>
	{#if solvedStats.error}
		<Error error={solvedStats.error} />
	{:else}
		<header class="analytics-header">
			<h3>Solved Tags</h3>
			{#if !compact}
				<button
					class="depth-1 depth1-interactive"
					type="button"
					onclick={() => {
						showAll = !showAll;
					}}
				>
					{#if showAll}
						Show Top {TOP_COUNT}
					{:else}
						Show All
					{/if}
				</button>
			{/if}
		</header>
		<div class="analytics-content">
			{#if solvedStats.data}
				<Chart {config} label="Chart of solved tags" square />
			{/if}
			{#if solvedStats.loading}<div class="loader"></div>{/if}
		</div>
	{/if}
</div>
