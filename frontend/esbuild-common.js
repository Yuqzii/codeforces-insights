import fs from "fs";
import path from "path";

export const publicDir = "public";
export const outDir = "dist";

export function buildOptions(defaultApiUrl) {
	return {
		entryPoints: ["src/main.js", "src/style/style.css"],
		bundle: true,
		platform: "browser",
		outdir: outDir,
		loader: {
			".html": "text",
		},
		define: {
			"process.env.API_URL": JSON.stringify(process.env.API_URL || defaultApiUrl)
		},
	};
}

// Copies the static files in public into dist, or only the given file.
export function copyAssets(filepath = publicDir) {
	const dest = path.join(outDir, path.relative(publicDir, filepath));
	fs.mkdirSync(path.dirname(dest), { recursive: true });
	fs.cpSync(filepath, dest, { recursive: true });
}
