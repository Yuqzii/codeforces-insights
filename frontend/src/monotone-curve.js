// Calculates the same curve as Chart.js draws with cubicInterpolationMode "monotone".

function segmentSlopes(points) {
	return points.slice(1).map((next, i) => {
		const point = points[i];
		return next.x === point.x ? 0 : (next.y - point.y) / (next.x - point.x);
	});
}

function pointTangents(points) {
	const slopes = segmentSlopes(points);

	const tangents = points.map((_, i) => {
		if (i === 0) return slopes[0];
		if (i === points.length - 1) return slopes[i - 1];

		const isPeakOrFlat = slopes[i - 1] * slopes[i] <= 0;
		return isPeakOrFlat ? 0 : (slopes[i - 1] + slopes[i]) / 2;
	});

	// Limits the tangents so that the curve never goes past the points.
	for (let i = 0; i < slopes.length; i++) {
		const slope = slopes[i];
		if (slope === 0) {
			tangents[i] = 0;
			tangents[i + 1] = 0;
			continue;
		}
		const length = Math.hypot(tangents[i] / slope, tangents[i + 1] / slope);
		if (length <= 3) continue;
		tangents[i] *= 3 / length;
		tangents[i + 1] *= 3 / length;
	}

	return tangents;
}

// The value of the curve through the points at x, or undefined if x is outside of it.
export function curveValueAt(points, x) {
	const last = points.at(-1);
	if (x === last?.x) return last.y;

	const i = points.findIndex((point, j) => point.x <= x && points[j + 1]?.x > x);
	if (i === -1) return undefined;

	const from = points[i];
	const to = points[i + 1];
	const tangents = pointTangents(points);
	const width = to.x - from.x;
	const t = (x - from.x) / width;

	// Cubic Hermite interpolation.
	return (1 + 2 * t) * (1 - t) ** 2 * from.y
		+ t * (1 - t) ** 2 * width * tangents[i]
		+ t ** 2 * (3 - 2 * t) * to.y
		+ t ** 2 * (t - 1) * width * tangents[i + 1];
}
