import assert from "node:assert/strict";
import { test } from "node:test";
import { setTimeout } from "node:timers/promises";
import { gunzipSync } from "node:zlib";
import { createServer } from "vite";

function submission(id, contestId, index, tags, extra = {}) {
	return {
		id,
		contestId,
		verdict: "OK",
		creationTimeSeconds: 1700000000 + id,
		programmingLanguage: "GNU C++20",
		problem: {
			name: `Problem ${index}`,
			contestId,
			index,
			type: "PROGRAMMING",
			rating: 1200,
			tags,
		},
		author: { participantType: "CONTESTANT" },
		...extra,
	};
}

const answer = [{
	score: 0.5,
	problem: { contestId: 999, index: "A", name: "Suggested", rating: 1200, tags: ["dp"] },
}];

async function waitForRecommendations(state) {
	// updateAnalytics starts the recommendation request asynchronously.
	for (let i = 0; i < 300 && state.loading; i++) {
		await setTimeout(10);
	}
	assert.equal(state.loading, false, "recommendation request did not finish");
	assert.equal(state.error, null);
}

test("recommendation requests", async t => {
	const server = await createServer({
		server: { middlewareMode: true, ws: false, watch: null },
		appType: "custom",
	});
	t.after(() => server.close());

	const { updateAnalytics } = await server.ssrLoadModule("/analytics.js");
	const { problemState, setRatingRange, refreshProblems } =
		await server.ssrLoadModule("/recommendation.svelte.js");
	const { solvedStats } = await server.ssrLoadModule("/chart-state.svelte.js");

	let submissions = [];
	const requests = [];

	t.mock.method(globalThis, "fetch", async (url, options) => {
		if (url.endsWith("/recommend")) {
			assert.equal(options.method, "POST");
			assert.equal(options.headers["Content-Encoding"], "gzip");
			assert.equal(options.headers["Content-Type"], "application/json");
			requests.push(JSON.parse(gunzipSync(Buffer.from(await options.body.arrayBuffer()))));
			return Response.json(answer);
		}
		if (url.endsWith("/performance"))
			return Response.json([]);
		if (url.includes("user.info?"))
			return Response.json({ status: "OK", result: [{ handle: "fixture", rating: 1400 }] });
		if (url.includes("user.status?"))
			return Response.json({ status: "OK", result: structuredClone(submissions) });
		if (url.includes("user.rating?"))
			return Response.json({ status: "OK", result: [] });
		assert.fail(`Unexpected request: ${url}`);
	});

	await t.test("excludes every accepted submission from identified special contests", async () => {
		submissions = [
			submission(1, 100, "A", ["dp"]),
			submission(2, 200, "A", ["implementation"]),
			submission(3, 200, "B", ["*special"]),
			submission(4, 300, "A", ["math"]),
			submission(5, 400, "A", ["special", "not*special"]),
			submission(6, 300, "B", ["*other"], { verdict: "WRONG_ANSWER" }),
			// A problem can have a different contest ID from the submission.
			submission(7, 500, "A", ["dp"], {
				problem: { name: "Special", contestId: 600, index: "A", tags: ["*special"] },
			}),
			submission(8, 600, "B", ["greedy"]),
			submission(9, 700, "A", ["binary search"]),
			submission(10, undefined, "A", ["*special"]),
			submission(11, undefined, "B", []),
			submission(12, 500, "B", ["graphs"]),
			submission(13, 800, "C", ["*special"], {
				contestId: undefined,
				problem: { name: "Special", contestId: 800, index: "C", tags: ["*special"] },
			}),
			submission(14, 800, "B", ["implementation"]),
			submission(15, 900, "B", ["dp"]),
			submission(16, 900, "D", ["*special"], { verdict: "WRONG_ANSWER" }),
		];

		requests.length = 0;
		await updateAnalytics("fixture", new AbortController().signal);
		await waitForRecommendations(problemState);

		assert.equal(requests.length, 1);
		assert.deepEqual(requests[0].submissions.map(sub => sub.id), [1, 5, 9, 11]);
		assert.equal(requests[0].count, 6);
		assert.equal(requests[0].lookback, 5);
		assert.deepEqual(requests[0].submissions[1].problem.tags, ["special", "not*special"]);
		assert.deepEqual(problemState.data, answer.map(rec => rec.problem));
		// The filter is only for recommendations, not the solved-problem stats.
		assert.deepEqual(solvedStats.data.map(sub => sub.id), submissions
			.filter(sub => sub.verdict === "OK").map(sub => sub.id));
	});

	await t.test("keeps the same filter when changing the recommendation rating range", async () => {
		requests.length = 0;
		setRatingRange(1600, 1800);
		refreshProblems();
		await waitForRecommendations(problemState);

		assert.equal(requests.length, 1);
		assert.deepEqual(requests[0].submissions.map(sub => sub.id), [1, 5, 9, 11]);
		assert.equal(requests[0].minRating, 1600);
		assert.equal(requests[0].maxRating, 1800);
	});

	await t.test("does not request recommendations without eligible solved problems", async () => {
		submissions = [
			submission(1, 200, "A", ["implementation"]),
			submission(2, 200, "B", ["*special"]),
		];
		requests.length = 0;
		await updateAnalytics("fixture", new AbortController().signal);
		await waitForRecommendations(problemState);

		assert.deepEqual(requests, []);
		assert.deepEqual(problemState.data, []);
	});
});
