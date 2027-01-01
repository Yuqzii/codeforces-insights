import { indexContests } from "../contest-timeline.js";
import { RequestState } from "./request-state.svelte.js";

export const ANIM_DURATION = 750; // Time in ms.

// Keeps one accepted submission for each problem, in chronological order.
function filterSolved(submissions) {
	const solvedByProblem = {};
	for (const sub of submissions) {
		if (sub.verdict !== "OK") continue;
		const problemId = `${sub.contestId}${sub.problem.index}`;
		solvedByProblem[problemId] ??= sub; // Keeps the first one found.
	}

	return Object.values(solvedByProblem)
		.sort((a, b) => a.creationTimeSeconds - b.creationTimeSeconds);
}

function sortPerformance(performance) {
	return [...performance].sort((a, b) => a.timestamp - b.timestamp);
}

export function toPerformanceRequest(ratings) {
	return ratings.map(rating => ({
		contestId: rating.contestId,
		oldRating: rating.oldRating,
		rank: rating.rank,
		ratingUpdateTimeSeconds: rating.ratingUpdateTimeSeconds,
	}));
}

export const submissionState = new RequestState();
export const solvedStats = new RequestState(filterSolved);
export const ratingState = new RequestState();
export const performanceState = new RequestState(sortPerformance);
export const contestState = new RequestState(indexContests);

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
		bgDark: style.getPropertyValue("--bg-dark"),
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
