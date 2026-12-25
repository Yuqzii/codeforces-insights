export function observeAndAnimate(node) {
	const observer = new IntersectionObserver(([entry]) => {
		if (!entry.isIntersecting)
			return;

		entry.target.classList.add("fade-in");

		entry.target.addEventListener("animationend", () => {
			entry.target.classList.remove("fade-in");
			entry.target.style.opacity = 1;
		}, { once: true });

		observer.unobserve(entry.target);
	});

	observer.observe(node);
	return () => observer.disconnect();
}
