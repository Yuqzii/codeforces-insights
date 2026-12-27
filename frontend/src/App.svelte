<script>
	import { onMount } from "svelte";
	import { loadSession, readLoginResult } from "./auth.svelte.js";
	import HomePage from "./components/HomePage.svelte";

	onMount(() => {
		readLoginResult();
		loadSession();
	});
</script>

<HomePage />
