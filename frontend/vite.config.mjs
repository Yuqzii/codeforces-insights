import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";

export default defineConfig(({ command }) => {
	const defaultApiUrl = command === "serve" ? "/api" : "https://api.cf-insights.org";

	return {
		root: "src",
		build: {
			outDir: "../dist",
			emptyOutDir: true,
		},
		define: {
			"process.env.API_URL": JSON.stringify(process.env.API_URL || defaultApiUrl),
		},
		server: {
			host: true,
			port: 3000,
			strictPort: true,
			// Mounts without file-change notifications need polling
			watch: { usePolling: true },
		},
		plugins: [svelte()],
	};
});
