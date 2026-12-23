export const ANIM_DURATION = 750; // Time in ms.

class SolvedStats {
	ratings = $state.raw(null);
	loading = $state(null);
	error = $state(null);
};

export const solvedStats = new SolvedStats();

class ChartColors {
	current = $state.raw({});
}

export const chartColors = new ChartColors();
