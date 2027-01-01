import { updateAnalytics } from "./analytics.js";
import { getContests } from "./api.js";
import { contestState } from "./state/chart-state.svelte.js";
import { track } from "./state/request-state.svelte.js";
import { search } from "./state/search-state.svelte.js";

export function searchFromURL(onReveal) {
	const handle = new URLSearchParams(window.location.search).get("handle");
	search.handle = "";
	if (handle) searchUser(handle, onReveal);
}

// Removes the parameter from the URL, so it is not there after a reload.
export function takeURLParam(key) {
	const url = new URL(window.location.href);
	const val = url.searchParams.get(key);
	if (val === null) return null;

	url.searchParams.delete(key);
	window.history.replaceState(null, "", url.toString());
	return val;
}

export function searchUser(input, onReveal) {
	const handle = input.trim();
	if (!handle) return;

	search.handle = handle;

	onReveal?.();

	updateHandleInURL(handle);
	const { ratingTask, signal } = updateAnalytics(handle);
	contestState.reset();
	const contestTask = ratingTask.catch(() => []).then((ratings) => (
		ratings.length ? getContests(ratings.map(({ contestId }) => contestId), signal) : []
	));
	track(contestState, contestTask, signal);
}

// Shows the nav input only while the hero input is scrolled out of view.
export function toggleNavInput(heroInput) {
	const observer = new IntersectionObserver(entries => {
		entries.forEach(entry => {
			search.navInputHidden = entry.isIntersecting;
		});
	}, {
		threshold: 0.9
	});

	observer.observe(heroInput);
	return () => observer.disconnect();
}

function updateHandleInURL(handle) {
	const url = new URL(window.location.href);
	url.searchParams.set("handle", handle);
	window.history.replaceState(null, "", url.toString());
}
