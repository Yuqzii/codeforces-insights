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
export function popupPosition({ marker, width, height, chartWidth, cards }) {
	const { x, y, chartBottom, ratingYs } = marker;
	const maxLeft = Math.max(MARGIN, chartWidth - width - MARGIN);
	const centeredLeft = clamp(x - width / 2, MARGIN, maxLeft);

	function minTop(left) {
		if (!cards) return MARGIN;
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
