<script>
	// The change from the contest is left out if delta is undefined.
	const {
		label,
		value,
		delta,
		color,
		pressed,
		dimmed,
		loading = false,
		failed = false,
		onclick,
	} = $props();

	const deltaText = $derived.by(() => {
		if (delta > 0) return `+${delta}`;
		if (delta < 0) return `−${-delta}`;
		return "±0";
	});
</script>

<button
	type="button"
	class="depth-2 depth2-interactive"
	class:dimmed
	style:--color={color}
	aria-pressed={pressed}
	{onclick}
>
	<span>{label}</span>
	<b>{value ?? "–"}</b>
	{#if loading}
		<i class="loading" role="status" aria-label="Loading">
			<span class="loader-small"></span>
		</i>
	{:else if failed}
		<i class="failed">Couldn't load</i>
	{:else if delta !== undefined}
		<i
			class:down={delta < 0}
			class:same={delta === 0}
			title="Change from this contest"
		>
			{deltaText}
		</i>
	{/if}
</button>

<style>
	button {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		justify-items: start;
		gap: 0.5rem;
		padding: clamp(0.8rem, 3.2vw, 1.5rem) clamp(0.8rem, 3.6vw, 1.75rem)
			clamp(1rem, 3.4vw, 1.65rem);
		border-radius: 0.8rem;
		text-align: left;
		color: var(--color);
		pointer-events: auto;
	}

	button[aria-pressed="true"] {
		background-color: var(--bg1);
	}

	button > span {
		grid-column: 1 / -1;
		font-size: clamp(0.75rem, 3.4vw, 1.05rem);
		line-height: 1.4;
		white-space: nowrap;
	}

	b {
		margin-left: -0.06em;
		font: 500 min(11.5vw, 13.5vh, 7.25rem) / 0.8 "Inconsolata", Courier,
			monospace;
		letter-spacing: -0.02em;
	}

	i {
		font: 500 clamp(0.95rem, 4.2vw, 2rem) / 1 "Inconsolata", Courier, monospace;
		color: var(--green);
		transition: none;
	}

	i.down {
		color: var(--red);
	}

	i.same {
		color: var(--fg);
		opacity: 0.5;
	}

	i.failed {
		max-width: min-content;
		font-family: inherit;
		font-size: clamp(0.75rem, 3.4vw, 1.05rem);
		font-weight: 400;
		line-height: 1.2;
		text-align: right;
		color: var(--red);
	}

	.dimmed > * {
		opacity: 0.8;
	}

	.loading {
		position: relative;
		width: 1.9rem;
		height: 1.9rem;
	}

	.loader-small {
		background-color: transparent;
	}
</style>
