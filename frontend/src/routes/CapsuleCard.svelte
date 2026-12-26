<script lang="ts">
import type { components } from '#lib/api/openapi';
import { assetUrlBase } from '#lib/steamapi/const.js';
import { resolve } from '$app/paths';
import type { Snippet } from 'svelte';
import { cubicInOut, cubicOut } from 'svelte/easing';
import { fade } from 'svelte/transition';

const {
	path,
	assets,
	children
}: {
	path: string;
	assets?: components['schemas']['StoreItem_Assets'];
	children: Snippet;
} = $props();

const capsuleUrl = $derived(
	assets?.asset_url_format
		? `${assetUrlBase}${assets.asset_url_format.replace(
				'${FILENAME}',
				assets.library_capsule_2x || assets.library_capsule || 'undefined'
			)}`
		: undefined
);
</script>

<a
	class="plain card"
	href={resolve(path as '/')}
	transition:fade|global={{ duration: 196, easing: cubicInOut }}
>
	<div class="thumb">
		{#if capsuleUrl}
			<picture transition:fade={{ duration: 196, easing: cubicOut }}>
				<enhanced:img src={capsuleUrl} alt="Thumbnail" height="100%"></enhanced:img>
			</picture>
		{/if}
	</div>
	<div class="info">
		{@render children()}
	</div>
</a>

<style lang="postcss">
.thumb {
	aspect-ratio: 2 / 3;
	width: 100%;
	height: fit-content;
	overflow: hidden;

	& picture,
	& :global(img) {
		object-fit: cover;
		object-position: center;
		width: 100%;
		height: auto;
		overflow: hidden;
	}

	& picture {
		isolation: isolate;
		position: relative;
	}

	z-index: -1;
	isolation: isolate;
	display: grid;
	background: linear-gradient(rgb(128 128 1280 / 0.2), rgb(128 128 128 / 0.8));
}

a {
	overflow: clip;
	display: grid;
	grid-template-areas: 'stack';
	padding: 0;
	isolation: isolate;
	color: var(--text-color);
	color: var(--text-color-dark);

	&:hover,
	&:focus-visible {
		outline: 2px solid var(--color-primary);
		box-shadow: 0 0 1.3em -0.4em var(--color-primary);
	}

	& > * {
		grid-area: stack;
	}
}

.info {
	overflow: clip;
	overflow-clip-margin: 1em;
	width: 100%;
	height: 100%;
	display: grid;
	grid-template-rows: min-content min-content 1fr min-content;
	padding: 1em;
	font-size: 1.2em;
	position: relative;
	font-size: 1.1em;
	font-weight: 500;

	&::before {
		content: '';
		position: absolute;
		inset: -1em;
		background: linear-gradient(180deg, rgba(15, 1, 26, 0.897), transparent 50%, transparent);
		z-index: -1;
		mix-blend-mode: multiply;
	}

	gap: 0.5em;

	& > :global(*:not(:last-child)) {
		display: grid;
		grid-template-columns: auto auto;
		gap: 1ch;
		align-items: center;
		justify-content: start;
		width: 100%;
		filter: drop-shadow(1px 0.1em 4px rgb(0 0 0 /1)) drop-shadow(0 0 8px rgb(0 0 0 / 1));
		overflow: hidden;
		text-overflow: ellipsis;
	}

	& :global(span svg) {
		font-size: 1.2em;
	}

	& :global(strong) {
		text-overflow: ellipsis;
		overflow: hidden;
		width: 100%;
		align-self: end;
		isolation: isolate;
		position: relative;
		filter: drop-shadow(1px 0.1em 4px rgb(0 0 0 /1)) drop-shadow(0 0 8px rgb(0 0 0 / 1));
	}

	& > :global(:last-child) {
		position: relative;
		grid-row: -2 / -1;
		grid-column: 1 / -1;
		align-self: end;
		display: grid;
	}

	& > :global(:last-child)::before {
		content: '';
		position: absolute;
		inset: -1em;
		background: linear-gradient(180deg, transparent, rgba(10, 1, 20, 0.24) 10%, rgba(15, 1, 26, 0.758));
		z-index: -1;
		mix-blend-mode: multiply;
	}
}
</style>
