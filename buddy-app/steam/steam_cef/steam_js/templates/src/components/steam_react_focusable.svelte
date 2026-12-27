<script lang="ts" module>
import type { ReactDOM as ReactDOMModule, React as ReactModule } from '$lib/steam_react';
import { findJSModule, findJSModuleExport, getReactFiber, patchReactFiber } from '$lib/steam_react';

const React = findJSModule<ReactModule>((m) => {
	return m.createElement && m.Fragment && m.Component;
});
if (!React) {
	console.error('React not found');
}
const ReactDOM = findJSModule<ReactDOMModule>((m) => {
	return m.createPortal && m.flushSync;
});
if (!ReactDOM) {
	console.error('ReactDOM not found');
}
const Focusable = findJSModuleExport((e) => {
	const str = (typeof e === 'function' ? e?.toString?.() : e?.render?.toString?.()) ?? '';
	return /flow-children/.test(str) && /onActivate/.test(str) && /focusClassName/.test(str);
});
if (!Focusable) {
	console.error('Focusable not found');
}
</script>

<script lang="ts">
import { onMount, tick, type Snippet } from 'svelte';
import type { Attachment } from 'svelte/attachments';

const portalInsertIndex = Infinity;

let {
	children,
	onClick,
	flowChildren,
	noFocusRing = false,
	disabled = false,
	// eslint-disable-next-line no-useless-assignment
	focused = $bindable(),
	class: className = '',
	// eslint-disable-next-line svelte/no-unused-svelte-ignore
	// svelte-ignore custom_element_props_identifier
	...attachments
}: {
	children?: Snippet;
	onClick?: () => void;
	flowChildren?: 'row' | 'column' | 'row-reverse' | 'column-reverse' | 'grid' | 'geometric';
	noFocusRing?: boolean;
	disabled?: boolean;
	focused?: boolean;
	class?: string;
	[attachment: symbol]: Attachment;
} = $props();

const portalKey = $props.id();

let self = $state<HTMLElement>();
let content = $state<HTMLElement>();
let focusableMounted = $state(false);

// eslint-disable-next-line @typescript-eslint/no-explicit-any
let updateReactProps = $state((_: any) => {});
$effect(() => {
	const reactProps = { className, focusable: disabled ? false : undefined };
	void tick().then(() => updateReactProps?.(reactProps));
});

onMount(() => {
	if (!React || !ReactDOM || !Focusable) {
		return;
	}

	let reactAncestor = self!.parentElement;
	while (reactAncestor && !getReactFiber(reactAncestor)) {
		reactAncestor = reactAncestor.parentElement;
	}
	if (!reactAncestor) {
		console.error('React ancestor not found');
		return;
	}

	// Has to stay the same function across renders, otherwise React re-runs it and the children remount
	const focusableRef = (focusable: HTMLElement | null) => {
		focusable?.append(content!);
		focusableMounted = focusable !== null;
	};

	const BoundFocusable = () => {
		const [focusableProps, setProps] = React.useState({
			className,
			focusable: disabled ? false : undefined
		});
		updateReactProps = setProps;
		return React.createElement(Focusable, {
			...focusableProps,
			'flow-children': flowChildren,
			style: onClick ? undefined : { display: 'contents' },
			onActivate: disabled ? undefined : onClick,
			onClick: disabled ? undefined : onClick,
			noFocusRing,
			ref: focusableRef
		});
	};

	const unpatch = patchReactFiber(
		reactAncestor,
		ReactDOM.createPortal(React.createElement(BoundFocusable, {}), self!, portalKey),
		portalInsertIndex
	);

	return () => {
		unpatch?.();
	};
});
</script>

<div
	bind:this={self}
	{...attachments}
	style="display: contents;"
	onvgp_onfocus={() => {
		focused = true;
	}}
	onvgp_onblur={() => {
		focused = false;
	}}
>
	<div bind:this={content} style="display: contents;">
		{#if focusableMounted}
			{@render children?.()}
		{/if}
	</div>
</div>
