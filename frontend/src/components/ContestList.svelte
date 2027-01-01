<script>
	import { onMount } from "svelte";
	import ContestCard from "./ContestCard.svelte";
	import ContestPager from "./ContestPager.svelte";
	import Error from "./Error.svelte";
	import { isInScope } from "../contest-timeline.js";
	import { observeAndAnimate } from "../entrance-anim.js";

	const PAGE_SIZE = 10;
	const SCOPES = [
		{ value: "all", label: "All" },
		{ value: "official", label: "Official" },
		{ value: "virtual", label: "Virtual" },
	];

	const { contests, scope = "official", picked, loading, errors, onScope, onPick } = $props();

	let hasChangedView = $state(false);
	let mounted = false;

	const newestFirst = $derived([...contests].reverse());
	const matching = $derived(newestFirst.filter((contest) => isInScope(contest, scope)));
	let page = $derived.by(() => {
		void matching; // Goes back to the first page when the list changes.
		return 1;
	});
	const pageCount = $derived(Math.ceil(matching.length / PAGE_SIZE));
	const shown = $derived(matching.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE));

	function changePage(next) {
		onPick?.(undefined);
		page = next;
	}

	onMount(() => {
		mounted = true;
	});

	// Runs before the contests of the new page or scope are added, so that they don't fade in.
	$effect.pre(() => {
		void page;
		void scope;
		if (mounted) hasChangedView = true;
	});
</script>

<section id="contests-section" class="contests main-section">
	<h2 class="glow-text">Contests</h2>
	<div class="controls">
		{#if onScope}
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
		{/if}

		<div class="legend">
			<span><i class="green-text"></i>Solved</span>
			<span><i class="blue-text"></i>Upsolved</span>
			<span><i class="red-text"></i>Attempted</span>
		</div>
	</div>

	{#if errors.length}
		<div class="contest-errors">
			{#each errors as { title, message } (title)}
				<Error {title} {message} />
			{/each}
		</div>
	{/if}

	{#if loading}
		<div class="loading card depth-2" {@attach observeAndAnimate}>
			<div class="loader"></div>
		</div>
	{:else if shown.length > 0}
		<ul
			onmouseleave={onPick && (() => onPick(undefined))}
			onfocusout={onPick && (() => onPick(undefined))}
		>
			{#each shown as contest (contest.id)}
				<ContestCard
					{contest}
					isPicked={contest === picked}
					showType={scope === "all"}
					fadeIn={!hasChangedView}
					onPick={onPick && (() => onPick(contest))}
				/>
			{/each}
		</ul>
	{:else if onScope}
		<p>No contests to show.</p>
	{:else if !errors.length}
		<p>No rated contests yet.</p>
	{/if}

	{#if !loading && pageCount > 1}
		<ContestPager {page} {pageCount} onChange={changePage} />
	{/if}
</section>

<style>
	.contests {
		container-type: inline-size;
		min-width: 0;
	}

	.contests :global(*) {
		box-sizing: border-box;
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

	.loading .loader {
		--size-increase: 0%;
		background-color: transparent;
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

		.legend {
			flex-basis: 100%;
			flex-wrap: wrap;
			gap: 0.5rem 0.85rem;
			margin-left: 0;
			padding-inline: 0;
			font-size: max(12px, 0.8rem);
		}

		.contest-errors {
			display: grid;
			gap: 0.75rem;
			margin-bottom: 0.75rem;
		}
	}
</style>
