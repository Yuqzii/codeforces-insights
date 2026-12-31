<script>
	import Rating from "./Rating.svelte";
	import { popupPosition } from "../chart/popup-position.js";
	import { formatDate } from "../format-date.js";

	const { contest, container, getCardBounds } = $props();

	let popup = $state();

	const details = $derived.by(() => {
		if (!contest) return;

		const date = formatDate(contest.time);
		return contest.rank === undefined ? date : `${date}, rank ${contest.rank}`;
	});

	export function place({ scales: { x, y } }) {
		if (!contest) return;

		const ratingYs = [contest.rating, contest.virtualRating, contest.performance]
			.filter(rating => rating !== undefined)
			.map(rating => y.getPixelForValue(rating));
		const { left, top } = popupPosition({
			marker: {
				x: x.getPixelForValue(contest.time),
				y: ratingYs.length ? Math.min(...ratingYs) : y.bottom,
				chartBottom: y.bottom,
				ratingYs,
			},
			width: popup.offsetWidth,
			height: popup.offsetHeight,
			chartWidth: container.clientWidth,
			cards: getCardBounds(),
		});
		popup.style.transform = `translate(${Math.round(left)}px, ${Math.round(top)}px)`;
	}
</script>

<div
	class="popup depth-2"
	hidden={contest === undefined}
	bind:this={popup}
>
	<b>{contest?.name}</b>
	<span class="meta">{details}</span>
	{#if contest?.performance !== undefined}
		<div class:diamond={contest.isVirtual}>
			<span class="key">Performance</span>
			<Rating value={contest.performance} />
		</div>
	{/if}
</div>

<style>
	.popup {
		position: absolute;
		z-index: 2;
		top: 0;
		left: 0;
		width: max-content;
		max-width: calc(100% - 16px);
		padding: 0.5rem 0.8rem;
		box-sizing: border-box;
		border-radius: 0.5rem;
		line-height: 1.4;
		pointer-events: none;
		transition-property: background-color, box-shadow;
	}

	b {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.meta {
		font-size: 0.85rem;
		opacity: 0.65;
	}

	.key {
		margin-right: 0.4em;
		color: var(--green);
	}

	.key::before {
		content: "";
		display: inline-block;
		width: 0.55em;
		height: 0.55em;
		margin-right: 0.5em;
		border-radius: 50%;
		background: var(--green);
	}

	.diamond .key::before {
		border-radius: 0;
		transform: rotate(45deg) scale(0.9);
	}
</style>
