<script>
	// Each item has a label and an onSelect function, and optionally:
	// - selected, for menus where one of the items is the current value.
	// - failed, to show the item as an error.
	// The menu closes after onSelect, unless it returns false.
	const { name, label, items, icon } = $props();

	const id = $props.id();
	let dropdown = $state();
	let button = $state();
	let open = $state(false);

	async function select(item) {
		const previousFocus = document.activeElement;

		if ((await item.onSelect()) !== false) {
			const active = document.activeElement;
			const focusLost = open && active === document.body && previousFocus?.isConnected === false;
			close(Boolean(dropdown?.contains(active) || focusLost));
		}
	}

	function close(restoreFocus = true) {
		open = false;
		if (restoreFocus) button?.focus({ preventScroll: true });
	}

	function closeIfOutside(target) {
		if (target && !dropdown.contains(target)) open = false;
	}

	function handleKey(e) {
		if (!open) return;

		if (e.key === "Escape") {
			close();
		} else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
			e.preventDefault();
			moveFocus(e.key === "ArrowDown" ? 1 : -1);
		}
	}

	function moveFocus(step) {
		const options = [...dropdown.querySelectorAll(".menu button")];
		const current = options.indexOf(document.activeElement);
		const start = current === -1 && step === -1 ? 0 : current;
		options.at((start + step) % options.length).focus();
	}
</script>

<svelte:window onclick={(e) => closeIfOutside(e.target)} onkeydown={handleKey} />

<div
	class="dropdown"
	bind:this={dropdown}
	onfocusout={(e) => closeIfOutside(e.relatedTarget)}
>
	<button
		type="button"
		class="trigger depth-1 depth1-interactive"
		class:icon
		aria-label={label === undefined ? name : `${name}: ${label}`}
		aria-haspopup="menu"
		aria-expanded={open}
		aria-controls={id}
		title={label ?? name}
		bind:this={button}
		onclick={() => (open = !open)}
	>
		{#if icon}
			{@render icon()}
		{:else}
			{label}
		{/if}
	</button>
	{#if open}
		<div {id} class="menu depth-2" role="menu" aria-label={name}>
			{#each items as item (item)}
				<button
					type="button"
					role={item.selected === undefined ? "menuitem" : "menuitemradio"}
					aria-checked={item.selected}
					class:selected={item.selected}
					class:failed={item.failed}
					onclick={() => select(item)}
				>
					{item.label}
				</button>
			{/each}
		</div>
	{/if}
</div>

<style>
	.dropdown {
		position: relative;
	}

	.trigger {
		display: block;
		box-sizing: border-box;
		max-width: 100%;
		padding: 0.6em 1.2em;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	/* Looks like the cards, but one shade lighter and with a smaller shadow. */
	.menu {
		position: absolute;
		top: calc(100% + 0.75em);
		right: 0;
		display: flex;
		flex-direction: column;
		gap: 0.25em;
		min-width: 100%;
		box-sizing: border-box;
		padding: 0.5em;
		border-radius: 0.8rem;
		background-color: var(--bg1);
		box-shadow:
			inset 0 1.25px 2px var(--bg2),
			0 2px 3px var(--bg-shadow),
			0 0 3px var(--bg-shadow);
	}

	.menu button {
		padding: 0.6em 1em;
		white-space: nowrap;
		background-color: transparent;
	}

	.menu button:hover,
	.menu button:focus-visible {
		background-color: var(--bg2);
	}

	.menu button.selected {
		color: var(--blue);
	}

	.menu button.failed {
		color: var(--red);
	}

	@media (max-width: 600px) {
		.trigger,
		.menu button {
			min-height: 44px;
		}

		.trigger {
			padding: 0.6em 0.8em;
		}

		.trigger.icon {
			display: grid;
			place-items: center;
			min-width: 44px;
			padding: 0;
		}
	}
</style>
