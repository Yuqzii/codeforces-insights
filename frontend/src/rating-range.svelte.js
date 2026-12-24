export const MIN_RATING = 800;
export const MAX_RATING = 3500;

export const ratingRange = $state({ min: 1200, max: 1400 });

export function setMinRating(rating) {
	ratingRange.min = Math.min(Math.max(MIN_RATING, rating), ratingRange.max);
}

export function setMaxRating(rating) {
	ratingRange.max = Math.max(Math.min(MAX_RATING, rating), ratingRange.min);
}
