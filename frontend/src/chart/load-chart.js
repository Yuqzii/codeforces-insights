// Loaded lazily so the page doesn't wait for Chart.js, which is large.
export async function loadChart(colors) {
	const { default: Chart } = await import("chart.js/auto");
	await import("chartjs-adapter-date-fns");

	Chart.defaults.color = colors.fg;
	Chart.defaults.borderColor = colors.border;
	Chart.defaults.plugins.tooltip.backgroundColor = colors.bg2;
	Chart.defaults.plugins.tooltip.borderColor = colors.fg;
	Chart.defaults.plugins.tooltip.bodyColor = colors.fg;
	Chart.defaults.plugins.tooltip.titleColor = colors.fg;
	return Chart;
}
