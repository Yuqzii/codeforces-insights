<script>
	import { tick, onMount } from "svelte";
	import { route } from "../state/route.svelte.js";
	import { search } from "../state/search-state.svelte.js";
	import { searchFromURL, searchUser } from "../search.js";
	import AnalyticsSection from "./AnalyticsSection.svelte";
	import ContestsSection from "./ContestsSection.svelte";
	import PracticeSection from "./PracticeSection.svelte";
	import NavBar from "./NavBar.svelte";
	import Hero from "./Hero.svelte";
	import Footer from "./Footer.svelte";

	const SECTIONS = [
		{ id: "analytics-section", label: "Analytics" },
		{ id: "contests-section", label: "Contests" },
		{ id: "practice-section", label: "Practice" },
	];

	let main;

	async function reveal(scrollToMain = true) {
		search.revealed = true;
		await tick(); // Wait until <main> is on page.
		if (scrollToMain) main?.scrollIntoView({ behavior: "smooth" });
	}

	onMount(() => {
		searchFromURL(() => reveal(!route.isReload));
		// The results must not be on the page before the next visit has started its own search.
		return () => (search.revealed = false);
	});
</script>

<svelte:head>
	<title>Codeforces Insights</title>
</svelte:head>

<NavBar onSearch={(handle) => searchUser(handle)} sections={search.revealed ? SECTIONS : []} />
<Hero onSearch={(handle) => searchUser(handle, reveal)} />

{#if search.revealed}
	<main bind:this={main}>
		<AnalyticsSection />
		<ContestsSection />
		<PracticeSection />
	</main>
	<Footer />
{/if}
