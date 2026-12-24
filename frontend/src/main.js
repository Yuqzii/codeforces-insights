import { observeAndAnimate } from "./entrance-anim.js";
import { searchFromURL, searchUser } from "./search.js";
import { mount } from "svelte";
import { search } from "./search-state.svelte.js";
import NavBar from "./components/NavBar.svelte";
import Footer from "./components/Footer.svelte";
import Hero from "./components/Hero.svelte";
import AnalyticsSection from "./components/AnalyticsSection.svelte";
import PracticeSection from "./components/PracticeSection.svelte";

const main = document.querySelector("main");

const navRoot = document.getElementById("nav-root");
mount(NavBar, {
	target: navRoot,
	props: { onSearch: handle => searchUser(handle) },
});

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

document.addEventListener("DOMContentLoaded", () => {
	searchFromURL(revealMain);

	const analyticsCards = document.querySelectorAll(".card");
	observeAndAnimate(analyticsCards);
});

function revealMain() {
	// Make initially hidden content appear and give them their CSS defined style.
	main.removeAttribute("style");
	footerRoot.removeAttribute("style");
	search.revealed = true;

	main.scrollIntoView({ behavior: "smooth" });
}
