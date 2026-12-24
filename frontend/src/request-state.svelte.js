export class RequestState {
	data = $state.raw(null);
	loading = $state(null);
	error = $state(null);

	start() {
		this.loading = true;
		this.error = null;
	}

	succeed(data) {
		this.data = data;
		this.loading = false;
	}

	fail(err) {
		this.error = err;
		this.loading = false;
	}
};
