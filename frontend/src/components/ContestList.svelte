<script>
	import ContestCard from "./ContestCard.svelte";
	import Error from "./Error.svelte";
	import { isInScope } from "../contest-timeline.js";

	const SCOPES = [
		{ value: "all", label: "All" },
		{ value: "official", label: "Official" },
		{ value: "virtual", label: "Virtual" },
	];

	// Errors have a title, message, and optional retry action.
	const { contests, scope, picked, loading, errors, onScope, onPick } = $props();

	const newestFirst = $derived([...contests].reverse());
	const matching = $derived(newestFirst.filter((contest) => isInScope(contest, scope)));
</script>

<section class="contests main-section">
	<h2 class="glow-text">Contests</h2>
	<div class="controls">
		<div class="toggle depth-1" role="group" aria-label="Contest type">
			{#each SCOPES as { value, label } (value)}
				<button
					type="button"
					aria-pressed={scope === value}
					onclick={() => onScope(value)}
				>
					{label}
				</button>
			{/each}
		</div>

		<div class="legend">
			<span><i class="green-text"></i>Solved</span>
			<span><i class="blue-text"></i>Upsolved</span>
			<span><i class="red-text"></i>Attempted</span>
		</div>
	</div>

	{#each errors as { title, message, onRetry } (title)}
		<Error {title} {message} {onRetry} />
	{/each}

	{#if matching.length > 0}
		<ul
			onmouseleave={() => onPick(undefined)}
			onfocusout={() => onPick(undefined)}
		>
			{#each matching as contest (contest.id)}
				<ContestCard
					{contest}
					isPicked={contest === picked}
					showType={scope === "all"}
					onPick={() => onPick(contest)}
				/>
			{/each}
		</ul>
	{:else if loading}
		<div class="loading"><div class="loader"></div></div>
	{:else}
		<p>No contests to show.</p>
	{/if}
</section>

<style>
	.contests {
		container-type: inline-size;
		min-width: 0;
		width: 100%;
		margin: 0;
		padding: 0;
		opacity: 1;
	}

	h2 {
		margin-bottom: 0.5rem;
	}

	.controls {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.375rem 1rem;
		margin-block: 0.75rem;
	}

	.toggle {
		display: flex;
		gap: 0.25rem;
		width: max-content;
		max-width: 100%;
		padding: 0.3rem;
		border-radius: 0.7rem;
	}

	.toggle button {
		padding: 0.45em 1em;
		font-size: 0.9rem;
		background: transparent;
	}

	.toggle button:hover {
		background: var(--bg2);
	}

	.toggle button[aria-pressed="true"] {
		background: var(--bg2);
		color: var(--blue);
	}

	button:focus-visible {
		outline: 2px solid var(--blue);
		outline-offset: 2px;
	}

	.legend {
		display: flex;
		gap: 0.5rem;
		margin-left: auto;
		padding-inline: 1.25rem;
		font-size: 0.8rem;
	}

	.legend span {
		display: flex;
		align-items: center;
		gap: 0.25em;
	}

	.legend i {
		width: 0.8em;
		height: 0.8em;
		border: 1px solid;
		border-radius: 0.2em;
		background: color-mix(in srgb, currentColor 25%, transparent);
	}

	ul {
		display: grid;
		gap: 0.75rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.loading {
		position: relative;
		height: 20rem;
	}

	p {
		margin: 0;
	}

	@media (max-width: 699px) {
		h2 {
			margin-bottom: 0.25rem;
		}

		.toggle button {
			padding-inline: 0.8em;
		}
	}

	@media (max-width: 399px) {
		.legend {
			font-size: 0.75rem;
		}
	}
</style>
