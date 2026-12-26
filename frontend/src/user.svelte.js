import { RequestState } from "./request-state.svelte.js";
import { setRatingRange } from "./recommendation.svelte.js";

class UserState extends RequestState {
	succeed(info) {
		super.succeed(info);

		if (info.rating === undefined) {
			// Recommend low rated problems for user without rating.
			setRatingRange(800, 1100);
		} else {
			const maxRatingDiff = 150;
			const maxRating = Math.max(1100, info.rating + maxRatingDiff); // Recommend at least [800, 1100]
			setRatingRange(info.rating - maxRatingDiff, maxRating);
		}
	}
}

export const user = new UserState();
