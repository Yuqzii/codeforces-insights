const CF_API_URL = "https://codeforces.com/api/";
const API_URL = process.env.API_URL;

export const LOGIN_URL = `${API_URL}/auth/login`;

async function cfFetch(endpoint, signal) {
	try {
		const resp = await fetch(CF_API_URL + endpoint, { signal });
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
	const [user] = await cfFetch(`user.info?handles=${handle}`, signal);
	const titlePhoto = user.titlePhoto.replace(
		/^https:\/\/userpic\.codeforces\.org\//,
		"https://codeforces.com/userpic/",
	);
	return { ...user, titlePhoto };
}

export async function getSubmissions(handle, signal) {
	return await cfFetch(`user.status?handle=${handle}`, signal);
}

export async function getRatingHistory(handle, signal) {
	return await cfFetch(`user.rating?handle=${handle}`, signal);
}

export async function getPerformance(handle, ratingHistory, signal) {
	const resp = await fetch(`${API_URL}/performance`, {
		method: "POST",
		body: JSON.stringify({ handle, ratingHistory }),
		signal,
	});
	await checkResponse(resp, "performance");
	return await resp.json();
}

// Returns the logged in user's virtual contests and the official ones after the first of them.
export async function getVirtualPerformance(signal) {
	const resp = await fetch(`${API_URL}/virtual`, { credentials: "include", signal });
	await checkResponse(resp, "virtual");
	return await resp.json();
}

// Returns the names and problems of the contests.
export async function getContests(ids, signal) {
	const resp = await fetch(`${API_URL}/contests`, {
		method: "POST",
		body: JSON.stringify({ ids }),
		signal,
	});
	await checkResponse(resp, "contests");
	return await resp.json();
}

// Returns null if the user is not logged in.
export async function getSession() {
	const resp = await fetch(`${API_URL}/auth/me`, { credentials: "include" });
	await checkResponse(resp, "session");
	return resp.status === 204 ? null : await resp.json();
}

export async function logout() {
	const resp = await fetch(`${API_URL}/auth/logout`, {
		method: "POST",
		credentials: "include",
	});
	await checkResponse(resp, "logout");
}

export async function getPercentile(rating, signal) {
	const resp = await fetch(`${API_URL}/percentile/${rating}`, { signal });
	await checkResponse(resp, "percentile");
	return await resp.json();
}

export async function getRecommendedProblems(count, ratingRange, lookback, solved, signal) {
	const reqData = {
		count,
		minRating: ratingRange.min,
		maxRating: ratingRange.max,
		lookback,
		submissions: minifySubmissions(solved),
	};

	const blob = new Blob([JSON.stringify(reqData)], { type: "application/json" });
	const compressed = blob.stream().pipeThrough(new CompressionStream("gzip"));

	const resp = await fetch(`${API_URL}/recommend`, {
		method: "POST",
		headers: {
			"Content-Encoding": "gzip",
			"Content-Type": "application/json",
		},
		body: await new Response(compressed).blob(),
		signal,
	});

	await checkResponse(resp, "recommend");

	return await resp.json();
}

// Removes unnecessary properties of submissions for more efficient data transfer.
function minifySubmissions(submissions) {
	// Only exactly what we store on the backend.
	return submissions.map(sub => ({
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
	}));
}
