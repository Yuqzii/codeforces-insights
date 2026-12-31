<script>
	import { toggleNavInput } from "../search.js";
	import { search } from "../state/search-state.svelte.js";
	import Logo from "./Logo.svelte";

	const { onSearch } = $props();

	let innerWidth = $state(window.innerWidth);
	let innerHeight = $state(window.innerHeight);
	let cursor = $state.raw({
		x: window.innerWidth / 2,
		y: window.innerHeight / 2,
	});

	const maskPosition = $derived(
		`${cursor.x - innerWidth / 2}px ${cursor.y - innerHeight / 2}px`,
	);

	function submit(e) {
		e.preventDefault();
		onSearch(search.handle);
	}
</script>

<svelte:window
	bind:innerWidth
	bind:innerHeight
	onmousemove={(e) => (cursor = { x: e.clientX, y: e.clientY })}
/>

<section id="hero-section">
	<header class="hero">
		<h1 class="glow-text fade-in" style="animation-delay: 0.25s;">
			<span>Codeforces</span>
			<span class="second-line">Insights<span class="logo"><Logo /></span></span>
		</h1>
		<p class="fade-in" style="animation-delay: 0.5s;">
			<span class="blue-text">Track</span> your rating progress,
			<span class="blue-text">identify</span> your strengths and improvement
			opportunities, and <span class="blue-text">discover</span> patterns that
			help you
			<span class="aqua-text weight-450 glow-pulse">rank up faster</span>.
		</p>
		<div
			class="user-form-container fade-in"
			style="animation-delay: 0.75s;"
		>
			<h2>
				<span class="blue-text weight-450 glow-text">Analyze</span>
				your Codeforces history now.
			</h2>
			<form class="user-form" autocomplete="off" onsubmit={submit}>
				<input
					type="text"
					id="handle-input"
					class="depth-1 depth1-interactive"
					placeholder="Enter Username"
					aria-label="Codeforces username input"
					bind:value={search.handle}
					{@attach toggleNavInput}
				/>
				<button type="submit" class="depth-1 depth1-interactive">
					Analyze
				</button>
			</form>
		</div>
	</header>
	<div class="grid-bg">
		<div class="grid-dots" style:mask-position="{maskPosition}, 0 0"></div>
		<div class="grid-lines" style:mask-position={maskPosition}></div>
	</div>
	<div class="hero-graph-container">
		<svg viewBox="0 0 400 400" preserveAspectRatio="xMinYMax slice">
			<title>Animated graph</title>
			<polyline
				class="animated-line"
				points="0,410 100,300 140,330 240,220 280,250 380,120"
				fill="none"
			/>
			<circle data-index="0" cx="100" cy="300" r="3" />
			<circle data-index="1" cx="140" cy="330" r="3" />
			<circle data-index="2" cx="240" cy="220" r="3" />
			<circle data-index="3" cx="280" cy="250" r="3" />
			<circle data-index="4" cx="380" cy="120" r="3" />
		</svg>
	</div>
</section>

<style>
	#hero-section {
		position: relative;
		top: 0;
		left: 0;
		height: 100vh;
	}

	/* Bottom gradient and shadow */
	#hero-section::after {
		content: "";
		position: absolute;
		z-index: 1;
		inset: 0;
		box-shadow: 0 2px 8px var(--bg1);
		background: linear-gradient(to bottom, transparent 85%, var(--bg));
		pointer-events: none;
	}

	.hero {
		--padding: calc((100% - var(--content-width)) / 2);

		display: flex;
		flex-direction: column;
		padding: calc(var(--nav-height) + 0.8rem) 0 0 var(--padding);
		font-size: clamp(16px, 1.8vh, 2.5vw);
		width: 32em;
	}

	.hero h1 {
		font-size: 6em;
		margin: 0;
		text-align: left;
		width: fit-content;
	}

	.hero h1 > span {
		display: block;
	}

	/* The logo fills the space up to the end of "Codeforces". */
	.hero h1 > .second-line {
		display: flex;
		align-items: center;
	}

	.logo {
		flex: 1;
		min-width: 0;
		padding-left: 0.1em;
	}

	/* A zero width keeps the logo from widening the heading. */
	.logo :global(svg) {
		width: 0;
		min-width: 100%;
		height: auto;
		filter: drop-shadow(0 0 0.1em var(--glow));
	}

	.hero p {
		font-size: 1em;
		margin-top: 1em;
	}

	.hero h2 {
		font-family: "Fira Code", Courier, monospace;
		font-weight: 300;
		font-size: 1.3em;
		margin: 2em 0 1em 0;
		position: relative;
	}

	.user-form-container {
		display: flex;
		width: fit-content;
		flex-direction: column;
		align-items: center;
	}

	.user-form {
		display: flex;
		flex-direction: row;
		font-size: 1em;
		gap: 0.5em;
	}

	.grid-bg {
		--grid-grap: 60px;
		--dot-size: 2px;
		--line-thickness: 1px;

		position: fixed;
		inset: 0;
		z-index: -1;
	}

	.grid-dots {
		position: fixed;
		inset: min(-50vw, -50vh);

		background-size: var(--grid-grap) var(--grid-grap);
		background-image: radial-gradient(circle, var(--bg3) var(--dot-size), transparent var(--dot-size));
		background-attachment: fixed;
		background-position: 0 0;

		mask-image: radial-gradient(circle 200px,
				rgba(255, 255, 255, 1) 0%, rgba(255, 255, 255, 0.2) 100%);
		mask-repeat: no-repeat;
		will-change: mask-position;
		z-index: -1;

		transition: mask-position 0s;
	}

	.grid-lines {
		position: fixed;
		inset: 0;

		background-size: var(--grid-grap) var(--grid-grap);
		background-image:
			linear-gradient(to right, var(--bg3) var(--line-thickness), transparent var(--line-thickness)),
			linear-gradient(to bottom, var(--bg3) var(--line-thickness), transparent var(--line-thickness));
		background-attachment: fixed;
		--background-offset: calc(var(--grid-grap) / 2 - var(--line-thickness) / 2);
		background-position: var(--background-offset) var(--background-offset);

		mask-image: radial-gradient(circle 150px,
				rgba(255, 255, 255, 0.3) 0%, transparent 100%);
		mask-repeat: no-repeat;
		will-change: mask-position;

		transition: mask-position 0s;
	}

	/* Hero graph animation */
	.hero-graph-container {
		--graph-anim-delay: 800ms;

		position: fixed;
		pointer-events: none;
		z-index: -1;
		right: 0;
		bottom: 0;
		width: 65vw;
		min-width: 1000px;
	}

	.hero-graph-container svg {
		width: 100%;
		height: 100%;
		max-width: 100%;
		max-height: 100%;
	}

	.hero-graph-container svg circle {
		fill: var(--bg3);
		opacity: 0;
		animation: show-circle 200ms ease-out forwards;
	}

	.hero-graph-container svg circle[data-index="0"] {
		animation-delay: calc(var(--graph-anim-delay) + 0.3s);
	}

	.hero-graph-container svg circle[data-index="1"] {
		animation-delay: calc(var(--graph-anim-delay) + 0.4s);
	}

	.hero-graph-container svg circle[data-index="2"] {
		animation-delay: calc(var(--graph-anim-delay) + 0.75s);
	}

	.hero-graph-container svg circle[data-index="3"] {
		animation-delay: calc(var(--graph-anim-delay) + 0.85s);
	}

	.hero-graph-container svg circle[data-index="4"] {
		animation-delay: calc(var(--graph-anim-delay) + 1.25s);
	}

	@keyframes show-circle {
		to {
			opacity: 1;
		}
	}

	.animated-line {
		stroke-dasharray: 600;
		stroke-dashoffset: 600;
		stroke: var(--bg3);
		stroke-width: 2.5;
		animation: draw-line 1.4s var(--graph-anim-delay) linear forwards;
	}

	@keyframes draw-line {
		to {
			stroke-dashoffset: 0;
		}
	}

	@media (max-width: 600px) {
		#hero-section {
			height: auto;
			min-height: 100vh;
			min-height: 100dvh;
		}

		.hero {
			box-sizing: border-box;
			align-items: center;
			width: var(--content-width);
			margin-inline: auto;
			padding-inline: 0;
			padding-bottom: 1.5rem;
			font-size: 1.2rem;
		}

		.hero h1 {
			font-size: min(5em, 18vw);
			text-align: center;
		}

		.hero p {
			font-size: 1.25em;
			text-align: center;
		}

		.hero h2 {
			font-size: 1.5em;
			text-align: center;
			margin: 2em 0 1.5em 0;
		}

		.user-form-container {
			max-width: 100%;
		}

		.user-form {
			flex-direction: column;
			font-size: 1.5em;
			max-width: 100%;
		}

		.user-form input {
			min-width: 0;
			max-width: 100%;
			box-sizing: border-box;
		}

		.user-form button {
			min-height: 44px;
		}

		.hero-graph-container {
			display: none;
		}
	}
</style>
