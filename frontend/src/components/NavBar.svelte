<script>
	import { MediaQuery } from "svelte/reactivity";
	import Dropdown from "./Dropdown.svelte";
	import LoginMenu from "./LoginMenu.svelte";
	import Logo from "./Logo.svelte";
	import { getColors } from "../state/chart-state.svelte.js";
	import { HOME_PATH, navigate, route } from "../state/route.svelte.js";
	import { search } from "../state/search-state.svelte.js";

	const DEFAULT_THEME = "theme-catppuccin";
	const THEMES = [
		{ value: "theme-catppuccin", label: "Catppuccin Mocha" },
		{ value: "theme-gruvbox", label: "Gruvbox" },
		{ value: "theme-high-contrast", label: "High Contrast" },
	];

	// Scroll distance in px before the background is shown. It must be there before
	// the profile cards reach the buttons.
	const SCROLL_THRESHOLD = 13;

	const { onSearch, sections } = $props();
	const phone = new MediaQuery("(max-width: 600px)");

	let scrollY = $state(0);
	let theme = $state(loadTheme());

	const themeItems = $derived(THEMES.map((t) => ({
		label: t.label,
		selected: t.value === theme,
		onSelect: () => {
			theme = t.value;
		},
	})));

	const sectionItems = $derived(sections.map(({ id, label }) => ({
		label,
		onSelect: () => {
			const target = document.getElementById(id);
			if (!target) return;

			target.scrollIntoView({
				behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "auto",
			});
			if (!target.hasAttribute("tabindex")) target.tabIndex = -1;
			target.focus({ preventScroll: true });
		},
	})));

	function loadTheme() {
		let saved;
		try {
			saved = localStorage.getItem("theme");
		} catch {
			return DEFAULT_THEME; // Storage blocked; persistence is best effort.
		}
		if (THEMES.some((t) => t.value === saved)) return saved;
		return DEFAULT_THEME;
	}

	function goHome(e) {
		// Let the browser open new tabs and windows.
		if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
		e.preventDefault();

		if (route.path === HOME_PATH) window.scrollTo({ top: 0, behavior: "smooth" });
		else navigate(HOME_PATH);
	}

	$effect(() => {
		const root = document.documentElement;
		for (const t of THEMES) root.classList.remove(t.value);
		root.classList.add(theme);
		try {
			localStorage.setItem("theme", theme);
		} catch {
			// Storage blocked; persistence is best effort.
		}
		getColors();
	});
</script>

<svelte:window bind:scrollY />

<div class="nav-bar" class:scrolled={scrollY > SCROLL_THRESHOLD}>
	<div>
		<div class="nav-left">
			<a
				href={HOME_PATH}
				class="home depth-1 depth1-interactive"
				class:hidden={search.navInputHidden}
				aria-label="Main page"
				title="Main page"
				onclick={goHome}
			>
				<Logo />
			</a>
			<input
				type="text"
				class="handle-input-nav depth-1 depth1-interactive"
				class:hidden={search.navInputHidden}
				placeholder="Enter Username"
				aria-label="Codeforces username input"
				bind:value={search.handle}
				onchange={() => onSearch(search.handle)}
			/>
		</div>
		<nav class:unrevealed={!search.revealed}>
			<a href="#analytics-section">Analytics</a>
			<a href="#practice-section">Practice</a>
		</nav>
		<div class="nav-right">
			{#if phone.current && sectionItems.length}
				<div class="section-select">
					<Dropdown name="Sections" items={sectionItems}>
						{#snippet icon()}
							<svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
								<path
									d="M4 6h1m4 0h11M4 12h1m4 0h11M4 18h1m4 0h11"
									fill="none"
									stroke="currentColor"
									stroke-width="2"
									stroke-linecap="round"
								/>
							</svg>
						{/snippet}
					</Dropdown>
				</div>
			{/if}
			<div class="theme-select">
				<span>Theme:</span>
				<Dropdown
					name="Theme"
					label={THEMES.find((t) => t.value === theme).label}
					items={themeItems}
				/>
			</div>
			<LoginMenu />
		</div>
	</div>
</div>

<style>
	.nav-bar {
		--transparency: 100%;

		position: fixed;
		display: flex;
		align-items: flex-end;
		z-index: 5;

		width: 100%;
		height: var(--nav-height);
		padding-bottom: 0.5em;
		box-sizing: border-box;
		font-size: var(--nav-font-size);
		transition-property: height;

		background-color: color-mix(
			in srgb,
			var(--bg1),
			transparent var(--transparency)
		);

		/* Avoids white flash when scrolling. */
		outline-color: color-mix(in srgb, var(--bg2), transparent 100%);
	}

	/* Makes shadows of the nav buttons lighter. */
	.nav-bar :global(.depth-1) {
		--bg-shadow: var(--bg);
		--bg-dark: var(--bg);
	}

	.nav-bar > div {
		display: flex;
		flex-direction: row;
		justify-content: space-between;
		gap: 0.75em;
		width: var(--content-width);
		margin: 0 auto;
		position: relative;
	}

	.nav-bar.scrolled {
		--transparency: 75%;

		height: 3.5em;
		backdrop-filter: blur(10px);
		outline: 1px solid var(--bg2);
	}

	.nav-bar.scrolled:hover {
		--transparency: 25%;

		height: var(--nav-height);
		outline-color: var(--bg3);
	}

	nav {
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: clamp(1em, 2.5vw, 2.5em);
	}

	nav.unrevealed {
		opacity: 0;
		pointer-events: none;
	}

	nav a {
		text-decoration: none;
		color: var(--fg);
		box-sizing: border-box;
		position: relative;
	}

	nav a::after {
		content: "";
		position: absolute;
		left: 50%;
		bottom: 0;
		width: 100%;
		height: 1px;
		background-color: var(--fg);

		transform: translateX(-50%) scaleX(0);
		transform-origin: center;
		transition: transform 150ms ease;
	}

	nav a:hover::after {
		transform: translateX(-50%) scaleX(1);
	}

	.nav-left {
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: 0.75em;
		min-width: 0;
	}

	.home {
		flex-shrink: 0;
		padding: 0.5em;
		border-radius: 0.5em;
		color: var(--fg);
	}

	.handle-input-nav {
		padding: 0.6em 1.2em;
		width: clamp(calc(14ch + 2.4em + 2px), 18vw, 15em);
		min-width: 0;
		box-sizing: border-box;
	}

	.home.hidden,
	.handle-input-nav.hidden {
		translate: 0 -6em;
	}

	.home.hidden {
		visibility: hidden;
	}

	.nav-right {
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: 0.75em;
	}

	.theme-select {
		display: flex;
		flex-direction: row;
		justify-content: center;
		align-items: center;
		gap: 0.75em;
		text-align: center;
	}

	@media (max-width: 1350px) {
		.theme-select span {
			display: none;
		}
	}

	@media (max-width: 750px) {
		.theme-select {
			display: none;
		}
	}

	@media (max-width: 600px) {
		.nav-bar {
			--nav-height: var(--mobile-nav-height);
		}

		.nav-bar.scrolled,
		.nav-bar.scrolled:hover {
			height: var(--nav-height);
		}

		nav {
			display: none;
		}

		.nav-bar:has(.section-select) {
			--account-menu-max-width: 22vw;
		}

		.nav-bar:has(.section-select) > div,
		.nav-bar:has(.section-select) .nav-left,
		.nav-bar:has(.section-select) .nav-right {
			gap: 8px;
		}

		.nav-bar:has(.section-select) .handle-input-nav {
			padding-inline: 4px;
		}

		.nav-left {
			flex: 1;
		}

		.home {
			display: grid;
			place-items: center;
			align-self: stretch;
			min-width: 44px;
			min-height: 44px;
			padding: 0;
			font-size: 1.2rem;
		}

		.handle-input-nav {
			flex: 1;
			max-width: 60vw;
			min-height: 44px;
			font-size: 1.2rem;
		}
	}
</style>
