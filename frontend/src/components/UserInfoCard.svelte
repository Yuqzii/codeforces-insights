<script>
	import { getAbortSignal } from "svelte";
	import { getPercentile } from "../api.js";
	import { ratingState } from "../state/chart-state.svelte.js";
	import { user } from "../state/user.svelte.js";
	import Error from "./Error.svelte";
	import Rating from "./Rating.svelte";

	const PROFILE_URL = "https://codeforces.com/profile/";

	const info = $derived(user.loading || user.error ? null : user.data);
	const percentile = $derived(
		info?.rating === undefined ? null : getPercentile(info.rating, getAbortSignal()),
	);
	const ratings = $derived(ratingState.loading || ratingState.error ? null : ratingState.data);
	const last = $derived(ratings?.at(-1));
	const delta = $derived(last ? last.newRating - last.oldRating : undefined);
	const deltaText = $derived.by(() => {
		if (delta === undefined) return "–";
		if (delta > 0) return `+${delta}`;
		if (delta < 0) return `−${-delta}`;
		return "±0";
	});
</script>

<div class="summary depth-2">
	{#if user.loading}
		<p role="status">Loading user summary…</p>
	{:else if user.error}
		<Error error={user.error} />
	{:else if info}
		<div class="identity">
			<div class="avatar depth-1">
				<img src={info.titlePhoto} alt="" />
			</div>
			<div>
				<h2><a href={PROFILE_URL + info.handle}>{info.handle}</a></h2>
				{#if info.country}<p>{info.country}</p>{/if}
			</div>
		</div>
		<dl>
			<div>
				<dt>Rating</dt>
				<dd><Rating value={info.rating} /></dd>
			</div>
			<div>
				<dt>Peak</dt>
				<dd><Rating value={info.maxRating} /></dd>
			</div>
			<div>
				<dt>Percentile</dt>
				<dd>
					{#if percentile}
						{#await percentile}
							–
						{:then value}
							{(value * 100).toFixed(2)}%
						{:catch}
							<span class="unavailable">Unavailable</span>
						{/await}
					{:else}
						–
					{/if}
				</dd>
			</div>
			<div>
				<dt>Latest change</dt>
				<dd class:up={delta > 0} class:down={delta < 0} class:same={delta === 0}>
					{deltaText}
				</dd>
			</div>
			<div>
				<dt>Contests</dt>
				<dd>{ratings?.length ?? "–"}</dd>
			</div>
		</dl>
	{/if}
</div>

<style>
	.summary {
		display: flex;
		align-items: center;
		gap: 1.25rem 2rem;
		min-height: 4rem;
		padding: 1rem 1.25rem;
		border-radius: 0.8rem;
	}

	.identity {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-width: 0;
	}

	.avatar {
		flex: none;
		width: 4rem;
		height: 4rem;
		padding: 0.25rem;
		border-radius: 0.5rem;
	}

	img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
		border-radius: 0.3rem;
	}

	.summary h2 {
		margin: 0;
		text-align: left;
		font-size: 2rem;
		line-height: 1;
		overflow-wrap: anywhere;
	}

	h2 a {
		color: inherit;
		text-decoration: none;
	}

	h2 a:hover {
		text-decoration: underline;
	}

	p {
		margin: 0;
	}

	.identity p,
	dt {
		font-size: 1rem;
		opacity: 0.7;
	}

	dl {
		display: grid;
		flex: 1;
		grid-template-columns: repeat(5, minmax(max-content, 1fr));
		gap: 0.75rem;
		margin: 0;
		padding-left: 1.5rem;
		border-left: 1px solid var(--bg2);
	}

	dd {
		margin: 0.2rem 0 0;
		font-size: 1.5rem;
		font-weight: 600;
	}

	.unavailable {
		font-size: 1rem;
	}

	.up {
		color: var(--green);
	}

	.down {
		color: var(--red);
	}

	.same {
		opacity: 0.5;
	}

	@media (max-width: 850px) {
		.summary {
			flex-direction: column;
			align-items: stretch;
		}

		dl {
			padding: 1rem 0 0;
			border-left: 0;
			border-top: 1px solid var(--bg2);
		}
	}

	@media (max-width: 600px) {
		h2 a {
			display: inline-grid;
			align-items: center;
			min-height: 44px;
		}

		dl {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
</style>
