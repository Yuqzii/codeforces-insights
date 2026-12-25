<script>
	const { error, title = "Error" } = $props();
</script>

<div>
	<h4>{title}</h4>
	<p>{error}</p>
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
	}
</style>
