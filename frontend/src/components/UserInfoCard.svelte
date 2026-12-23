<script>
	import { getPercentile } from "../api";
	import { getRatingColor } from "../charts";
	import { user } from "../user.svelte.js";

	const profileURL = "https://codeforces.com/profile/";
</script>

<div class="card depth-2 user-info" style="grid-area: user-info">
	<header class="analytics-header">
		<h3>User Info</h3>
	</header>
	{#if user.error}
		<div class="error-container">
			<h4>Error</h4>
			<p>{user.error}</p>
		</div>
	{:else}
		<div class="analytics-content">
			{#if user.info}
				<div class="user-stats">
					<a href={profileURL + user.info.handle} class="username">
						{user.info.handle}
					</a>
					<ul>
						<li>
							Rating: <span
								class="glow-color weight-450"
								style:--text-color={getRatingColor(
									user.info.rating,
								)}
							>
								{user.info.rating}
							</span>
						</li>
						<li>
							Peak rating: <span
								class="glow-color weight-450"
								style:--text-color={getRatingColor(
									user.info.maxRating,
								)}
							>
								{user.info.maxRating}
							</span>
						</li>
						<li>
							Percentile: {#if user.info.rating === undefined}
								-
							{:else}
								{#await getPercentile(user.info.rating) then percentile}
									<span class="glow-text weight-600">
										{(percentile * 100).toFixed(2)}%
									</span>
								{:catch}
									Unavailable
								{/await}
							{/if}
						</li>
						<li>
							Country: <span>{user.info.country || "-"}</span>
						</li>
					</ul>
				</div>
				<div class="depth-1 user-title-photo">
					<img
						src="https://userpic.codeforces.org/no-title.jpg"
						alt="User Title Photo"
					/>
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
	}
</style>
