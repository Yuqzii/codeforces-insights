<script>
	import Dropdown from "./Dropdown.svelte";
	import LoginMenu from "./LoginMenu.svelte";
	import { getColors } from "../chart-state.svelte.js";
	import { search } from "../search-state.svelte.js";

	const DEFAULT_THEME = "theme-catppuccin";
	const THEMES = [
		{ value: "theme-catppuccin", label: "Catppuccin Mocha" },
		{ value: "theme-gruvbox", label: "Gruvbox" },
		{ value: "theme-high-contrast", label: "High Contrast" },
	];

	const { onSearch, onProfile } = $props();

	let scrollY = $state(0);
	let theme = $state(loadTheme());

	const themeItems = $derived(THEMES.map((t) => ({
		label: t.label,
		selected: t.value === theme,
		onSelect: () => {
			theme = t.value;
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

<div class="nav-bar" class:scrolled={scrollY > 50}>
	<div>
		<nav class:unrevealed={!search.revealed}>
			<a href="#hero-section">Home</a>
			<a href="#analytics-section">Analytics</a>
			<a href="#practice-section">Practice</a>
		</nav>
		<input
			type="text"
			class="handle-input-nav depth-1 depth1-interactive"
			class:hidden={search.navInputHidden}
			placeholder="Enter Username"
			aria-label="Codeforces username input"
			bind:value={search.handle}
			onchange={() => onSearch(search.handle)}
		/>
		<div class="nav-right">
			<div class="theme-select">
				<span>Theme:</span>
				<Dropdown
					name="Theme"
					label={THEMES.find((t) => t.value === theme).label}
					items={themeItems}
				/>
			</div>
			<LoginMenu {onProfile} />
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

		width: 100vw;
		height: var(--nav-height);
		padding-bottom: 0.5em;
		box-sizing: border-box;
		font-size: var(--nav-font-size);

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

	.handle-input-nav {
		position: absolute;
		right: 50%;
		bottom: 50%;
		translate: 50% 50%;
		padding: 0.6em 1.2em;
		width: clamp(5em, 15vw, 15em);
	}

	.handle-input-nav.hidden {
		translate: 50% -6em;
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

	/* Not enough room to center the input without overlapping the sides. */
	@media (max-width: 1000px) {
		.nav-bar > div {
			gap: 0.75em;
		}

		.handle-input-nav {
			position: static;
			translate: none;
			flex: 1;
			min-width: 0;
			max-width: 15em;
			margin: 0 auto;
		}

		.handle-input-nav.hidden {
			translate: 0 -6em;
		}
	}

	@media (max-width: 750px) {
		.theme-select {
			display: none;
		}
	}

	@media (max-width: 600px) {
		.nav-bar.scrolled,
		.nav-bar.scrolled:hover {
			--transparency: 100%;
			backdrop-filter: none;
			outline: none;
			height: var(--nav-height);
		}

		nav {
			display: none;
		}

		.handle-input-nav {
			max-width: 60vw;
			font-size: 1.2rem;
		}
	}
</style>
