<script>
	import { tick, onMount } from "svelte";
	import { loadSession, readLoginResult } from "./auth.svelte.js";
	import { search } from "./search-state.svelte.js";
	import { searchFromURL, searchUser } from "./search.js";
	import AnalyticsSection from "./components/AnalyticsSection.svelte";
	import PracticeSection from "./components/PracticeSection.svelte";
	import NavBar from "./components/NavBar.svelte";
	import Hero from "./components/Hero.svelte";
	import Footer from "./components/Footer.svelte";

	let main;

	async function reveal(scrollToMain = true) {
		search.revealed = true;
		await tick(); // Wait until <main> is on page.
		if (scrollToMain) main.scrollIntoView({ behavior: "smooth" });
	}

	onMount(() => {
		readLoginResult();
		loadSession();
		const isReload = performance.getEntriesByType("navigation")[0].type === "reload";
		searchFromURL(() => reveal(!isReload));
	});
</script>

<NavBar
	onSearch={(handle) => searchUser(handle)}
	onProfile={(handle) => searchUser(handle, reveal)}
/>
<Hero onSearch={(handle) => searchUser(handle, reveal)} />

{#if search.revealed}
	<main bind:this={main}>
		<AnalyticsSection />
		<PracticeSection />
	</main>
	<Footer />
{/if}
