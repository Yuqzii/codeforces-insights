export class RequestState {
	data = $state.raw(null);
	loading = $state(null);
	error = $state(null);
	#transform;

	constructor(transform = data => data) {
		this.#transform = transform;
	}

	start() {
		this.loading = true;
		this.error = null;
	}

	succeed(data) {
		this.data = this.#transform(data);
		this.loading = false;
	}

	fail(err) {
		this.error = err;
		this.loading = false;
	}

	reset() {
		this.data = null;
		this.loading = false;
		this.error = null;
	}
}

// Shows the progress and result of a request in state, unless it is aborted.
export async function track(state, promise, signal) {
	state.start();
	try {
		const data = await promise;
		if (!signal.aborted) state.succeed(data);
	} catch (err) {
		if (!signal.aborted) state.fail(err);
	}
}
