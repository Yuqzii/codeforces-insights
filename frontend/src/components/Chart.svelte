<script>
	import { chartColors } from "../chart-state.svelte.js";

	const { config, label, square = false } = $props();

	function draw(canvas) {
		// Read synchronously, as reads after an await are not tracked for re-running.
		const cfg = config;
		const colors = chartColors.current;

		let chart;
		let cancelled = false;

		// Loaded lazily so the page doesn't wait for Chart.js, which is large.
		(async () => {
			const { default: Chart } = await import("chart.js/auto");
			await import("chartjs-adapter-date-fns");
			if (cancelled) return;

			Chart.defaults.color = colors.fg;
			Chart.defaults.borderColor = colors.border;
			Chart.defaults.plugins.tooltip.backgroundColor = colors.bg2;
			Chart.defaults.plugins.tooltip.borderColor = colors.fg;
			Chart.defaults.plugins.tooltip.bodyColor = colors.fg;
			Chart.defaults.plugins.tooltip.titleColor = colors.fg;

			chart = new Chart(canvas, cfg);
		})();

		return () => {
			cancelled = true;
			chart?.destroy();
		};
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
