<script>
	const { config, label, square = false } = $props();

	function draw(canvas) {
		const chart = new Chart(canvas, config);
		return () => chart.destroy();
	}
</script>

<div class:square>
	<canvas role="img" aria-label={label} {@attach draw}></canvas>
</div>

<style>
	div {
		position: relative;
		flex: 1;
		min-height: 0;
		max-width: 100%;
		max-height: 100%;
	}

	canvas {
		max-width: 100%;
		max-height: 100%;
		display: block;
	}

	.square {
		align-self: center;
		aspect-ratio: 1;
	}
</style>
