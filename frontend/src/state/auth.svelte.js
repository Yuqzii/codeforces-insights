import { getSession, logout } from "../api.js";
import { RequestState } from "./request-state.svelte.js";
import { takeURLParam } from "../search.js";

// The data is null when the user is not logged in.
export const session = new RequestState();
export const login = $state({ failed: false, expired: false });

export function loadSession() {
	session.start();
	getSession()
		.then(data => {
			// Losing a session that was loaded means it expired.
			if (data) login.expired = false;
			else if (session.data) login.expired = true;
			session.succeed(data);
		})
		.catch(err => session.fail(err));
}

export async function logOut() {
	await logout();
	session.reset();
	login.expired = false;
}

// For when the backend no longer accepts the session.
export function expireSession() {
	session.reset();
	login.expired = true;
}

// The backend redirects here with login=failed if the user could not be logged in.
export function readLoginResult() {
	login.failed = takeURLParam("login") === "failed";
}
