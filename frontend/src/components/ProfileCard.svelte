<script>
	import Rating from "./Rating.svelte";
	import { formatDate } from "../format-date.js";
	import { percentileState } from "../state/profile.svelte.js";
	import { user } from "../state/user.svelte.js";

	const { handle, contest } = $props();

	const percentile = $derived.by(() => {
		if (percentileState.error) return "Unavailable";
		if (percentileState.data === null) return "–";
		return `${(percentileState.data * 100).toFixed(2)}%`;
	});
</script>

<div class="user-card depth-2">
	<div class="avatar depth-1">
		{#if user.data}
			<img src={user.data.titlePhoto} alt="Profile" />
		{/if}
	</div>
	<h2 class="glow-text" title={handle}>{user.data?.handle ?? handle}</h2>
	<p class:contest>
		{#if contest}
			<b>{contest.name}</b>
			<span class="label">{formatDate(contest.time)}</span>
		{:else if user.error}
			<span class="red-text">Couldn't load user info</span>
		{:else if user.data}
			<span class="stat">
				<span class="label">Peak</span>
				<Rating value={user.data.maxRating} />
			</span>
			<span class="stat">
				<span class="label">Percentile</span>
				<span>{percentile}</span>
			</span>
			<span class="stat country">
				<span class="label">Country</span>
				<span class="country-value">{user.data.country || "–"}</span>
			</span>
		{:else}
			<span class="label">Loading…</span>
		{/if}
	</p>
</div>

<style>
	.user-card {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		align-items: center;
		gap: 0.5rem 1rem;
		padding: 1rem 1.25rem;
		border-radius: 0.8rem;
	}

	.avatar {
		width: 4rem;
		height: 4rem;
		padding: 0.3rem;
		border-radius: 0.5rem;
	}

	.avatar img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
		border-radius: 0.3rem;
	}

	h2 {
		margin: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 2.25rem;
		line-height: 1;
	}

	p {
		grid-column: 1 / -1;
		height: 3.2em;
		min-width: 0;
		margin: 0;
		overflow: hidden;
		line-height: 1.6;
	}

	.stat {
		display: inline-block;
		margin-right: 0.75em;
		white-space: nowrap;
	}

	.label {
		margin-right: 0;
		opacity: 0.65;
		white-space: nowrap;
	}

	b {
		display: block;
		margin: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 400;
	}

	@media (min-width: 700px) {
		.avatar {
			grid-row: 1 / 3;
		}

		p {
			grid-area: 2 / 2;
			height: 1.6em;
		}

		.contest {
			display: flex;
			gap: 1em;
		}

		.contest .label {
			flex: none;
		}
	}

	@media (max-width: 699px) {
		.user-card {
			padding: 0.9rem 1rem;
		}

		.contest {
			height: auto;
			min-height: 3.2em;
		}

		.contest b {
			overflow: visible;
			overflow-wrap: anywhere;
			white-space: normal;
		}

		p:not(.contest) {
			display: grid;
			grid-template-columns: auto auto minmax(0, 1fr);
			column-gap: 1.25rem;
		}

		.stat {
			display: flex;
			flex-direction: column;
			min-width: 0;
			margin: 0;
		}

		.country-value {
			overflow: hidden;
			text-overflow: ellipsis;
		}
	}
</style>
