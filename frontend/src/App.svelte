<script>
	import { tick, onMount } from "svelte";
	import { search } from "./search-state.svelte.js";
	import { searchFromURL, searchUser } from "./search.js";
	import AnalyticsSection from "./components/AnalyticsSection.svelte";
	import PracticeSection from "./components/PracticeSection.svelte";
	import NavBar from "./components/NavBar.svelte";
	import Hero from "./components/Hero.svelte";
	import Footer from "./components/Footer.svelte";

	let main;

	async function reveal() {
		search.revealed = true;
		await tick(); // Wait until <main> is on page.
		main.scrollIntoView({ behavior: "smooth" });
	}

	onMount(() => searchFromURL(reveal));
</script>

<NavBar onSearch={(handle) => searchUser(handle)} />
<Hero onSearch={(handle) => searchUser(handle, reveal)} />

{#if search.revealed}
	<main bind:this={main}>
		<AnalyticsSection />
		<PracticeSection />
	</main>
	<Footer />
{/if}
