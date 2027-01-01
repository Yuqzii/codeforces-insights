<script>
	import Rating from "./Rating.svelte";
	import { formatDate } from "../format-date.js";

	const { title, range, problems, onClose } = $props();
	const titleId = $props.id();

	function show(dialog) {
		dialog.showModal();
		return () => dialog.close();
	}

	function closeOnBackdrop(event) {
		if (event.target === event.currentTarget) event.currentTarget.close();
	}
</script>

<dialog
	aria-labelledby={titleId}
	onclose={onClose}
	onpointerup={closeOnBackdrop}
	{@attach show}
>
	<div class="panel">
		<header>
			<div>
				<h2 id={titleId}>{title} ({problems.length})</h2>
				{#if range.value !== "all"}
					<p>{range.description}</p>
				{/if}
			</div>
			<form method="dialog">
				<button class="depth-1 depth1-interactive" type="submit">Close</button>
			</form>
		</header>
		<ul>
			{#each problems as { problem, creationTimeSeconds } (`${problem.contestId}${problem.index}`)}
				<li>
					<a
						href="https://codeforces.com/problemset/problem/{problem.contestId}/{problem.index}"
						target="_blank"
						rel="noopener noreferrer"
					>
						<span class="name">{problem.name}</span>
						<span class="rating"><Rating value={problem.rating} /></span>
						<span class="meta">
							{problem.contestId}{problem.index} · {formatDate(creationTimeSeconds * 1000)}
						</span>
					</a>
				</li>
			{/each}
		</ul>
	</div>
</dialog>

<style>
	dialog {
		box-sizing: border-box;
		width: min(38rem, calc(100% - 2rem));
		max-width: none;
		padding: 0;
		color: var(--fg);
		background: var(--bg);
		border: 1px solid var(--border);
		border-radius: 0.8rem;
	}

	dialog::backdrop {
		background: color-mix(in srgb, var(--bg-dark) 80%, transparent);
	}

	.panel {
		display: flex;
		flex-direction: column;
		max-height: 80dvh;
	}

	header {
		display: flex;
		justify-content: space-between;
		align-items: start;
		gap: 1rem;
		padding: 1rem;
		border-bottom: 1px solid var(--border);
	}

	header h2,
	p {
		margin: 0;
	}

	header h2 {
		font-size: 1.5rem;
		text-align: left;
	}

	p,
	.meta {
		font-size: 0.85rem;
		opacity: 0.75;
	}

	ul {
		margin: 0;
		padding: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		list-style: none;
	}

	li + li {
		border-top: 1px solid var(--border);
	}

	a {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: 0.25rem 1rem;
		padding: 0.75rem 1rem;
		color: inherit;
		text-decoration: none;
	}

	a:hover,
	a:focus-visible {
		background: var(--bg1);
	}

	a:focus-visible {
		outline: 2px solid var(--blue);
		outline-offset: -2px;
	}

	.name {
		overflow-wrap: anywhere;
	}

	.rating {
		grid-area: 1 / 2 / 3;
		align-self: center;
	}

	@media (max-width: 600px) {
		button {
			min-height: 44px;
		}
	}
</style>
