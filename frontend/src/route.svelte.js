export const HOME_PATH = "/";
export const PROFILE_PATH = "/profile";

export const route = $state({ path: currentPath() });

function currentPath() {
	return window.location.pathname.replace(/\/+$/, "") || HOME_PATH;
}

// Shows the page belonging to the current URL.
export function syncRoute() {
	route.path = currentPath();
}

export function navigate(url) {
	window.history.pushState(null, "", url);
	syncRoute();
	window.scrollTo({ top: 0, behavior: "instant" });
}
