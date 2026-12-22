import esbuild from "esbuild";
import { buildOptions, copyAssets } from "./esbuild-common.js";

esbuild.build({
	...buildOptions("https://api.cf-insights.org"),
	minify: true,
}).then(() => copyAssets()).catch(() => process.exit(1));
