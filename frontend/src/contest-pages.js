// The first and last page and the ones around the current, in order.
function mainPages(current, count, siblings) {
	const pages = new Set([1, current - siblings, current, current + siblings, count]);
	return [...pages]
		.filter(page => page >= 1 && page <= count)
		.sort((a, b) => a - b);
}

// Adds a gap, which is a string, wherever pages are left out.
function addGaps(pages, { fillSingle }) {
	return pages.flatMap((page, i) => {
		const skipped = i === 0 ? 0 : page - pages[i - 1] - 1;
		if (skipped === 0) return [page];
		if (skipped === 1 && fillSingle) return [page - 1, page];
		return [`gap-before-${page}`, page];
	});
}

function pagerWidth(items, { buttonSize, ellipsisWidth, gap }) {
	const numbers = items.filter(item => typeof item === "number").length;
	const ellipses = items.length - numbers;
	const buttons = numbers + 2; // Includes the previous and next buttons.
	return buttons * buttonSize + ellipses * ellipsisWidth + (buttons + ellipses - 1) * gap;
}

// The page numbers to show, with a string where an ellipsis goes. A single page is only left out
// if there is no room for it.
// @param siblings The number of pages to show on each side of the current one.
// @param sizes The sizes in px of what the pager consists of.
export function pagerItems({ current, count, siblings, availableWidth, sizes }) {
	const pages = mainPages(current, count, siblings);
	const items = addGaps(pages, { fillSingle: true });
	if (pagerWidth(items, sizes) <= availableWidth) return items;
	return addGaps(pages, { fillSingle: false });
}
