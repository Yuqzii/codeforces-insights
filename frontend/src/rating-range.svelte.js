import { getRecommendedProblems } from "./api";
import { mount, unmount } from "svelte";
import { showError } from "./error.js";
import ProblemContainer from "./components/ProblemContainer.svelte";
import RatingSlider from "./components/RatingSlider.svelte";

export const MIN_RATING = 800;
export const MAX_RATING = 3500;

export const ratingRange = $state({ min: 1200, max: 1400 });

export const problemContainerRoot = document.getElementById("problem-container-root");

const PROBLEM_COUNT = 6;
const CONTEST_LOOKBACK = 5;
const STALE_OPACITY = 0.2;
let solvedSubs;

let controller = new AbortController();

let problemContainer;

const ratingRangeRoot = document.getElementById("rating-range-root");
mount(RatingSlider, { target: ratingRangeRoot, props: { onChange: () => recommendProblems(solvedSubs) } });

export function setMinRating(rating) {
	ratingRange.min = Math.min(Math.max(MIN_RATING, rating), ratingRange.max);
}

export function setMaxRating(rating) {
	ratingRange.max = Math.max(Math.min(MAX_RATING, rating), ratingRange.min);
}

export function recommendProblems(solved) {
	if (solved === undefined)
		return;

	controller.abort();
	controller = new AbortController();

	solvedSubs = solved;

	markProblemsStale();
	getRecommendedProblems(PROBLEM_COUNT, ratingRange, CONTEST_LOOKBACK, solved, controller.signal)
		.then(problems => {
			const scrollY = window.scrollY;
			clearProblemContainer();
			setProblemOpacity(1);

			// Extract only the problem field, originally has both score and problem.
			problems = problems.map(p => p.problem);

			problemContainer = mount(ProblemContainer,
				{ target: problemContainerRoot, props: { problems: problems } }
			);

			window.scrollTo({ top: scrollY, behavior: "instant" });
		}).catch(err => {
			if (err.name === "AbortError") return;
			showError(err, problemContainerRoot);
		});
}

export function markProblemsStale() {
	setProblemOpacity(STALE_OPACITY);
}

export function clearProblemContainer() {
	unmount(problemContainer);
}

function setProblemOpacity(opacity) {
	problemContainerRoot.style.opacity = opacity;
}
