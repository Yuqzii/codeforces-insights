<script>
	import ContestList from "./ContestList.svelte";
	import { buildTimeline } from "../contest-timeline.js";
	import {
		contestState,
		performanceState,
		ratingState,
		submissionState,
	} from "../state/chart-state.svelte.js";

	const hasRatings = $derived(!ratingState.error && ratingState.data?.length > 0);
	const loading = $derived(
		ratingState.loading || (hasRatings && (
			submissionState.loading || contestState.loading || performanceState.loading
		)),
	);
	const contests = $derived(!loading && hasRatings ? buildTimeline({
		ratings: ratingState.data,
		performance: performanceState.data ?? [],
		virtual: [],
		submissions: submissionState.error ? [] : submissionState.data,
		details: contestState.data ?? new Map(),
	}) : []);
	const errors = $derived([
		ratingState.error && {
			title: "Couldn't load rating history",
			message: "Try searching again to see the user's rated contests.",
		},
		hasRatings && submissionState.error && {
			title: "Couldn't load submissions",
			message: "Contests are shown without problem results.",
		},
		contestState.error && {
			title: "Couldn't load contest details",
			message: "Some unattempted problems may be missing.",
		},
	].filter(Boolean));
</script>

<ContestList {contests} {loading} {errors} />
