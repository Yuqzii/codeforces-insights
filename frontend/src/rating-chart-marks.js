// Draws what Chart.js can't: the rank lines, and the markers of the highlighted contest.
import { ratingRanges } from "./chart-state.svelte.js";

export const CHART_FONT = '"Fira Code", monospace';
export const CARD_GAP = 24; // Distance in px between the cards and anything on the chart.

const RANK_GLOW_OPACITY = 0.035;
const RANK_LABEL_SPACING = 4;
const MARKER_RADIUS = 7;

// The lowest rating of every rank, except the lowest rank which has none.
export const rankCutoffs = ratingRanges.slice(1).map((range, i) => ({
	rating: range.min,
	color: range.color.slice(0, 7), // Without alpha.
	ratingBelow: ratingRanges[i].min,
	ratingAbove: ratingRanges[i + 2]?.min,
}));

// Fills from startY in the direction of height, which is negative for upwards.
function drawGlow(ctx, startY, height, width, color) {
	const gradient = ctx.createLinearGradient(0, startY, 0, startY + height);
	gradient.addColorStop(0, color);
	gradient.addColorStop(0.5, `${color}59`);
	gradient.addColorStop(1, `${color}00`);
	ctx.fillStyle = gradient;
	ctx.fillRect(0, startY, width, height);
}

// A short, faint glow in the rank's color around each rank line, reaching further up than down.
function drawRankGlow({ ctx, width, height, scales: { y } }, cutoffs) {
	ctx.save();
	ctx.globalAlpha = RANK_GLOW_OPACITY;
	for (const { rating, color, ratingBelow, ratingAbove } of cutoffs) {
		const lineY = Math.round(y.getPixelForValue(rating));
		const spaceAbove = lineY - y.getPixelForValue(ratingAbove ?? y.max);
		const spaceBelow = y.getPixelForValue(Math.max(ratingBelow, y.min)) - lineY;
		drawGlow(ctx, lineY, -Math.min(110, spaceAbove * 0.7), width, color);
		drawGlow(ctx, lineY, Math.min(30, spaceBelow * 0.35), width, color);
	}

	// Clears the glow towards the bottom so the section still ends in the page color.
	const fadeStart = height * 0.75;
	const fade = ctx.createLinearGradient(0, fadeStart, 0, height - 20);
	fade.addColorStop(0, "#0000");
	fade.addColorStop(1, "#000");
	ctx.globalAlpha = 1;
	ctx.globalCompositeOperation = "destination-out";
	ctx.fillStyle = fade;
	ctx.fillRect(0, fadeStart, width, height - fadeStart);
	ctx.restore();
}

// Leaves out labels that would overlap, but always keeps the highest and lowest.
function selectLabels(lines, fontSize) {
	const labels = [lines[0], lines.at(-1)];
	const minDistance = fontSize + RANK_LABEL_SPACING;
	for (let i = lines.length - 2; i >= 1; i--) {
		const line = lines[i];
		if (labels.every(label => Math.abs(label.lineY - line.lineY) >= minDistance))
			labels.push(line);
	}
	return labels;
}

function drawRankLines({ ctx, width, scales: { y } }, cutoffs, { side, labelWidth, fontSize }) {
	const lines = cutoffs.map(({ rating, color }) => ({
		rating,
		color,
		lineY: Math.round(y.getPixelForValue(rating)) + 0.5, // Half pixels give sharp lines.
	}));
	const labelEnd = width - side;
	const lineEnd = labelEnd - labelWidth - 6;

	ctx.save();
	ctx.lineWidth = 1;
	ctx.globalAlpha = 0.3;
	for (const { lineY, color } of lines) {
		ctx.strokeStyle = color;
		ctx.beginPath();
		ctx.moveTo(0, lineY);
		ctx.lineTo(lineEnd, lineY);
		ctx.stroke();
	}

	ctx.font = `${fontSize}px ${CHART_FONT}`;
	ctx.textAlign = "right";
	ctx.textBaseline = "middle";
	ctx.globalAlpha = 0.9;
	for (const { rating, lineY, color } of selectLabels(lines, fontSize)) {
		ctx.fillStyle = color;
		ctx.fillText(String(rating), labelEnd, lineY);
	}
	ctx.restore();
}

function drawMarker(ctx, x, y, { color, outline, isDiamond }) {
	ctx.beginPath();
	if (isDiamond) {
		const reach = MARKER_RADIUS * 1.3;
		ctx.moveTo(x, y - reach);
		ctx.lineTo(x + reach, y);
		ctx.lineTo(x, y + reach);
		ctx.lineTo(x - reach, y);
		ctx.closePath();
	} else {
		ctx.arc(x, y, MARKER_RADIUS, 0, 2 * Math.PI);
	}
	ctx.fillStyle = color;
	ctx.fill();
	ctx.lineWidth = 3;
	ctx.strokeStyle = outline;
	ctx.stroke();
}

function drawVerticalLine(ctx, x, top, bottom, color) {
	ctx.save();
	ctx.lineWidth = 1;
	ctx.strokeStyle = color;
	ctx.globalAlpha = 0.4;
	ctx.beginPath();
	ctx.moveTo(x, top);
	ctx.lineTo(x, bottom);
	ctx.stroke();
	ctx.restore();
}

function drawPickedContest(chart, contest, colors, cards) {
	const { ctx, chartArea, scales } = chart;
	const x = scales.x.getPixelForValue(contest.time);
	const isUnderCards = x < cards.right + CARD_GAP;
	drawVerticalLine(
		ctx, x, isUnderCards ? cards.bottom + 16 : chartArea.top, chartArea.bottom, colors.fg,
	);

	const markers = [
		{ value: contest.virtualRating, color: colors.aqua, isDiamond: true },
		{ value: contest.rating, color: colors.orange, isDiamond: false },
		{ value: contest.performance, color: colors.green, isDiamond: contest.isVirtual },
	];
	for (const { value, color, isDiamond } of markers) {
		if (value === undefined) continue;
		const y = scales.y.getPixelForValue(value);
		drawMarker(ctx, x, y, { color, outline: colors.bgDark, isDiamond });
	}
}

// Where the popup with the contest's performance can be placed.
function popupAnchor({ scales: { x, y } }, contest) {
	return {
		x: x.getPixelForValue(contest.time),
		y: y.getPixelForValue(contest.performance),
		chartBottom: y.bottom,
		ratingYs: [contest.rating, contest.virtualRating]
			.filter(rating => rating !== undefined)
			.map(rating => y.getPixelForValue(rating)),
	};
}

// @param cutoffs The rank cutoffs to draw a line for, in ascending order.
// @param branch Where the virtual rating splits off, if that is on the chart.
// @param getCardBounds, getPicked, onDrawPicked See ratingChartConfig.
export function ratingMarksPlugin({
	cutoffs, branch, layout, colors, getCardBounds, getPicked, onDrawPicked,
}) {
	return {
		id: "ratingMarks",
		beforeDraw: chart => drawRankGlow(chart, cutoffs),
		beforeDatasetsDraw: chart => drawRankLines(chart, cutoffs, layout),
		afterDatasetsDraw: chart => {
			const { ctx, scales: { x, y } } = chart;
			if (branch) {
				drawMarker(ctx, x.getPixelForValue(branch.time), y.getPixelForValue(branch.rating), {
					color: colors.aqua,
					outline: colors.bgDark,
					isDiamond: true,
				});
			}

			const picked = getPicked();
			if (!picked) return;
			drawPickedContest(chart, picked, colors, getCardBounds());
			if (picked.performance !== undefined) onDrawPicked(popupAnchor(chart, picked));
		},
	};
}
