<script>
	import Rating from "./Rating.svelte";
	import { STATUS_LABELS } from "../contest-timeline.js";
	import { observeAndAnimate } from "../entrance-anim.js";
	import { formatDate } from "../format-date.js";

	const CONTEST_URL = "https://codeforces.com/contest";

	const { contest, isPicked, showType, fadeIn, onPick } = $props();

	const url = $derived(`${CONTEST_URL}/${contest.contestId}`);
	// Keeps the division on one line.
	const name = $derived(contest.name.replaceAll("Div. ", "Div.\u00a0"));
	const details = $derived.by(() => {
		const date = formatDate(contest.time);
		return contest.rank === undefined ? date : `${date}, rank ${contest.rank}`;
	});

	function reveal(node) {
		if (fadeIn) return observeAndAnimate(node);
		node.style.opacity = "1";
	}
</script>

<!-- Hovering, focusing or tapping a contest highlights it on the chart. -->
<li>
	<a
		class="contest-card card depth-2 depth2-interactive"
		class:picked={isPicked}
		href={url}
		target="_blank"
		rel="noopener noreferrer"
		onmouseenter={onPick}
		onfocusin={onPick}
		onclick={onPick}
		{@attach reveal}
	>
		<span class="name">
			{name}{#if contest.isVirtual && showType}
				<span class="tag">Virtual</span>
			{/if}
		</span>
		<span class="performance">
			<span class="visually-hidden">Performance</span>
			<Rating value={contest.performance} />
		</span>
		<span class="meta">{details}</span>
		<span class="problems">
			{#each contest.problems as { index, status } (index)}
				<span
					class="problem {status}"
					role="img"
					aria-label="{index}: {STATUS_LABELS[status]}"
				>
					{index}
				</span>
			{/each}
		</span>
	</a>
</li>

<style>
	a {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		gap: 0.35rem 1rem;
		padding: 0.8rem 1.25rem;
		min-width: 0;
		color: inherit;
		text-decoration: none;
	}

	a.picked {
		background: var(--bg1);
	}

	a:focus-visible {
		outline: 2px solid var(--blue);
		outline-offset: 2px;
	}

	.name {
		line-height: 1.4;
		overflow-wrap: anywhere;
	}

	.tag {
		margin-left: 0.5em;
		font-size: 0.8rem;
		color: var(--aqua);
	}

	.performance {
		grid-area: 1 / 2;
		font: 1.5rem / 1 "Inconsolata", Courier, monospace;
		text-align: right;
	}

	.meta {
		grid-area: 2 / 1;
		font-size: 0.85rem;
		opacity: 0.65;
	}

	.problems {
		grid-area: 3 / 1 / auto / -1;
		display: inline-flex;
		flex-wrap: wrap;
		gap: 0.25rem;
	}

	.problem {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 1.7em;
		height: 1.7em;
		border: 1px solid var(--bg2);
		border-radius: 0.28em;
		font-size: 0.78rem;
		font-weight: 600;
		background: var(--bg1);
	}

	.problem.solved {
		--color: var(--green);
	}

	.problem.upsolved {
		--color: var(--blue);
	}

	.problem.attempted {
		--color: var(--red);
	}

	.problem:not(.none) {
		color: var(--color);
		border-color: color-mix(in srgb, var(--color) 55%, var(--bg2));
		background: color-mix(in srgb, var(--color) 14%, var(--bg1));
	}

	.problem.none {
		opacity: 0.4;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}

	@container (min-width: 560px) {
		a {
			grid-template-columns: minmax(0, 1fr) 12.5rem 4rem;
		}

		.performance {
			grid-area: 1 / 3 / 3;
		}

		.problems {
			grid-area: 1 / 2 / 3;
		}
	}
</style>
