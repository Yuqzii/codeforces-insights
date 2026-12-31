<script>
	import { getRatingColor } from "../state/chart-state.svelte.js";
	import {
		MIN_RATING,
		MAX_RATING,
		ratingRange,
		setMinRating,
		setMaxRating,
	} from "../state/recommendation.svelte.js";

	const INPUT_WAIT = 300; // Time in ms.
	const INTERVAL_SIZE = MAX_RATING - MIN_RATING;

	const { onChange } = $props();

	let timer;

	// The parts of the slider outside the selected range, in percent.
	const leftSpace = $derived(((ratingRange.min - MIN_RATING) / INTERVAL_SIZE) * 100);
	const rightSpace = $derived(((MAX_RATING - ratingRange.max) / INTERVAL_SIZE) * 100);

	function slide(value, update) {
		update(value);
		clearTimeout(timer);
		timer = setTimeout(onChange, INPUT_WAIT);
	}

	function commit(input, key, update) {
		update(Math.round(Number(input.value)));
		input.value = ratingRange[key]; // Show clamped value.
		clearTimeout(timer);
		onChange();
	}
</script>

<div class="rating-range">
	<label for="min-rating">Min</label>
	<input
		type="number"
		id="min-rating"
		name="min-rating"
		value={ratingRange.min}
		class="depth-1 depth1-interactive glow-text"
		style:color={getRatingColor(ratingRange.min)}
		onchange={(e) => commit(e.target, "min", setMinRating)}
	/>
	<div class="range-slider-container">
		<span
			style:--left-pos="{leftSpace}%"
			style:--right-pos="{rightSpace}%"
		></span>
		<div class="range-input">
			<input
				type="range"
				aria-label="Minimum rating"
				min={MIN_RATING}
				max={MAX_RATING}
				bind:value={
					() => ratingRange.min, (value) => slide(value, setMinRating)
				}
			/>
			<input
				type="range"
				aria-label="Maximum rating"
				min={MIN_RATING}
				max={MAX_RATING}
				bind:value={
					() => ratingRange.max, (value) => slide(value, setMaxRating)
				}
			/>
		</div>
	</div>
	<input
		type="number"
		id="max-rating"
		name="max-rating"
		value={ratingRange.max}
		class="depth-1 depth1-interactive"
		style:color={getRatingColor(ratingRange.max)}
		onchange={(e) => commit(e.target, "max", setMaxRating)}
	/>
	<label for="max-rating">Max</label>
</div>

<style>
	span {
		height: 100%;
		left: var(--left-pos);
		right: var(--right-pos);
		position: absolute;
		background-color: var(--fg);

		/* Avoid bar lagging behind sliders. */
		transition-duration: 0s;
	}

	.rating-range {
		display: flex;
		margin: 2em 0;
		align-items: center;
		justify-content: center;
		gap: 1rem;
	}

	.rating-range > input {
		font-size: 1.2rem;
		width: 3em;
	}

	.rating-range > label {
		font-size: 1.2rem;
	}

	.range-slider-container {
		height: 10px;
		width: 100%;
		position: relative;
		background-color: var(--bg1);
		border-radius: 2px;
	}

	.range-input {
		position: absolute;
		width: 102%;
		left: -1%;
		height: 100%;
	}

	.range-input input {
		position: absolute;
		width: 100%;
		height: 100%;
		background: none;
		pointer-events: none;
		appearance: none;
		margin: 0;
		padding: 0;
	}

	.range-input input::-moz-range-thumb {
		height: 20px;
		width: 20px;
		border-radius: 50%;
		border: 2.5px solid var(--fg);
		background-color: var(--bg2);
		pointer-events: auto;
	}

	/* Needs separate rule for webkit */
	.range-input input::-webkit-slider-thumb {
		-webkit-appearance: none;
		height: 20px;
		width: 20px;
		border-radius: 50%;
		border: 2.5px solid var(--fg);
		background-color: var(--bg2);
		pointer-events: auto;
	}

	@media (max-width: 600px) {
		.rating-range > input {
			box-sizing: border-box;
			min-height: 44px;
			width: 6em;
		}

		.range-slider-container {
			display: none;
		}
	}
</style>
