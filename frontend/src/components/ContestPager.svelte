<script>
	import { tick } from "svelte";
	import { pagerItems } from "../contest-pages.js";

	// Sizes in px.
	const WIDE_PAGER = 480;
	const WIDE_SIZES = { buttonSize: 44, ellipsisWidth: 24, gap: 4 };
	const NARROW_SIZES = { buttonSize: 44, ellipsisWidth: 12, gap: 2 };

	const { page, pageCount, onChange } = $props();

	let pager = $state();
	let width = $state(0);

	const isNarrow = $derived(width < WIDE_PAGER);
	const sizes = $derived(isNarrow ? NARROW_SIZES : WIDE_SIZES);
	const items = $derived(pagerItems({
		current: page,
		count: pageCount,
		siblings: isNarrow ? 0 : 1,
		availableWidth: width || Infinity, // The width is 0 until it has been measured.
		sizes,
	}));

	async function changePage(next) {
		if (next < 1 || next > pageCount || next === page) return;

		const focused = document.activeElement;
		const topBefore = pager.getBoundingClientRect().top;
		onChange(next);
		await tick();

		// Keeps the pager in place when the new page has another height.
		const topAfter = pager.getBoundingClientRect().top;
		window.scrollBy({ top: topAfter - topBefore, behavior: "instant" });

		// The focused page number might no longer be shown.
		if (!pager.contains(focused)) pager.querySelector('[aria-current="page"]').focus();
	}
</script>

<nav
	class:narrow={isNarrow}
	style:--button-size="{sizes.buttonSize}px"
	style:--ellipsis-width="{sizes.ellipsisWidth}px"
	style:--gap="{sizes.gap}px"
	aria-label="Contest pages"
	bind:this={pager}
	bind:clientWidth={width}
>
	<button
		type="button"
		class="depth-1 depth1-interactive"
		aria-label="Previous page"
		aria-disabled={page === 1}
		onclick={() => changePage(page - 1)}
	>
		‹
	</button>
	{#each items as item (item)}
		{#if typeof item === "number"}
			<button
				type="button"
				class="depth-1 depth1-interactive"
				aria-label="Page {item}"
				aria-current={item === page ? "page" : undefined}
				onclick={() => changePage(item)}
			>
				{item}
			</button>
		{:else}
			<span aria-hidden="true">…</span>
		{/if}
	{/each}
	<button
		type="button"
		class="depth-1 depth1-interactive"
		aria-label="Next page"
		aria-disabled={page === pageCount}
		onclick={() => changePage(page + 1)}
	>
		›
	</button>
</nav>

<style>
	nav {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 0.25rem;
		margin-top: 0.75rem;
	}

	.narrow {
		gap: var(--gap);
	}

	button {
		min-width: var(--button-size);
		min-height: var(--button-size);
		padding: 0.25rem;
	}

	button[aria-current="page"] {
		background: var(--bg2);
		color: var(--blue);
	}

	button[aria-disabled="true"] {
		opacity: 0.4;
		cursor: not-allowed;
	}

	span {
		padding-inline: 0.25rem;
	}

	.narrow span {
		width: var(--ellipsis-width);
		padding: 0;
		text-align: center;
	}

	button:focus-visible {
		outline: 2px solid var(--blue);
		outline-offset: 2px;
	}
</style>
