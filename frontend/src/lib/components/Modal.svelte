<script lang="ts">
import { beforeNavigate } from '$app/navigation';
import type { SwipeEndEventDetail } from '@svelte-put/swipeable';
import { tick, untrack, type Snippet } from 'svelte';
import { fade } from 'svelte/transition';
let {
	open = $bindable(false),
	dialog = $bindable<HTMLDialogElement>(),
	// eslint-disable-next-line no-useless-assignment
	slide_touch = $bindable(true),
	native = true,
	canClose = true,
	onClose = $bindable(() => {}),
	onOpen,
	children,
	...props
}: {
	open?: boolean;
	dialog?: HTMLDialogElement;
	slide_touch?: boolean;
	native?: boolean;
	canClose?: boolean;
	onClose?: () => void;
	onOpen?: () => void;
	children?: Snippet;
	'--background'?: string;
	'--backdrop-filter'?: string;
	'--background-opacity'?: `${number}%`;
	'--background-opacity-multi'?: `${number}`;
} = $props();

let scrim_opa_multi = $derived(Number(props['--background-opacity-multi'] ?? 1));

export function show() {
	open = true;
}
export function close() {
	if (!canClose) {
		return;
	}
	open = false;
}
export function toggle() {
	open = !open;
}
$effect(() => {
	if (open) {
		untrack(() => onOpen?.());
		return;
	}
	onClose();
});

$effect(() => {
	if (!native) {
		return;
	}
	if (open) {
		if (!dialog) {
			void tick().then(() => {
				dialog?.showModal();
			});
			return;
		}
		dialog.showModal();
	} else {
		if (!dialog) {
			return;
		}
		dialog.onanimationend = () => {
			dialog?.close();
			dialog!.onanimationend = null;
		};
	}
});

export function swipeend(e: CustomEvent<SwipeEndEventDetail>) {
	const { passThreshold } = e.detail;
	if (passThreshold) {
		close();
	}
}

export function setScrimOpacityMulti(multi: number) {
	scrim_opa_multi = multi;
}

beforeNavigate(async () => {
	open = false;
});

const onkeydown = (event: KeyboardEvent) => {
	if (!canClose) {
		return;
	}
	if (event.code === 'Escape') {
		open = false;
	}
};
</script>

<svelte:window onkeydown={onkeydown} />

{#if open}
	<dialog
		bind:this={dialog}
		style:--background-opacity-multi={scrim_opa_multi}
		id="modal"
		open={native ? dialog?.open : open}
		{...props}
		transition:fade={{ duration: 196 }}
	>
		<button onclick={close} aria-label="modal-backdrop" style={native ? '' : 'z-index: -1000;'}></button>
		{@render children?.()}
	</dialog>
{/if}

<style lang="postcss">
dialog[open] {
	position: fixed;
	inset: 0;
	z-index: 1000;
	width: 100%;
	height: 100%;
	max-width: 100svw;
	max-height: 100svh;
	border: none;
	background: transparent;
	isolation: unset;
	&::after {
		content: '';
		transition: none;
		position: absolute;
		pointer-events: none;
		inset: 0;
		z-index: -1;
		opacity: var(--background-opacity-multi, 1);
		backdrop-filter: var(--backdrop-filter, none);
		background: var(
			--background,
			linear-gradient(
				color-mix(in srgb, transparent, rgb(32, 25, 47) var(--background-opacity, 80%)),
				color-mix(in srgb, transparent, rgb(7, 4, 11) var(--background-opacity, 95%))
			)
		);
	}
}
button {
	-webkit-tap-highlight-color: transparent;
	border: none;
	border-radius: 0;
	position: absolute;
	inset: 0;
	padding: 0;
	opacity: 0;
	box-shadow: none;
	z-index: -1000;
}
</style>
