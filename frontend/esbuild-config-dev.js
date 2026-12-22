import esbuild from "esbuild";
import chokidar from "chokidar";
import { buildOptions, copyAssets, publicDir } from "./esbuild-common.js";

function tryCopy(filepath, attempts = 0) {
	try {
		copyAssets(filepath);
	} catch (err) {
		if (err.code === "ENOENT" && attempts < 5) {
			// Retry after a short delay
			setTimeout(() => tryCopy(filepath, attempts + 1), attempts * 50);
		} else {
			console.error("Copy failed:", err);
		}
	}
}

console.log("Copying", publicDir);
copyAssets();

const watcher = chokidar.watch(publicDir, {
	ignoreInitial: true,
	// Mounts without file-change notifications need polling, as gaze did
	usePolling: true,
});
for (const event of ["add", "change"]) {
	watcher.on(event, (filepath) => {
		console.log(`${filepath} was ${event === "add" ? "added" : "changed"}`);
		tryCopy(filepath);
	});
}

async function start() {
	const ctx = await esbuild.context({
		...buildOptions("/api"),
		sourcemap: true,
		minify: false,
	});

	await ctx.watch();
	console.log("[esbuild] Watching for changes");

	const shutdown = async () => {
		console.log("Stopping esbuild");
		await watcher.close();
		await ctx.dispose();
		process.exit(0);
	};

	process.on("SIGINT", shutdown);
	process.on("SIGTERM", shutdown);
}

start()
