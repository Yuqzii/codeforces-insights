<script>
	import { chartColors } from "../state/chart-state.svelte.js";
	import { loadChart } from "../chart/load-chart.js";

	const { config, label, square = false } = $props();

	function draw(canvas) {
		// Read synchronously, as reads after an await are not tracked for re-running.
		const cfg = config;
		const colors = chartColors.current;

		let chart;
		let cancelled = false;

		loadChart(colors).then((Chart) => {
			if (!cancelled) chart = new Chart(canvas, cfg);
		});

		return () => {
			cancelled = true;
			chart?.destroy();
		};
	}
</script>

<div class:square role="img" aria-label={label}>
	<canvas {@attach draw}></canvas>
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
