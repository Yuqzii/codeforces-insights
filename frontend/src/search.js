import { updateAnalytics } from "./analytics.js";
import { search } from "./search-state.svelte.js";

const navInput = document.getElementById("handle-input-nav");
navInput.style.display = "block";

let controller = new AbortController();

export function listenForSearch(onReveal) {
	navInput.addEventListener("change", () => searchUser(navInput.value));

	const handle = new URLSearchParams(window.location.search).get("handle");
	if (handle) searchUser(handle, onReveal);
}

export function searchUser(input, onReveal) {
	const handle = input.trim();
	if (!handle) return;

	search.handle = handle;
	navInput.value = handle;

	onReveal?.();

	updateHandleInURL(handle);
	analyzeUser(handle);
}

// Shows the nav input only while the hero input is scrolled out of view.
export function toggleNavInput(heroInput) {
	const observer = new IntersectionObserver(entries => {
		entries.forEach(entry => {
			navInput.classList.toggle("hidden", entry.isIntersecting);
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
