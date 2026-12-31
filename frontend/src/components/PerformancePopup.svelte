<script>
	import Rating from "./Rating.svelte";
	import { popupPosition } from "../chart/popup-position.js";

	const { contest, container, getCardBounds } = $props();

	let popup = $state();

	export function place({ scales: { x, y } }) {
		if (contest?.performance === undefined) return;

		const ratingYs = [contest.rating, contest.virtualRating]
			.filter(rating => rating !== undefined)
			.map(rating => y.getPixelForValue(rating));
		const width = popup.offsetWidth;
		const height = popup.offsetHeight;
		const { left, top } = popupPosition({
			marker: {
				x: x.getPixelForValue(contest.time),
				y: y.getPixelForValue(contest.performance),
				chartBottom: y.bottom,
				ratingYs,
			},
			width,
			height,
			chartWidth: container.clientWidth,
			cards: getCardBounds(),
		});
		popup.style.transform = `translate(${Math.round(left)}px, ${Math.round(top)}px)`;
		return { left, top, width, height };
	}
</script>

<div
	class="popup depth-2"
	class:diamond={contest?.isVirtual}
	hidden={contest?.performance === undefined}
	aria-hidden="true"
	bind:this={popup}
>
	<span class="key">Performance</span>
	<Rating value={contest?.performance} />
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
