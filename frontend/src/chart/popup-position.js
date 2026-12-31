// Distances in px.
const MARKER_GAP = 16;
const MARGIN = 8;

function clamp(value, min, max) {
	return Math.max(min, Math.min(max, value));
}

// Finds where to place the popup for a marker on the rating chart. Prefers sitting above or below
// the marker, facing away from the lines. Sits beside it or below the ratings from the same contest
// if it would otherwise cover them.
// @param marker The position of the marker, the bottom of the chart, and the ratings' y-positions.
// @param cards The edges of the cards, which the popup must not cover.
// @param avoid The bounds of an already positioned popup, if any.
export function popupPosition({ marker, width, height, chartWidth, cards, avoid }) {
	const size = { width, height };
	const preferred = preferredPosition({ marker, width, height, chartWidth, cards });
	if (!avoid || !overlaps(preferred, size, avoid)) return preferred;

	const chart = {
		left: MARGIN,
		top: cards.top,
		right: chartWidth - MARGIN,
		bottom: marker.chartBottom,
	};
	const clearOfCards = [
		{ ...chart, top: cards.bottom + MARGIN },
		{ ...chart, left: cards.right + MARKER_GAP },
	];
	return nearestClearPosition(preferred, size, avoid, clearOfCards) ??
		nearestClearPosition(preferred, size, avoid, [chart]) ??
		preferred;
}

function overlaps({ left, top }, { width, height }, avoid) {
	return left + width > avoid.left - MARGIN &&
		left < avoid.left + avoid.width + MARGIN &&
		top + height > avoid.top - MARGIN &&
		top < avoid.top + avoid.height + MARGIN;
}

function nearestClearPosition({ left, top }, { width, height }, avoid, areas) {
	let nearest;
	let nearestDistance = Infinity;
	for (const area of areas) {
		const sides = [
			{ ...area, bottom: Math.min(area.bottom, avoid.top - MARGIN) },
			{ ...area, top: Math.max(area.top, avoid.top + avoid.height + MARGIN) },
			{ ...area, right: Math.min(area.right, avoid.left - MARGIN) },
			{ ...area, left: Math.max(area.left, avoid.left + avoid.width + MARGIN) },
		];
		for (const side of sides) {
			const maxLeft = side.right - width;
			const maxTop = side.bottom - height;
			if (side.left > maxLeft || side.top > maxTop) continue;

			const x = clamp(left, side.left, maxLeft);
			const y = clamp(top, side.top, maxTop);
			const distance = Math.hypot(x - left, y - top);
			if (distance >= nearestDistance) continue;

			nearest = { left: x, top: y };
			nearestDistance = distance;
		}
	}
	return nearest;
}

function preferredPosition({ marker, width, height, chartWidth, cards }) {
	const { x, y, chartBottom, ratingYs } = marker;
	const maxLeft = Math.max(MARGIN, chartWidth - width - MARGIN);
	const centeredLeft = clamp(x - width / 2, MARGIN, maxLeft);

	function minTop(left) {
		const isUnderCards = left < cards.right + MARKER_GAP;
		return isUnderCards ? cards.bottom + MARGIN : cards.top;
	}

	function limitTop(top, left) {
		return clamp(top, minTop(left), chartBottom - height);
	}

	function fitsCentered(top) {
		const bottom = top + height;
		const coversRating = ratingYs.some(ratingY => (
			ratingY >= top - MARGIN && ratingY <= bottom + MARGIN
		));
		return top >= minTop(centeredLeft) && bottom <= chartBottom && !coversRating;
	}

	const aboveTop = y - MARKER_GAP - height;
	const belowTop = y + MARKER_GAP;
	const isHighest = ratingYs.every(ratingY => y <= ratingY);
	const centeredTops = isHighest ? [aboveTop, belowTop] : [belowTop, aboveTop];
	const centeredTop = centeredTops.find(fitsCentered);
	if (centeredTop !== undefined) return { left: centeredLeft, top: centeredTop };

	const rightLeft = x + MARKER_GAP;
	const leftLeft = x - MARKER_GAP - width;
	const besideLeft = [rightLeft, leftLeft].find(left => left >= MARGIN && left <= maxLeft);
	if (besideLeft !== undefined) {
		return { left: besideLeft, top: limitTop(y - height / 2, besideLeft) };
	}

	const belowRatingsTop = Math.max(y, ...ratingYs) + MARKER_GAP;
	return { left: centeredLeft, top: limitTop(belowRatingsTop, centeredLeft) };
}
