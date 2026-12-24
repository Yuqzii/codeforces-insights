<script>
	import { getRatingColor } from "../chart-state.svelte.js";
	import { observeAndAnimate } from "../entrance-anim.js";

	const { problem } = $props();

	const cfProblemsetURL = "https://codeforces.com/problemset/problem/";
	const path = $derived(
		`${cfProblemsetURL}${problem.contestId}/${problem.index}`,
	);
</script>

<a
	target="_blank"
	class="depth2-interactive depth-2 card"
	href={path}
	{@attach (node) => observeAndAnimate([node])}
>
	<header class="problem-header">
		<div>
			<h4>{problem.contestId}{problem.index}</h4>
			<h3 class="glow-text">{problem.name}</h3>
		</div>
		<span
			class="problem-rating glow-text"
			style:--text-color={getRatingColor(problem.rating)}
		>
			{problem.rating}
		</span>
	</header>
	<div data-container="tags" class="problem-tags-container">
		{#each problem.tags as tag (tag)}
			<span class="problem-tag">{tag}</span>
		{/each}
	</div>
</a>
