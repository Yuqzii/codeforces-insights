<script>
	import Rating from "./Rating.svelte";
	import { popupPosition } from "../chart/popup-position.js";
	import { formatDate } from "../format-date.js";

	const { contest, container, getCardBounds, showRating = false, link = false } = $props();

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
			cards: getCardBounds?.(),
		});
		popup.style.transform = `translate(${Math.round(left)}px, ${Math.round(top)}px)`;
	}
</script>

<div
	class="popup depth-2"
	class:interactive={link}
	hidden={contest === undefined}
	bind:this={popup}
>
	<b>
		{#if link && contest}
			<a
				href="https://codeforces.com/contest/{contest.contestId}"
				target="_blank"
				rel="noopener noreferrer"
			>{contest.name}</a>
		{:else}
			{contest?.name}
		{/if}
	</b>
	<span class="meta">{details}</span>
	{#if showRating && contest}
		<div>
			<span class="key rating">Rating</span>
			<Rating value={contest.rating} />
		</div>
	{/if}
	{#if contest?.performance !== undefined}
		<div>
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

	.popup.interactive {
		pointer-events: auto;
	}

	a {
		color: inherit;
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

	.key.rating {
		color: var(--orange);
	}

	@media (max-width: 699px) {
		b {
			overflow-wrap: anywhere;
			white-space: normal;
		}
	}
</style>
