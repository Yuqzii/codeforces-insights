<script>
	import { MediaQuery } from "svelte/reactivity";
	import ContestPopup from "./ContestPopup.svelte";
	import PerformancePopup from "./PerformancePopup.svelte";
	import { chartColors } from "../state/chart-state.svelte.js";
	import { isInScope, isPlotted, ratingsAt } from "../contest-timeline.js";
	import { formatDate } from "../format-date.js";
	import { loadChart } from "../chart/load-chart.js";
	import { chartStart, ratingChartConfig } from "../chart/rating-chart.js";

	const wideScreen = new MediaQuery("min-width: 700px");

	// The chart is drawn behind the cards element, and keeps clear of it.
	const { contests, branch, scope, cards, picked, onPick } = $props();

	let chart = $state.raw();
	let container = $state();
	let contestPopup = $state.raw();
	let performancePopup = $state.raw();

	const plotted = $derived(contests.filter(isPlotted));
	const chartStartTime = $derived(chartStart(plotted));
	const selectable = $derived(plotted.filter((contest) => (
		contest.time >= chartStartTime && isInScope(contest, scope)
	)));
	// A contest picked in the list can be older than the chart.
	const pickedOnChart = $derived(picked?.time >= chartStartTime ? picked : undefined);
	const ariaContest = $derived(picked ?? selectable.at(-1));
	const activeIndex = $derived(selectable.indexOf(ariaContest));
	const ariaText = $derived(ariaContest ? describe(ariaContest) : "No contests");

	function mountChart(canvas) {
		const rootFontSize = parseFloat(getComputedStyle(document.documentElement).fontSize);
		// Read synchronously, as reads after an await are not tracked for re-running.
		const colors = chartColors.current;
		const config = ratingChartConfig({
			contests: plotted,
			branch,
			scope,
			colors,
			isWide: wideScreen.current,
			fontSize: Math.max(11, rootFontSize * 0.8),
			getCardBounds,
			getPicked: () => pickedOnChart,
		});
		config.plugins.push({
			id: "popups",
			afterDatasetsDraw(chart) {
				const performanceBounds = performancePopup.place(chart);
				contestPopup?.place(chart, performanceBounds);
			},
		});

		const observer = new ResizeObserver(() => chart?.update("none"));
		observer.observe(cards);

		let cancelled = false;
		loadChart(colors).then((Chart) => {
			if (cancelled) return;
			chart = new Chart(canvas, config);
			// The rank labels are drawn with the font.
			document.fonts.ready.then(() => {
				if (!cancelled) chart.draw();
			});
		});

		return () => {
			cancelled = true;
			observer.disconnect();
			chart?.destroy();
			chart = undefined;
		};
	}

	// The edges of the cards, relative to the chart.
	function getCardBounds() {
		const chartBox = container.getBoundingClientRect();
		const cardsBox = cards.getBoundingClientRect();
		return {
			top: cardsBox.top - chartBox.top,
			right: cardsBox.right - chartBox.left,
			bottom: cardsBox.bottom - chartBox.top,
		};
	}

	function pickNearest(e) {
		if (!chart || selectable.length === 0) return;

		const time = chart.scales.x.getValueForPixel(e.offsetX);
		let nearest = selectable[0];
		for (const contest of selectable) {
			if (Math.abs(contest.time - time) < Math.abs(nearest.time - time)) nearest = contest;
		}
		onPick(nearest);
	}

	function handleKey(e) {
		if (e.key === "Escape") onPick(undefined);

		const last = selectable.length - 1;
		const current = picked ? activeIndex : last;
		const next = {
			ArrowLeft: current - 1,
			ArrowDown: current - 1,
			ArrowRight: current + 1,
			ArrowUp: current + 1,
			Home: 0,
			End: last,
		}[e.key];
		if (next === undefined) return;

		e.preventDefault();
		onPick(selectable[Math.max(0, Math.min(last, next))]);
	}

	function handleLeave(e) {
		// Touch also leaves when the finger is lifted, where the contest should stay highlighted.
		if (e.pointerType === "mouse") onPick(undefined);
	}

	function handleFocus(e) {
		if (e.target.matches(":focus-visible")) onPick(selectable.at(-1));
	}

	function describe(contest) {
		const { official, virtual } = ratingsAt(contests, contest);
		return [
			contest.name,
			formatDate(contest.time),
			`performance ${contest.performance ?? "unknown"}`,
			`rating ${official.value ?? "none"}`,
			`virtual rating ${virtual.value ?? "none"}`,
		].join(", ");
	}

	// The highlighted contest is drawn on the canvas.
	$effect(() => {
		void picked;
		chart?.draw();
	});
</script>

<div class="chart" bind:this={container}>
	<canvas
		tabindex="0"
		role="slider"
		aria-label="Rating history"
		aria-valuemin="1"
		aria-valuemax={Math.max(1, selectable.length)}
		aria-valuenow={Math.max(1, activeIndex + 1)}
		aria-valuetext={ariaText}
		onpointermove={pickNearest}
		onpointerdown={pickNearest}
		onpointerleave={handleLeave}
		onfocus={handleFocus}
		onblur={() => onPick(undefined)}
		onkeydown={handleKey}
		{@attach mountChart}
	></canvas>
</div>
<PerformancePopup contest={pickedOnChart} {container} {getCardBounds} bind:this={performancePopup} />
<ContestPopup contest={pickedOnChart} {container} {getCardBounds} bind:this={contestPopup} />

<style>
	.chart {
		position: absolute;
		z-index: 1;
		inset: 0;
		min-width: 0;
	}

	canvas {
		display: block;
		touch-action: pan-y;
		cursor: crosshair;
	}

	canvas:focus-visible {
		outline: 2px solid var(--blue);
		outline-offset: -2px;
	}
</style>
