import { resetAnalytics, updateAnalytics } from "./analytics.js";
import { getContests, getPercentile, getVirtualPerformance } from "./api.js";
import { expireSession } from "./auth.svelte.js";
import { ratingState, submissionState } from "./chart-state.svelte.js";
import { indexContests, participatedContestIds } from "./contest-timeline.js";
import { RequestState } from "./request-state.svelte.js";

// The user whose data is loaded, or null when no profile is open.
export const profile = $state({ handle: null });
export const virtualState = new RequestState();
export const percentileState = new RequestState(); // The data is null for unrated users.
export const contestState = new RequestState(indexContests);

let profileSignal;

export function openProfile(handle) {
	closeProfile();
	profile.handle = handle;

	const { signal, userInfoTask, submissionTask, ratingTask } = updateAnalytics(handle);
	profileSignal = signal;

	const virtualTask = loadVirtual(signal);

	const percentileTask = userInfoTask.then(({ rating }) => (
		rating === undefined ? null : getPercentile(rating, signal)
	));
	track(percentileState, percentileTask, signal);

	// Only wait for the slow virtual ratings if the contests can't be found in the submissions.
	const contestIdSources = [ratingTask, submissionTask.catch(() => virtualTask)];
	const contestTask = Promise.allSettled(contestIdSources)
		.then(() => getContests(loadedContestIds(), signal));
	track(contestState, contestTask, signal);
}

export async function retryVirtual() {
	const signal = profileSignal;
	await loadVirtual(signal);
	if (signal.aborted || virtualState.error) return;

	// Virtual contests without submissions are only known from the virtual ratings.
	const hasNewContest = (virtualState.data ?? [])
		.some(({ contestId }) => !contestState.data?.has(contestId));
	if (hasNewContest) await track(contestState, getContests(loadedContestIds(), signal), signal);
}

// Removes everything belonging to the user.
export function closeProfile() {
	profileSignal = undefined;
	profile.handle = null;
	resetAnalytics();
	virtualState.reset();
	percentileState.reset();
	contestState.reset();
}

async function loadVirtual(signal) {
	await track(virtualState, getVirtualPerformance(signal), signal);
	if (virtualState.error?.status === 401) expireSession();
}

// The contests found in the data that has been loaded so far.
function loadedContestIds() {
	return participatedContestIds(
		ratingState.data ?? [], submissionState.data ?? [], virtualState.data ?? [],
	);
}

// Shows the progress and result of a request in state, unless it is aborted.
async function track(state, promise, signal) {
	state.start();
	try {
		const data = await promise;
		if (!signal.aborted) state.succeed(data);
	} catch (err) {
		if (!signal.aborted) state.fail(err);
	}
}
