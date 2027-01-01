<script>
	import { SOLVED_RANGES } from "../solved-problems.js";

	const { title, range, onRange, children } = $props();
</script>

<header class="analytics-header">
	<h3>{title}</h3>
	<div class="controls">
		<div class="range depth-1" role="group" aria-label="Solved problems time range">
			{#each SOLVED_RANGES as option (option.value)}
				<button
					type="button"
					title={option.description}
					aria-label={option.description}
					aria-pressed={range === option}
					onclick={() => onRange(option)}
				>
					{option.label}
				</button>
			{/each}
		</div>
		{@render children()}
	</div>
</header>

<style>
	header,
	.controls {
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}

	.controls {
		display: flex;
	}

	.range {
		display: flex;
		padding: 0.25rem;
		border-radius: 0.65rem;
	}

	button {
		padding: 0.5em 0.75em;
		background: transparent;
	}

	button:hover,
	button[aria-pressed="true"] {
		background: var(--bg2);
	}

	button[aria-pressed="true"] {
		color: var(--blue);
	}
</style>
