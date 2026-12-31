import { isInScope } from "../contest-timeline.js";
import { curveValueAt } from "./monotone-curve.js";
import { CARD_GAP, CHART_FONT, rankCutoffs, ratingMarksPlugin } from "./rating-chart-marks.js";

const DAY = 24 * 60 * 60 * 1000;
const YEAR = 365 * DAY;
const MIN_CUTOFFS = 2;
const LABEL_GAP = 12;
const ENTRANCE_DURATION = 1200;
const DIMMED = "40"; // Alpha for the contests not in the selected scope.

// The chart shows the year up to the latest contest, or the whole history if it is shorter.
export function chartStart(contests) {
	return Math.max(contests[0].time, contests.at(-1).time - YEAR);
}

export function ratingChartConfig({
	contests, branch, scope, colors, isWide, fontSize, getCardBounds, getPicked,
}) {
	const layout = chartLayout(isWide, fontSize);
	const start = chartStart(contests);
	const times = timeRange(start, contests.at(-1).time);

	const officialLine = cutLine(officialRatingPoints(contests, layout), start);
	const virtualLine = cutLine(virtualRatingPoints(contests, branch, layout), start);
	const lines = [officialLine, virtualLine];
	const performances = performanceDataset(
		contests.filter(contest => (
			contest.performance !== undefined && contest.time >= start
		)),
		scope,
		colors.green,
		layout,
	);

	const points = [
		...lines.flatMap(line => visiblePoints(line, start)),
		...performances.data,
	];
	const { low, high } = ratingRangeWithCutoffs(points.map(point => point.y));
	const cutoffs = rankCutoffs.filter(({ rating }) => rating >= low && rating <= high);
	const onFitScale = scale => fitYAxis(scale, {
		lines, points, cutoffs, low, times, layout, cards: getCardBounds(),
	});

	const marks = ratingMarksPlugin({
		cutoffs,
		branch: branch?.time >= start ? branch : undefined,
		layout,
		colors,
		getCardBounds,
		getPicked,
	});
	const datasets = [
		lineDataset(officialLine, {
			color: colors.orange,
			isDimmed: scope === "virtual",
			isVirtual: false,
			lineWidth: layout.lineWidth,
		}),
		lineDataset(virtualLine, {
			color: colors.aqua,
			isDimmed: scope === "official",
			isVirtual: true,
			lineWidth: layout.lineWidth,
		}),
		performances,
	];

	let progress = 1;
	let frame;

	return {
		type: "line",
		plugins: [{
			id: "ratingEntrance",
			afterInit(chart) {
				if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;

				progress = 0;
				const start = performance.now();
				function advance(now) {
					const elapsed = (now - start) / ENTRANCE_DURATION;
					progress = elapsed >= 1 ? 1 : 1 - 2 ** (-10 * elapsed);
					chart.draw();
					frame = progress < 1 ? requestAnimationFrame(advance) : undefined;
				}
				frame = requestAnimationFrame(advance);
			},
			beforeDatasetsDraw({ ctx, chartArea, height }) {
				if (progress === 1) return;

				ctx.save();
				ctx.beginPath();
				ctx.rect(chartArea.left, 0, chartArea.width * progress, height);
				ctx.clip();
			},
			afterDatasetsDraw({ ctx }) {
				if (progress < 1) ctx.restore();
			},
			afterDestroy() {
				if (frame !== undefined) cancelAnimationFrame(frame);
			},
		}, marks],
		data: { datasets },
		options: chartOptions({ times, low, layout, colors, onFitScale }),
	};
}

// Sizes in px. Narrow screens have less space around the lines.
function chartLayout(isWide, fontSize) {
	const side = isWide ? 24 : 12;
	const labelWidth = Math.ceil(fontSize * 0.6 * 4); // Four digits in a monospace font.
	const lineHeight = fontSize * 1.2;
	const tickLength = isWide ? 8 : 0;
	const tickPadding = isWide ? 8 : 2;
	const circleRadius = isWide ? 4 : 3;

	return {
		fontSize,
		side,
		labelWidth,
		right: side + labelWidth + LABEL_GAP,
		bottom: isWide ? 28 + Math.ceil(lineHeight) : 0,
		tickLength,
		tickPadding,
		estimatedAxisHeight: tickLength + 2 * tickPadding + lineHeight,
		lineWidth: isWide ? 3 : 2.5,
		circleRadius,
		diamondRadius: circleRadius * 1.35,
	};
}

function officialRatingPoints(contests, { circleRadius }) {
	const points = contests
		.filter(contest => contest.rating !== undefined)
		.map(contest => ({ x: contest.time, y: contest.rating, radius: circleRadius }));

	// Extends the line to the latest contest.
	if (points.length > 0)
		points.push({ x: contests.at(-1).time, y: points.at(-1).y, radius: 0 });
	return points;
}

function virtualRatingPoints(contests, branch, { diamondRadius }) {
	const points = contests
		.filter(contest => contest.virtualRating !== undefined)
		.map(contest => ({
			x: contest.time,
			y: contest.virtualRating,
			radius: contest.isVirtual ? diamondRadius : 0,
		}));

	if (branch) points.unshift({ x: branch.time, y: branch.rating, radius: 0 });
	return points;
}

// Removes the points before start, except the last of them if the line continues from it.
function cutLine(points, start) {
	const firstVisible = points.findIndex(point => point.x >= start);
	if (firstVisible === -1) return { points: [], startsOutside: false };
	if (firstVisible === 0) return { points, startsOutside: false };

	const outside = { ...points[firstVisible - 1], radius: 0 };
	return { points: [outside, ...points.slice(firstVisible)], startsOutside: true };
}

// The points of a line that are on the chart, including where it crosses the left edge.
function visiblePoints({ points, startsOutside }, start) {
	const visible = points.filter(point => point.x >= start);
	if (startsOutside) visible.push({ x: start, y: curveValueAt(points, start) });
	return visible;
}

// The range of the values, extended to the closest rank cutoffs if it has fewer than two.
function ratingRangeWithCutoffs(values) {
	const lowest = Math.min(...values);
	const highest = Math.max(...values);
	const distanceTo = rating => Math.max(lowest - rating, rating - highest, 0);

	const closest = rankCutoffs
		.map(cutoff => cutoff.rating)
		.sort((a, b) => distanceTo(a) - distanceTo(b))
		.slice(0, MIN_CUTOFFS);
	return {
		low: Math.min(lowest, ...closest),
		high: Math.max(highest, ...closest),
	};
}

function timeRange(start, end) {
	return start === end ? { start: start - DAY, end: end + DAY } : { start, end };
}

// Makes the lines as steep as possible without anything ending up behind the cards.
function fitYAxis(scale, { lines, points, cutoffs, low, times, layout, cards }) {
	const { width, height, scales } = scale.chart;
	const { start, end } = times;
	const bottomPadding = Math.ceil(layout.fontSize / 2) + 6; // Leaves room for the lowest label.
	const plotWidth = width - layout.side - layout.right;
	const cardsEndTime = start
		+ (cards.right + CARD_GAP - layout.side) / plotWidth * (end - start);
	const ceilingUnderCards = cards.bottom + CARD_GAP + 4;
	const ceilingBesideCards = cards.top + 12;

	// The x-axis has no height until it has been laid out once.
	const axisHeight = scales.x?.height ?? layout.estimatedAxisHeight;
	const plotBottom = height - layout.bottom - axisHeight;

	// The lines can go behind the corner of the cards even when no point does.
	const crossings = lines
		.map(line => ({ x: cardsEndTime, y: curveValueAt(line.points, cardsEndTime) }))
		.filter(crossing => crossing.y !== undefined);
	const cutoffStarts = cutoffs.map(({ rating }) => ({ x: start, y: rating }));

	// The largest number of pixels per rating point where everything fits.
	let pixelsPerRating = Infinity;
	for (const point of [...points, ...crossings, ...cutoffStarts]) {
		if (point.y === low) continue;
		const ceiling = point.x <= cardsEndTime ? ceilingUnderCards : ceilingBesideCards;
		const availableHeight = plotBottom - bottomPadding - ceiling;
		const scaleForPoint = Math.max(Number.EPSILON, availableHeight / (point.y - low));
		pixelsPerRating = Math.min(pixelsPerRating, scaleForPoint);
	}
	scale.min = low - bottomPadding / pixelsPerRating;
	scale.max = scale.min + plotBottom / pixelsPerRating;
}

function lineDataset({ points, startsOutside }, { color, isDimmed, isVirtual, lineWidth }) {
	const shade = isDimmed ? color + DIMMED : color;
	return {
		data: points,
		borderColor: shade,
		backgroundColor: shade,
		borderWidth: lineWidth,
		cubicInterpolationMode: "monotone",
		pointRadius: points.map(point => point.radius),
		pointStyle: isVirtual ? "rectRot" : "circle",
		pointBorderWidth: 0,
		// Hides the line before the left edge.
		clip: startsOutside ? { left: 0, top: false, right: false, bottom: false } : false,
	};
}

function performanceDataset(contests, scope, color, { circleRadius, diamondRadius }) {
	return {
		data: contests.map(contest => ({ x: contest.time, y: contest.performance })),
		showLine: false,
		backgroundColor: contests.map(contest => (
			isInScope(contest, scope) ? color : color + DIMMED
		)),
		pointStyle: contests.map(contest => (contest.isVirtual ? "rectRot" : "circle")),
		pointRadius: contests.map(contest => (contest.isVirtual ? diamondRadius : circleRadius)),
		pointBorderWidth: 0,
	};
}

function chartOptions({ times, low, layout, colors, onFitScale }) {
	return {
		animation: false,
		events: [],
		clip: false,
		maintainAspectRatio: false,
		layout: { padding: { left: layout.side, right: layout.right, bottom: layout.bottom } },
		plugins: { legend: { display: false }, tooltip: { enabled: false } },
		scales: {
			x: {
				type: "time",
				min: times.start,
				max: times.end,
				time: { unit: "month", displayFormats: { month: "MMM yyyy" } },
				grid: { display: false, tickLength: layout.tickLength },
				border: { display: false },
				ticks: {
					maxRotation: 0,
					autoSkipPadding: 40,
					padding: layout.tickPadding,
					color: `${colors.fg}a6`,
					font: { family: CHART_FONT, size: layout.fontSize },
				},
			},
			y: { display: false, bounds: "data", min: low, afterDataLimits: onFitScale },
		},
	};
}
