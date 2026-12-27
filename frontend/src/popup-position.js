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

	function minTop(left) {
		const isUnderCards = left < cards.right + MARKER_GAP;
		return isUnderCards ? cards.bottom + MARGIN : cards.top;
	}

	function limitTop(top, left) {
		return clamp(top, minTop(left), chartBottom - height);
	}

	const centered = clamp(x - width / 2, MARGIN, maxLeft);

	function fitsCentered(top) {
		const bottom = top + height;
		const coversRating = ratingYs.some(ratingY => (
			ratingY >= top - MARGIN && ratingY <= bottom + MARGIN
		));
		return top >= minTop(centered) && bottom <= chartBottom && !coversRating;
	}

	const above = y - MARKER_GAP - height;
	const below = y + MARKER_GAP;
	const isHighest = ratingYs.every(ratingY => y <= ratingY);
	const top = (isHighest ? [above, below] : [below, above]).find(fitsCentered);
	if (top !== undefined) return { left: centered, top };

	const beside = [x + MARKER_GAP, x - MARKER_GAP - width]
		.find(left => left >= MARGIN && left <= maxLeft);
	if (beside !== undefined) return { left: beside, top: limitTop(y - height / 2, beside) };

	const belowRatings = Math.max(y, ...ratingYs) + MARKER_GAP;
	return { left: centered, top: limitTop(belowRatings, centered) };
}
