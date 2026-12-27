<script>
	import { MediaQuery } from "svelte/reactivity";
	import Rating from "./Rating.svelte";
	import { chartColors } from "../chart-state.svelte.js";
	import { isInScope, isPlotted, ratingsAt } from "../contest-timeline.js";
	import { formatDate } from "../format-date.js";
	import { loadChart } from "../load-chart.js";
	import { popupPosition } from "../popup-position.js";
	import { chartStart, ratingChartConfig } from "../rating-chart.js";

	const wideScreen = new MediaQuery("min-width: 700px");

	// The chart is drawn behind the cards element, and keeps clear of it.
	const { contests, branch, scope, cards, picked, onPick } = $props();

	let chart = $state.raw();
	let container = $state();
	let popup = $state();

	const plotted = $derived(contests.filter(isPlotted));
	const start = $derived(chartStart(plotted));
	const selectable = $derived(plotted.filter((contest) => (
		contest.time >= start && isInScope(contest, scope)
	)));
	// A contest picked in the list can be older than the chart.
	const pickedOnChart = $derived(picked?.time >= start ? picked : undefined);
	const described = $derived(picked ?? selectable.at(-1));
	const position = $derived(selectable.indexOf(described));
	const description = $derived(described ? describe(described) : "No contests");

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

	function placePopup(marker) {
		const { left, top } = popupPosition({
			marker,
			width: popup.offsetWidth,
			height: popup.offsetHeight,
			chartWidth: container.clientWidth,
			cards: getCardBounds(),
		});
		popup.style.transform = `translate(${Math.round(left)}px, ${Math.round(top)}px)`;
	}

	function draw(canvas) {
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
			onDrawPicked: placePopup,
		});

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
			chart?.destroy();
			chart = undefined;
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
		const current = picked ? position : last;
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

	$effect(() => {
		const observer = new ResizeObserver(() => chart?.update("none"));
		observer.observe(cards);
		return () => observer.disconnect();
	});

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
		aria-valuenow={Math.max(1, position + 1)}
		aria-valuetext={description}
		onpointermove={pickNearest}
		onpointerdown={pickNearest}
		onpointerleave={handleLeave}
		onfocus={handleFocus}
		onblur={() => onPick(undefined)}
		onkeydown={handleKey}
		{@attach draw}
	></canvas>
</div>
<div
	class="popup depth-2"
	class:diamond={pickedOnChart?.isVirtual}
	hidden={pickedOnChart?.performance === undefined}
	aria-hidden="true"
	bind:this={popup}
>
	<span class="key">Performance</span>
	<Rating value={pickedOnChart?.performance} />
</div>

<style>
	.chart {
		position: absolute;
		z-index: 1;
		inset: 0;
		min-width: 0;
		animation: draw 1.4s 0.3s linear backwards;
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

	.popup {
		position: absolute;
		z-index: 2;
		top: 0;
		left: 0;
		width: max-content;
		max-width: calc(100% - 16px);
		padding: 0.5rem 0.8rem;
		box-sizing: border-box;
		border-radius: 0.5rem;
		line-height: 1.4;
		pointer-events: none;
	}

	.key {
		margin-right: 0.4em;
		color: var(--green);
	}

	.key::before {
		content: "";
		display: inline-block;
		width: 0.55em;
		height: 0.55em;
		margin-right: 0.5em;
		border-radius: 50%;
		background: var(--green);
	}

	.diamond .key::before {
		border-radius: 0;
		transform: rotate(45deg) scale(0.9);
	}

	@keyframes draw {
		from {
			clip-path: inset(0 100% 0 0);
		}

		to {
			clip-path: inset(0);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.chart {
			animation: none;
		}
	}
</style>
