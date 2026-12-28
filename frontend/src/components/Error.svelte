<script>
	const { error, title = "Error", message, onRetry } = $props();
</script>

<div>
	<h4>{title}</h4>
	<p>{message ?? error}</p>
	{#if onRetry}
		<button type="button" class="depth-1 depth1-interactive" onclick={onRetry}>
			Try again
		</button>
	{/if}
</div>

<style>
	div {
		background-color: color-mix(in srgb, transparent, var(--red) 20%);
		border: 1px solid var(--red);
		border-radius: 0.5em;
		padding: 1em;
		color: var(--red);
	}

	h4 {
		font-size: 1.3rem;
		margin-top: 0;
	}

	p {
		margin: 0;
		color: var(--fg);
	}

	button {
		min-height: 44px;
		margin-top: 0.75rem;
		padding: 0.5em 1.2em;
		font: inherit;
	}
</style>
