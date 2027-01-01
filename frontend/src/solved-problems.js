export const SOLVED_RANGES = [
	{ value: "6m", label: "6m", description: "Last 6 months", months: 6 },
	{ value: "1y", label: "1y", description: "Last year", months: 12 },
	{ value: "all", label: "All", description: "All time" },
];

export function filterSolvedByRange(solved, range, now = Date.now()) {
	if (!range.months) return solved;

	const cutoff = new Date(now);
	const day = cutoff.getUTCDate();
	cutoff.setUTCMonth(cutoff.getUTCMonth() - range.months + 1, 0);
	cutoff.setUTCDate(Math.min(day, cutoff.getUTCDate()));
	return solved.filter((sub) => sub.creationTimeSeconds >= cutoff.getTime() / 1000);
}

export function solvedByRating(solved, rating) {
	return newestFirst(solved.filter((sub) => sub.problem.rating === rating));
}

export function solvedByTag(solved, tag, topTags) {
	return newestFirst(solved.filter(({ problem }) =>
		topTags ? problem.tags.some((tag) => !topTags.includes(tag)) : problem.tags.includes(tag),
	));
}

function newestFirst(matches) {
	return matches.sort((a, b) => b.creationTimeSeconds - a.creationTimeSeconds);
}
