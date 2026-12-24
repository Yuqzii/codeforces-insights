import { RequestState } from "./request-state.svelte.js";

export const ANIM_DURATION = 750; // Time in ms.

export const solvedStats = new RequestState();
export const ratingState = new RequestState();
export const performanceState = new RequestState();

class ChartColors {
	current = $state.raw({});
}

export const chartColors = new ChartColors();

export const ratingRanges = [
	{ min: 0, max: 1199, color: "#ccccccff", label: "Newbie" },
	{ min: 1200, max: 1399, color: "#77ff77ff", label: "Pupil" },
	{ min: 1400, max: 1599, color: "#77ddbbff", label: "Specialist" },
	{ min: 1600, max: 1899, color: "#aaaaffff", label: "Expert" },
	{ min: 1900, max: 2099, color: "#ff88ffff", label: "Canditate Master" },
	{ min: 2100, max: 2299, color: "#ffcc88ff", label: "Master" },
	{ min: 2300, max: 2399, color: "#ffbb55ff", label: "International Master" },
	{ min: 2400, max: 2599, color: "#ff7777ff", label: "Grandmaster" },
	{ min: 2600, max: 2999, color: "#ff3333ff", label: "International Grandmaster" },
	{ min: 3000, max: 10000, color: "#aa0000ff", label: "Legendary Grandmaster" }
];

export function getRatingColor(rating) {
	return ratingRanges.find(range => rating >= range.min && rating <= range.max)?.color || "#ffffff";
}

// eslint-disable-next-line no-unused-vars
var fgColor, bgColor, bg1Color, bg2Color, shadowColor, borderColor;
var redColor, orangeColor, greenColor, yellowColor, blueColor, purpleColor, aquaColor;

export function getColors() {
	const style = window.getComputedStyle(document.documentElement);
	fgColor = style.getPropertyValue("--fg");
	bgColor = style.getPropertyValue("--bg");
	bg1Color = style.getPropertyValue("--bg1");
	bg2Color = style.getPropertyValue("--bg2");
	shadowColor = style.getPropertyValue("--shadow");
	borderColor = style.getPropertyValue("--border");
	redColor = style.getPropertyValue("--red");
	orangeColor = style.getPropertyValue("--orange");
	greenColor = style.getPropertyValue("--green");
	yellowColor = style.getPropertyValue("--yellow");
	blueColor = style.getPropertyValue("--blue");
	purpleColor = style.getPropertyValue("--purple");
	aquaColor = style.getPropertyValue("--aqua");

	Chart.defaults.color = fgColor;
	Chart.defaults.borderColor = borderColor;
	Chart.defaults.plugins.tooltip.backgroundColor = bg2Color;
	Chart.defaults.plugins.tooltip.borderColor = fgColor;
	Chart.defaults.plugins.tooltip.bodyColor = fgColor;
	Chart.defaults.plugins.tooltip.titleColor = fgColor;

	chartColors.current = {
		red: redColor,
		orange: orangeColor,
		green: greenColor,
		yellow: yellowColor,
		blue: blueColor,
		purple: purpleColor,
		aqua: aquaColor,
	};
}
