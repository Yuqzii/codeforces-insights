import { updateAnalytics } from "./analytics.js";
import { search } from "./search-state.svelte.js";

let controller = new AbortController();

export function searchFromURL(onReveal) {
	const handle = new URLSearchParams(window.location.search).get("handle");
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
	analyzeUser(handle);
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

function analyzeUser(handle) {
	controller.abort();
	controller = new AbortController();

	updateAnalytics(handle, controller.signal);
}
