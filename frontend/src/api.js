const url = "https://codeforces.com/api/"

export const LOGIN_URL = `${process.env.API_URL}/auth/login`;

async function cfFetch(endpoint, signal) {
	try {
		const resp = await fetch(url + endpoint, { signal });
		const data = await resp.json();
		if (data.status !== "OK") throw new Error(`Codeforces not OK: ${data.comment}`);
		return data.result;
	} catch (err) {
		if (err.name !== "AbortError") console.error("Codeforces request failed:", err);
		throw err;
	}
}

// Throws an error with the status code if the backend could not handle the request.
async function checkResponse(resp, name) {
	if (resp.ok) return;
	const err = new Error(`${name} response not ok: ${await resp.text()}`);
	err.status = resp.status;
	throw err;
}

export async function getUserInfo(handle, signal) {
	const data = await cfFetch(`user.info?handles=${handle}`, signal);
	return data[0];
}

export async function getSubmissions(handle, signal) {
	return await cfFetch(`user.status?handle=${handle}`, signal);
}

export async function getRatingHistory(handle, signal) {
	return await cfFetch(`user.rating?handle=${handle}`, signal);
}

export async function getPerformance(handle, ratingHistory, signal) {
	const reqData = {
		handle: handle,
		ratingHistory: ratingHistory
	};
	const resp = await fetch(`${process.env.API_URL}/performance`, {
		method: "POST",
		body: JSON.stringify(reqData),
		signal: signal,
	});
	if (!resp.ok) throw new Error(`performance response not ok: ${await resp.text()}`);
	const data = await resp.json();
	return data;
}

// Returns the logged in user's virtual contests and the official ones after the first of them.
export async function getVirtualPerformance(signal) {
	const resp = await fetch(`${process.env.API_URL}/virtual`, { credentials: "include", signal });
	await checkResponse(resp, "virtual");
	return await resp.json();
}

// Returns the names and problems of the contests.
export async function getContests(ids, signal) {
	const resp = await fetch(`${process.env.API_URL}/contests`, {
		method: "POST",
		body: JSON.stringify({ ids }),
		signal,
	});
	await checkResponse(resp, "contests");
	return await resp.json();
}

// Returns null if the user is not logged in.
export async function getSession() {
	const resp = await fetch(`${process.env.API_URL}/auth/me`, { credentials: "include" });
	if (!resp.ok) throw new Error(`session response not ok: ${await resp.text()}`);
	return resp.status === 204 ? null : await resp.json();
}

export async function logout() {
	const resp = await fetch(`${process.env.API_URL}/auth/logout`, {
		method: "POST",
		credentials: "include",
	});
	if (!resp.ok) throw new Error(`logout response not ok: ${await resp.text()}`);
}

export async function getPercentile(rating, signal) {
	const resp = await fetch(`${process.env.API_URL}/percentile/${rating}`, { signal });
	if (!resp.ok) throw new Error(`percentile response not ok: ${await resp.text()}`);
	const data = await resp.json();
	return data;
}

export async function getRecommendedProblems(count, ratingRange, lookback, solved, signal) {
	const subs = minifySubmissions(solved);

	const reqData = {
		count: count,
		minRating: ratingRange.min,
		maxRating: ratingRange.max,
		lookback: lookback,
		submissions: subs,
	};

	const blob = new Blob([JSON.stringify(reqData)], { type: "application/json" });
	const stream = blob.stream();

	const compressed = stream.pipeThrough(new CompressionStream("gzip"));

	const resp = await fetch(`${process.env.API_URL}/recommend`, {
		method: "POST",
		headers: {
			"Content-Encoding": "gzip",
			"Content-Type": "application/json",
		},
		body: await new Response(compressed).blob(),
		signal: signal,
	});

	if (!resp.ok)
		throw new Error(`recommend response not ok: ${await resp.text()}`);

	const data = await resp.json();
	return data;
}

// Removes unnecessary properties of submissions for more efficient data transfer.
function minifySubmissions(subs) {
	const res = new Array();

	subs.forEach(sub => {
		// Only exactly what we store on the backend.
		res.push({
			id: sub.id,
			contestId: sub.contestId,
			verdict: sub.verdict,
			problem: {
				name: sub.problem.name,
				contestId: sub.problem.contestId,
				index: sub.problem.index,
				rating: sub.problem.rating,
				tags: sub.problem.tags,
			},
			author: {
				participantType: sub.author.participantType,
			},
			programmingLanguage: sub.programmingLanguage,
			creationTimeSeconds: sub.creationTimeSeconds,
		});
	});

	return res;
}
