import { RequestState } from "./request-state.svelte.js";

export const ANIM_DURATION = 750; // Time in ms.

function filterSolved(submissions) {
	const solved = [];
	submissions.forEach(sub => {
		if (sub.verdict === "OK") {
			sub.problemId = sub.contestId + sub.problem.index;
			solved.push(sub);
		}
	});

	solved.sort((a, b) => a.problemId.localeCompare(b.problemId));
	const uniqueSolved = [];
	solved.forEach(sub => {
		if (uniqueSolved.length === 0 || sub.problemId !== uniqueSolved.at(-1).problemId) {
			uniqueSolved.push(sub);
		}
	});

	uniqueSolved.sort((a, b) => a.creationTimeSeconds - b.creationTimeSeconds);
	return uniqueSolved;
}

class SolvedStatsState extends RequestState {
	succeed(submissions) {
		super.succeed(filterSolved(submissions));
	}
}

class PerformanceState extends RequestState {
	succeed(performance) {
		const sorted = [...performance].sort((a, b) => a.timestamp - b.timestamp);
		super.succeed(sorted);
	}
}

export function toPerformanceRequest(ratings) {
	return ratings.map(rating => ({
		contestId: rating.contestId,
		oldRating: rating.oldRating,
		rank: rating.rank,
		ratingUpdateTimeSeconds: rating.ratingUpdateTimeSeconds,
	}));
}

export const solvedStats = new SolvedStatsState();
export const ratingState = new RequestState();
export const performanceState = new PerformanceState();

class ChartColors {
	current = $state.raw({});
}

export const chartColors = new ChartColors();

export const ratingRanges = [
	{ min: 0, max: 1199, color: "#ccccccff", label: "Newbie" },
	{ min: 1200, max: 1399, color: "#77ff77ff", label: "Pupil" },
	{ min: 1400, max: 1599, color: "#77ddbbff", label: "Specialist" },
	{ min: 1600, max: 1899, color: "#aaaaffff", label: "Expert" },
	{ min: 1900, max: 2099, color: "#ff88ffff", label: "Canditate Master" },
	{ min: 2100, max: 2299, color: "#ffcc88ff", label: "Master" },
	{ min: 2300, max: 2399, color: "#ffbb55ff", label: "International Master" },
	{ min: 2400, max: 2599, color: "#ff7777ff", label: "Grandmaster" },
	{ min: 2600, max: 2999, color: "#ff3333ff", label: "International Grandmaster" },
	{ min: 3000, max: 10000, color: "#aa0000ff", label: "Legendary Grandmaster" }
];

export function getRatingColor(rating) {
	return ratingRanges.find(range => rating >= range.min && rating <= range.max)?.color || "#ffffff";
}

export function getColors() {
	const style = window.getComputedStyle(document.documentElement);

	chartColors.current = {
		fg: style.getPropertyValue("--fg"),
		border: style.getPropertyValue("--border"),
		bg2: style.getPropertyValue("--bg2"),
		red: style.getPropertyValue("--red"),
		orange: style.getPropertyValue("--orange"),
		green: style.getPropertyValue("--green"),
		yellow: style.getPropertyValue("--yellow"),
		blue: style.getPropertyValue("--blue"),
		purple: style.getPropertyValue("--purple"),
		aqua: style.getPropertyValue("--aqua"),
	};
}
