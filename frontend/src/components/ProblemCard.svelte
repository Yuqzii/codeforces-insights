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

<style>
	a,
	a:visited,
	a:hover,
	a:active {
		text-decoration: none;
		color: inherit;
	}

	a:hover {
		.problem-tag {
			background-color: var(--bg2);
			border-color: var(--fg);
		}

		.problem-rating {
			text-shadow: 0 0 0.5em
				color-mix(in srgb, var(--text-color) 70%, transparent);
		}
	}

	.problem-header {
		display: flex;
		flex-direction: row;
		justify-content: space-between;
	}

	.problem-header h3 {
		font-size: 1.75rem;
	}

	.problem-header h4 {
		margin: 0;
		font-size: 1.25rem;
	}

	.problem-rating {
		--text-color: var(--fg);

		color: var(--text-color);
		font-size: 1.3em;
	}

	.problem-tags-container {
		display: flex;
		flex-direction: row;
		flex-wrap: wrap;
		gap: 0.75rem;
		margin-top: auto;
	}

	.problem-tag {
		background-color: var(--bg1);
		border: 1px solid var(--bg2);
		border-radius: 0.4em;
		padding: 0.4em;
	}
</style>
