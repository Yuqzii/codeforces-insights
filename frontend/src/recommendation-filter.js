// The problem fetcher excludes problems with tags beginning with "*".
export function excludeSpecialContests(solved, submissions) {
	const specialContestIds = new Set();
	const hasSpecialTag = sub => sub.problem.tags.some(tag => tag.startsWith("*"));

	// Even an unsuccessful submission can identify a special contest.
	for (const sub of submissions) {
		if (!hasSpecialTag(sub)) continue;
		if (Number.isInteger(sub.contestId))
			specialContestIds.add(sub.contestId);
		if (Number.isInteger(sub.problem.contestId))
			specialContestIds.add(sub.problem.contestId);
	}

	return solved.filter(sub => !hasSpecialTag(sub) &&
		!specialContestIds.has(sub.contestId) &&
		!specialContestIds.has(sub.problem.contestId));
}
