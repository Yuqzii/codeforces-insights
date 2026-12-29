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

	const SCROLL_POSITION_KEY = "scroll-position";
	const RESTORE_TIMEOUT = 5000;

	let main;

	function saveScrollPosition() {
		try {
			sessionStorage.setItem(SCROLL_POSITION_KEY, window.scrollY);
		} catch {
			// Scroll restoration is unavailable when storage is blocked.
		}
	}

	function takeScrollPosition() {
		try {
			const value = sessionStorage.getItem(SCROLL_POSITION_KEY);
			sessionStorage.removeItem(SCROLL_POSITION_KEY);
			if (value === null) return null;
			return Number(value);
		} catch {
			return null;
		}
	}

	async function restoreScrollPosition(scrollY) {
		const controller = new AbortController();
		for (const eventName of ["wheel", "touchstart", "keydown", "pointerdown"]) {
			window.addEventListener(eventName, () => controller.abort(), {
				once: true,
				passive: true,
				signal: controller.signal,
			});
		}

		const deadline = performance.now() + RESTORE_TIMEOUT;
		try {
			while (!controller.signal.aborted && performance.now() < deadline) {
				window.scrollTo({ top: scrollY, behavior: "instant" });
				if (Math.abs(window.scrollY - scrollY) < 1) return;
				await new Promise(resolve => requestAnimationFrame(resolve));
			}
		} finally {
			controller.abort();
		}
	}

	async function reveal(scrollToMain = true, scrollY = null) {
		search.revealed = true;
		await tick(); // Wait until <main> is on page.
		if (scrollToMain) {
			main.scrollIntoView({ behavior: "smooth" });
			return;
		}
		if (scrollY !== null) restoreScrollPosition(scrollY);
	}

	onMount(() => {
		readLoginResult();
		loadSession();
		const isReload = performance.getEntriesByType("navigation")[0].type === "reload";
		const scrollY = isReload ? takeScrollPosition() : null;
		searchFromURL(() => reveal(!isReload, scrollY));
	});
</script>

<svelte:window onpagehide={saveScrollPosition} />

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
