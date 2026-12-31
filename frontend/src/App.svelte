<script>
	import { onMount } from "svelte";
	import { loadSession, readLoginResult } from "./state/auth.svelte.js";
	import { HOME_PATH, PROFILE_PATH, navigate, route, syncRoute } from "./state/route.svelte.js";
	import HomePage from "./components/HomePage.svelte";
	import ProfilePage from "./components/ProfilePage.svelte";

	const isProfile = $derived(route.path === PROFILE_PATH);

	function openStats(input) {
		const handle = input.trim();
		if (handle) navigate(`${HOME_PATH}?${new URLSearchParams({ handle })}`);
	}

	// The user might have logged out or switched account in another tab.
	function checkSession() {
		if (isProfile && document.visibilityState === "visible") loadSession();
	}

	onMount(() => {
		readLoginResult();
		loadSession();
	});
</script>

<svelte:window onpopstate={syncRoute} />
<svelte:document onvisibilitychange={checkSession} />

{#if isProfile}
	<ProfilePage onSearch={openStats} />
{:else}
	<HomePage />
{/if}
