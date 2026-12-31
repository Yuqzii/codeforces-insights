<script>
	import SolvedRatingsCard from "./SolvedRatingsCard.svelte";
	import SolvedTagsCard from "./SolvedTagsCard.svelte";
</script>

<section id="solved-section" class="solved main-section">
	<h2 class="glow-text">Solved problems</h2>
	<div class="charts">
		<SolvedRatingsCard compact />
		<SolvedTagsCard compact />
	</div>
</section>

<style>
	.solved {
		padding-bottom: 0;
	}

	h2 {
		margin-bottom: 1.25rem;
	}

	.charts {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		grid-auto-rows: clamp(340px, 27vw, 42vh);
		gap: 1rem;
	}

	.charts :global(h3) {
		font-size: 1.25rem;
	}

	@media (max-width: 900px) {
		.charts {
			grid-template-columns: minmax(0, 1fr);
		}
	}

	@media (max-width: 600px) {
		.charts {
			grid-auto-rows: auto;
		}
	}
</style>
