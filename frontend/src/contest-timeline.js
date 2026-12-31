const GYM_START_ID = 100000;

export const STATUS_LABELS = {
	solved: "solved in contest",
	upsolved: "upsolved",
	attempted: "attempted",
	none: "not attempted",
};

// @param scope "all", "official" or "virtual".
export function isInScope(contest, scope) {
	if (scope === "all") return true;
	return contest.isVirtual === (scope === "virtual");
}

// Whether there is anything to show for the contest on the rating chart.
export function isPlotted(contest) {
	return contest.rating !== undefined || contest.performance !== undefined;
}

function isPublicVirtual(sub) {
	return sub.author.participantType === "VIRTUAL" && sub.contestId < GYM_START_ID;
}

// The IDs of all contests the user has participated in, both officially and virtually.
export function participatedContestIds(ratings, submissions, virtual) {
	const officialIds = ratings.map(rating => rating.contestId);
	const virtualSubmissionIds = submissions.filter(isPublicVirtual).map(sub => sub.contestId);
	const virtualResultIds = virtual.map(result => result.contestId);

	const ids = new Set([...officialIds, ...virtualSubmissionIds, ...virtualResultIds]);
	return [...ids];
}

export function indexContests(contests) {
	return new Map(contests.map(contest => [contest.id, contest]));
}

function groupByContest(submissions) {
	const groups = new Map();
	submissions.forEach(sub => {
		if (!groups.has(sub.contestId)) groups.set(sub.contestId, []);
		groups.get(sub.contestId).push(sub);
	});
	return groups;
}

// The result of every official contest, without its problems.
function officialContests(ratings, performance, virtual) {
	const performanceByTime = new Map(performance.map(p => [p.timestamp, p.rating]));
	const virtualByContest = new Map(virtual
		.filter(result => !result.isVirtual)
		.map(result => [result.contestId, result]));

	return ratings.map((rating, i) => {
		const time = rating.ratingUpdateTimeSeconds;
		const virtualResult = virtualByContest.get(rating.contestId);
		return {
			contestId: rating.contestId,
			isVirtual: false,
			time: time * 1000,
			name: rating.contestName,
			rank: rating.rank,
			performance: performanceByTime.get(time) ?? virtualResult?.performance,
			rating: rating.newRating,
			// The first contest has no earlier rating to compare with.
			ratingDelta: i === 0 ? undefined : rating.newRating - rating.oldRating,
			virtualRating: virtualResult?.virtualRating,
			virtualDelta: virtualResult?.ratingDelta,
		};
	});
}

// The result of every virtual contest, without its problems. The backend can't calculate
// a rating for all of them, so the rest are found from their submissions.
function virtualContests(virtual, submissions, details) {
	const resultByContest = new Map(virtual
		.filter(result => result.isVirtual)
		.map(result => [result.contestId, result]));
	const startByContest = new Map(submissions
		.filter(sub => isPublicVirtual(sub) && details.has(sub.contestId))
		.map(sub => [sub.contestId, sub.author.startTimeSeconds]));

	const contestIds = new Set([...startByContest.keys(), ...resultByContest.keys()]);
	return [...contestIds].map(contestId => {
		const result = resultByContest.get(contestId);
		const time = result?.timestamp ?? startByContest.get(contestId);
		return {
			contestId,
			isVirtual: true,
			time: time * 1000,
			name: details.get(contestId)?.name ?? `Contest ${contestId}`,
			rank: result?.rank,
			performance: result?.performance,
			virtualRating: result?.virtualRating,
			virtualDelta: result?.ratingDelta,
		};
	});
}

// @param submissions The user's submissions to the problem, in this or a parallel contest.
function problemStatus(submissions, { contestId, isVirtual, time }) {
	const participantType = isVirtual ? "VIRTUAL" : "CONTESTANT";
	// Submissions made before a virtual session started don't belong to it or its upsolves.
	const relevant = isVirtual
		? submissions.filter(sub => sub.creationTimeSeconds * 1000 >= time)
		: submissions;
	const accepted = relevant.filter(sub => sub.verdict === "OK");
	const isSolvedInContest = accepted.some(sub => (
		sub.contestId === contestId && sub.author.participantType === participantType
	));

	if (isSolvedInContest) return "solved";
	if (accepted.length > 0) return "upsolved";
	if (relevant.length > 0) return "attempted";
	return "none";
}

function contestProblems(contest, details, submissionsByContest) {
	const submissions = submissionsByContest.get(contest.contestId) ?? [];
	const parallelSubmissions = (details?.parallel ?? [])
		.flatMap(id => submissionsByContest.get(id) ?? []);

	// The backend might not know about all problems, so the submitted ones are added too.
	const problems = new Map();
	for (const problem of details?.problems ?? []) problems.set(problem.index, problem);
	for (const { problem } of submissions) problems.set(problem.index, problem);

	// Divisions share problems, but with different contest IDs and indices, so the parallel
	// contests are matched by name.
	function submissionsTo({ index, name }) {
		const own = submissions.filter(sub => sub.problem.index === index);
		if (!name) return own;
		const parallel = parallelSubmissions.filter(sub => sub.problem.name === name);
		return [...own, ...parallel];
	}

	const byIndex = (a, b) => a.index.localeCompare(b.index, "en", { numeric: true });
	return [...problems.values()].sort(byIndex).map(problem => ({
		index: problem.index,
		status: problemStatus(submissionsTo(problem), contest),
	}));
}

// Combines everything known about the user's contests, in chronological order.
// The fields rating, performance and virtualRating are undefined when they are not known.
export function buildTimeline({ ratings, performance, virtual, submissions, details }) {
	const submissionsByContest = groupByContest(submissions);
	const contests = [
		...officialContests(ratings, performance, virtual),
		...virtualContests(virtual, submissions, details),
	];

	return contests
		.sort((a, b) => a.time - b.time)
		.map(contest => ({
			...contest,
			// The same contest can be done both officially and virtually.
			id: `${contest.contestId}${contest.isVirtual ? "v" : ""}`,
			problems: contestProblems(
				contest, details.get(contest.contestId), submissionsByContest,
			),
		}));
}

// The official contest where the virtual rating splits off from the official, or undefined if
// the user was unrated before their first virtual contest.
export function findBranchPoint(contests, virtual) {
	if (virtual.length === 0) return undefined;

	const [first] = virtual;
	const lastRated = contests.findLast(contest => (
		contest.rating !== undefined && contest.time <= first.timestamp * 1000
	));
	if (!lastRated) return undefined;
	return { time: lastRated.time, rating: first.virtualRating - first.ratingDelta };
}

// What the rating cards show for a contest, or the latest of each if no contest is given.
export function ratingsAt(contests, contest) {
	const until = contest ? contests.slice(0, contests.indexOf(contest) + 1) : contests;
	const official = until.findLast(c => c.rating !== undefined);
	const virtual = until.findLast(c => c.virtualRating !== undefined);

	// A virtual contest leaves the official rating unchanged.
	const isOfficialUnchanged = contest?.isVirtual && official;
	const hasVirtualDelta = !contest || contest === virtual;

	return {
		official: {
			value: official?.rating,
			delta: isOfficialUnchanged ? 0 : official?.ratingDelta,
		},
		virtual: {
			value: virtual?.virtualRating,
			delta: hasVirtualDelta ? virtual?.virtualDelta : undefined,
		},
	};
}
