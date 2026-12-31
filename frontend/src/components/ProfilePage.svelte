<script>
	import { onMount, untrack } from "svelte";
	import Error from "./Error.svelte";
	import NavBar from "./NavBar.svelte";
	import Profile from "./Profile.svelte";
	import { LOGIN_URL } from "../api.js";
	import { login, session } from "../state/auth.svelte.js";
	import { closeProfile, openProfile, profile } from "../state/profile.svelte.js";
	import { search } from "../state/search-state.svelte.js";

	const SECTIONS = [
		{ id: "overview-section", label: "Overview" },
		{ id: "contests-section", label: "Contests" },
		{ id: "solved-section", label: "Solved" },
		{ id: "practice-section", label: "Practice" },
	];

	const { onSearch } = $props();

	const handle = $derived(session.data?.handle);
	const profileOpen = $derived(handle && profile.handle === handle);

	onMount(() => {
		search.handle = "";
		// There is no hero input to take its place.
		search.navInputHidden = false;
		return () => (search.navInputHidden = true);
	});

	$effect(() => {
		if (!handle) return;
		untrack(() => openProfile(handle));
		return closeProfile;
	});
</script>

<svelte:head>
	<title>{handle ? `${handle} - ` : ""}Codeforces Insights</title>
</svelte:head>

<div class="profile">
	<NavBar {onSearch} sections={profileOpen ? SECTIONS : []} />
	{#if handle}
		<!-- Until the profile is open, the loaded data can belong to someone else. -->
		{#if profileOpen}
			<Profile {handle} />
		{/if}
	{:else}
		<main class="message">
			{#if session.error}
				<Error title="Couldn't check if you are logged in" error={session.error} />
			{:else if session.loading === false}
				<div class="card depth-2">
					<h1>{login.expired ? "Your session has expired" : "You are not logged in"}</h1>
					<p>Log in with Codeforces to see your virtual contests and virtual rating.</p>
					<a href={LOGIN_URL} class="depth-1 depth1-interactive">Log in</a>
				</div>
			{:else}
				<div class="loading"><div class="loader"></div></div>
			{/if}
		</main>
	{/if}
</div>

<style>
	/* The practice section is shared with the public page, so it keeps its own styles. */
	.profile,
	.profile :global(*:not(#practice-section, #practice-section *)) {
		box-sizing: border-box;
	}

	.message {
		display: grid;
		place-items: center;
		min-height: 100vh;
		min-height: 100svh;
		padding: var(--nav-height) 1rem 1rem;
	}

	.message .card {
		align-items: center;
		max-width: 32rem;
		padding: 2rem;
		opacity: 1;
		text-align: center;
	}

	h1,
	p {
		margin: 0;
	}

	p {
		line-height: 1.6;
	}

	a {
		display: flex;
		align-items: center;
		min-height: 44px;
		padding: 0.6em 1.5em;
		border-radius: 0.5em;
		text-decoration: none;
		color: var(--fg);
	}

	.loading {
		position: relative;
		width: 10rem;
		height: 10rem;
	}

	.loading .loader {
		background-color: transparent;
	}

	@media (max-width: 600px) {
		.profile {
			--nav-height: var(--mobile-nav-height);
		}

		.profile :global(:is(button, .login, input:not([type="range"])):not(#practice-section *)) {
			min-width: 44px;
			min-height: 44px;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.profile :global(*) {
			animation-delay: 0s !important;
			animation-duration: 1ms !important;
			transition-duration: 0s !important;
		}

		.profile :global(:is(.loader, .loader-small)::after) {
			animation-duration: 3s !important;
		}
	}
</style>
