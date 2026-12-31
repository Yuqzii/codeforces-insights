<script>
	import { getPercentile } from "../api.js";
	import { getRatingColor } from "../state/chart-state.svelte.js";
	import { user } from "../state/user.svelte.js";
	import { observeAndAnimate } from "../entrance-anim.js";
	import Error from "./Error.svelte";

	const PROFILE_URL = "https://codeforces.com/profile/";
</script>

<div
	class="card depth-2 user-info"
	style:grid-area="user-info"
	{@attach observeAndAnimate}
>
	<header class="analytics-header">
		<h3>User Info</h3>
	</header>
	{#if user.error}
		<Error error={user.error} />
	{:else}
		<div class="analytics-content">
			{#if user.data}
				<div class="user-stats">
					<a href={PROFILE_URL + user.data.handle} class="username">
						{user.data.handle}
					</a>
					<ul>
						<li>
							Rating: <span
								class="glow-color weight-450"
								style:--text-color={getRatingColor(
									user.data.rating,
								)}
							>
								{user.data.rating}
							</span>
						</li>
						<li>
							Peak rating: <span
								class="glow-color weight-450"
								style:--text-color={getRatingColor(
									user.data.maxRating,
								)}
							>
								{user.data.maxRating}
							</span>
						</li>
						<li>
							Percentile: {#if user.data.rating === undefined}
								-
							{:else}
								{#await getPercentile(user.data.rating) then percentile}
									<span class="glow-text weight-600">
										{(percentile * 100).toFixed(2)}%
									</span>
								{:catch}
									Unavailable
								{/await}
							{/if}
						</li>
						<li>
							Country: <span>{user.data.country || "-"}</span>
						</li>
					</ul>
				</div>
				<div class="depth-1 user-title-photo">
					<img src={user.data.titlePhoto} alt="{user.data.handle}'s avatar" />
				</div>
			{/if}
			{#if user.loading}<div class="loader"></div>{/if}
		</div>
	{/if}
</div>

<style>
	.user-info .analytics-content {
		flex-direction: row;
		justify-content: space-between;
	}

	.user-stats {
		width: 15em;
	}

	.username {
		font-size: 1.4em;
		margin-top: 0;
		font-family: "Inconsolata", Courier, monospace;
		color: var(--fg);
	}

	.user-stats ul {
		margin: 0;
		margin-top: 20px;
		padding-left: 0px;
		list-style: disc inside;
	}

	.user-stats li {
		margin-bottom: 0.25em;
	}

	.user-title-photo {
		width: fit-content;
		min-width: 0;
		height: fit-content;
		flex: 1 1 0;
		padding: 2%;
		border-radius: 5%;
	}
	.user-title-photo img {
		border-radius: 3.5%;
		width: 100%;
		height: auto;
		display: block;
	}

	@media (max-width: 600px) {
		.user-info .analytics-content {
			font-size: 1.25rem;
		}

		.username {
			display: inline-grid;
			align-items: center;
			min-height: 44px;
			max-width: 100%;
			overflow-wrap: anywhere;
		}

		.user-stats ul {
			margin-top: 0;
		}

		.analytics-content:has(.loader) {
			min-height: 5rem;
		}
	}
</style>
