<script>
	import Dropdown from "./Dropdown.svelte";
	import { LOGIN_URL } from "../api.js";
	import { session, login, logOut } from "../auth.svelte.js";

	const { onProfile } = $props();

	let logoutFailed = $state(false);

	const items = $derived([
		{ label: "My profile", onSelect: () => onProfile(session.data.handle) },
		{
			label: logoutFailed ? "Couldn't log out, retry" : "Log out",
			failed: logoutFailed,
			onSelect: endSession,
		},
	]);

	async function endSession() {
		try {
			await logOut();
			logoutFailed = false;
		} catch (err) {
			console.error("Logout failed:", err);
			logoutFailed = true;
			return false; // Keep the menu open to show the error.
		}
	}
</script>

{#if session.data}
	<div class="login-menu">
		<Dropdown name="Account" label={session.data.handle} {items} />
	</div>
{:else if session.loading === false && !session.error}
	<a
		href={LOGIN_URL}
		class="depth-1 depth1-interactive"
		class:failed={login.failed}
	>
		{#if login.failed}
			<span>Login failed,</span> retry
		{:else}
			Log in
		{/if}
	</a>
{/if}

<style>
	.login-menu {
		max-width: 9em;
	}

	a {
		display: block;
		padding: 0.6em 1.2em;
		border-radius: 0.5em;
		white-space: nowrap;
		text-decoration: none;
		color: var(--fg);
	}

	a.failed {
		color: var(--red);
	}

	@media (max-width: 600px) {
		.login-menu {
			max-width: 30vw;
		}

		a {
			padding: 0.6em 0.8em;
		}

		/* Only "Retry" fits beside the search box. */
		a span {
			display: none;
		}

		a.failed::first-letter {
			text-transform: uppercase;
		}
	}
</style>
