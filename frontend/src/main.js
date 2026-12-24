import { observeAndAnimate } from "./entrance-anim.js";
import { listenForSearch, searchUser } from "./search.js";
import { mount } from "svelte";
import { getColors } from "./chart-state.svelte.js";
import Footer from "./components/Footer.svelte";
import Hero from "./components/Hero.svelte";
import AnalyticsSection from "./components/AnalyticsSection.svelte";
import PracticeSection from "./components/PracticeSection.svelte";

const root = document.documentElement;
const main = document.querySelector("main");

const heroRoot = document.getElementById("hero-root");
mount(Hero, {
	target: heroRoot,
	props: { onSearch: handle => searchUser(handle, revealMain) },
});

const footerRoot = document.getElementById("footer-root");
mount(Footer, { target: footerRoot });

const analyticsRoot = document.getElementById("analytics-root");
mount(AnalyticsSection, { target: analyticsRoot });

const practiceRoot = document.getElementById("practice-root");
mount(PracticeSection, { target: practiceRoot });

const navbar = document.getElementById("nav-bar");
const nav = document.querySelector("#nav-bar nav");
const themeSelect = document.getElementById("theme-select");

document.addEventListener("DOMContentLoaded", () => {
	const savedTheme = localStorage.getItem("theme") || "theme-catppuccin";
	setTheme(savedTheme);
	themeSelect.value = savedTheme;

	themeSelect.addEventListener("change", (e) => {
		const theme = e.target.value;
		setTheme(theme);
	});

	listenForSearch(revealMain);

	const analyticsCards = document.querySelectorAll(".card");
	observeAndAnimate(analyticsCards);
});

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

function revealMain() {
	// Make initially hidden content appear and give them their CSS defined style.
	main.removeAttribute("style");
	footerRoot.removeAttribute("style");
	nav.removeAttribute("style");

	main.scrollIntoView({ behavior: "smooth" });
}
