import { getRecommendedProblems } from "./api";
import { getRatingColor } from "./charts";
import { showError } from "./error";
import { mount, unmount } from "svelte";
import ProblemContainer from "./components/ProblemContainer.svelte";

const PROBLEM_COUNT = 6;
const CONTEST_LOOKBACK = 5;
let solvedSubs;

export const problemContainerRoot = document.getElementById("problem-container-root");

// Rating slider update logic
const MIN_RATING = 800;
const rangeSlider = document.getElementById("range-slider");
const rangeInputs = document.querySelectorAll(".range-input input");
const rangeTexts = document.querySelectorAll("#rating-range>input");

const STALE_OPACITY = 0.2;
const INPUT_WAIT = 300; // Time in ms.
let inputTimer;
let controller = new AbortController();

let problemContainer;

updateRatingRange(false, rangeInputs[0].value, rangeInputs[1].value);

rangeInputs.forEach(input => {
	input.addEventListener("input", e => {
		const rangeMin = rangeInputs[0].value;
		const rangeMax = rangeInputs[1].value;
		const isMin = e.target.dataset.rangeType === "min";

		updateRatingRange(isMin, rangeMin, rangeMax);

		clearTimeout(inputTimer);
		inputTimer = setTimeout(recommendProblems, INPUT_WAIT, solvedSubs);
	});
});

rangeTexts.forEach(input => {
	input.addEventListener("change", e => {
		const rangeMin = rangeTexts[0].value - MIN_RATING;
		const rangeMax = rangeTexts[1].value - MIN_RATING;
		const isMin = e.target.dataset.rangeType === "min";

		updateRatingRange(isMin, rangeMin, rangeMax);

		recommendProblems(solvedSubs);
	});
});

export function recommendProblems(solved) {
	if (solved === undefined)
		return;

	// Cancel previous requests.
	controller.abort();
	controller = new AbortController();

	solvedSubs = solved;

	setProblemOpacity(STALE_OPACITY);

	const ratingRange = getSelectedRatingRange();
	getRecommendedProblems(PROBLEM_COUNT, ratingRange, CONTEST_LOOKBACK, solved, controller.signal).then(problems => {
		const scrollY = window.scrollY;
		clearProblemContainer();

		// Extract only the problem field, originally has both score and problem.
		problems = problems.map(p => p.problem);

		problemContainer = mount(ProblemContainer, { target: problemContainerRoot, props: { problems: problems } });

		window.scrollTo({ top: scrollY, behavior: "instant" });
	}).catch(err => {
		if (err.name === "AbortError") return;
		showError(err, problemContainerRoot);
	});
}

export function setRatingRange(min, max) {
	updateRatingRange(false, min - MIN_RATING, max - MIN_RATING);
}

export function markProblemsStale() {
	setProblemOpacity(STALE_OPACITY);
}

export function clearProblemContainer() {
	unmount(problemContainer);
}

function updateRatingRange(isMin, rangeMin, rangeMax) {
	rangeMin = clampRating(rangeMin);
	rangeMax = clampRating(rangeMax);

	if (rangeMax < rangeMin) {
		if (isMin)
			rangeMin = rangeMax;
		else
			rangeMax = rangeMin;
	}

	rangeTexts[0].value = rangeMin + MIN_RATING;
	rangeTexts[1].value = rangeMax + MIN_RATING;

	rangeInputs[0].value = rangeMin;
	rangeInputs[1].value = rangeMax;

	// Update visual slider
	rangeSlider.style.setProperty("--left-pos",
		(rangeMin / rangeInputs[0].max) * 100 + '%');
	rangeSlider.style.setProperty("--right-pos",
		((rangeInputs[0].max - rangeMax) / rangeInputs[0].max) * 100 + '%');

	// Update number input colors
	rangeTexts[0].style.color = getRatingColor(rangeMin + MIN_RATING);
	rangeTexts[1].style.color = getRatingColor(rangeMax + MIN_RATING);
}

function clampRating(rating) {
	rating = Math.max(rating, 0);
	rating = Math.min(rating, rangeInputs[0].max);
	return rating;
}

function setProblemOpacity(opacity) {
	for (let i = 0; i < problemContainerRoot.children.length; i++) {
		const child = problemContainerRoot.children[i];
		child.style.opacity = opacity;
	}
}

function getSelectedRatingRange() {
	return {
		min: parseInt(rangeInputs[0].value) + MIN_RATING,
		max: parseInt(rangeInputs[1].value) + MIN_RATING,
	};
}
