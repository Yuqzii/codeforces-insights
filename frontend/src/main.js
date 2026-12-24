import { observeAndAnimate } from "./entrance-anim.js";
import { listenForSearch } from "./search.js";
import { mount } from "svelte";
import { getColors } from "./chart-state.svelte.js";
import Footer from "./components/Footer.svelte";
import AnalyticsSection from "./components/AnalyticsSection.svelte";
import PracticeSection from "./components/PracticeSection.svelte";

const root = document.documentElement;
const main = document.querySelector("main");

const footerRoot = document.getElementById("footer-root");
mount(Footer, { target: footerRoot });

const analyticsRoot = document.getElementById("analytics-root");
mount(AnalyticsSection, { target: analyticsRoot });

const practiceRoot = document.getElementById("practice-root");
mount(PracticeSection, { target: practiceRoot });

const dots = document.getElementById("grid-dots");
const lines = document.getElementById("grid-lines");

const navbar = document.getElementById("nav-bar");
const nav = document.querySelector("#nav-bar nav");
const themeSelect = document.getElementById("theme-select");

let cursorX = window.innerWidth / 2;
let cursorY = window.innerHeight / 2;

document.addEventListener("DOMContentLoaded", () => {
	const savedTheme = localStorage.getItem("theme") || "theme-catppuccin";
	setTheme(savedTheme);
	themeSelect.value = savedTheme;

	themeSelect.addEventListener("change", (e) => {
		const theme = e.target.value;
		setTheme(theme);
	});

	listenForSearch(() => {
		showMain();
		main.scrollIntoView({ behavior: "smooth" });
	});

	const analyticsCards = document.querySelectorAll(".card");
	observeAndAnimate(analyticsCards);
});

window.addEventListener("mousemove", e => {
	cursorX = e.clientX;
	cursorY = e.clientY;
});

requestAnimationFrame(updateCursorCSS);

window.addEventListener("scroll", () => {
	if (window.scrollY > 50)
		navbar.classList.add("scrolled");
	else
		navbar.classList.remove("scrolled");
});


function setTheme(theme) {
	root.classList.remove(localStorage.getItem("theme"));
	root.classList.add(theme);
	localStorage.setItem("theme", theme);
	getColors(); // Update chart colors
}

function updateCursorCSS() {
	dots.style.maskPosition =
		`${cursorX - window.innerWidth / 2}px ${cursorY - window.innerHeight / 2}px, 0 0`;
	lines.style.maskPosition =
		`${cursorX - window.innerWidth / 2}px ${cursorY - window.innerHeight / 2}px`;

	requestAnimationFrame(updateCursorCSS);
}

function showMain() {
	// Make initially hidden content appear and give them their CSS defined style.
	main.removeAttribute("style");
	footerRoot.removeAttribute("style");
	nav.removeAttribute("style");
}
