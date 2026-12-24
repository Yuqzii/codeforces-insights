import { RequestState } from "./request-state.svelte.js";

export const ANIM_DURATION = 750; // Time in ms.

export const solvedStats = new RequestState();

class ChartColors {
	current = $state.raw({});
}

export const chartColors = new ChartColors();
