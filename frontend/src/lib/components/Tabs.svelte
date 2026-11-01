<script lang="ts">
import type { Snippet } from 'svelte';
import { onMount } from 'svelte';

let {
	tabs,
	activeTab = $bindable(0)
}: {
	tabs: { title: string | Snippet; content: Snippet }[];
	activeTab?: number;
} = $props();

const uid = $props.id();
let tabContainer = $state<HTMLElement>()!;
let panelHeights = $state<number[]>([]);

const scrollToTabIdx = (idx: number, behavior: 'smooth' | 'instant' = 'smooth') => {
	tabContainer.scrollTo({
		left: idx * tabContainer.clientWidth,
		behavior
	});
};

onMount(() => {
	scrollToTabIdx(activeTab, 'instant');
});
</script>

<div class="tabs-root">
	<div class="tabs" role="tablist">
		{#each tabs as tab, idx (idx)}
			<button
				type="button"
				role="tab"
				id={`${uid}-tab-${idx}`}
				aria-selected={activeTab === idx}
				aria-controls={`${uid}-tabpanel-${idx}`}
				class:is-active={activeTab === idx}
				onclick={() => scrollToTabIdx(idx)}
			>
				{#if typeof tab.title === 'string'}
					{tab.title}
				{:else}
					{@render tab.title()}
				{/if}
			</button>
		{/each}
	</div>
	<div
		class="tab-content"
		bind:this={tabContainer}
		style:height={panelHeights[activeTab] ? `${panelHeights[activeTab]}px` : undefined}
		onscroll={() => (activeTab = Math.round(tabContainer.scrollLeft / tabContainer.clientWidth))}
	>
		{#each tabs as tab, idx (idx)}
			<div
				role="tabpanel"
				id={`${uid}-tabpanel-${idx}`}
				aria-labelledby={`${uid}-tab-${idx}`}
				aria-hidden={activeTab !== idx}
				inert={activeTab !== idx}
				bind:clientHeight={panelHeights[idx]}
			>
				{@render tab.content()}
			</div>
		{/each}
	</div>
</div>

<style lang="postcss">
.tabs-root {
	display: grid;
	width: 100%;
	min-width: 0;
}

button {
	font-weight: bold;
	padding: 0.5em 1em;
	width: 100%;
	&.is-active {
		anchor-name: --active-tab;
	}
}

.tabs {
	position: relative;
	isolation: isolate;
	display: grid;
	grid-auto-flow: column;
	grid-auto-columns: 1fr;
	gap: 1em;
	&::after {
		content: '';
		position: absolute;
		position-anchor: --active-tab;
		top: anchor(top);
		left: anchor(left);
		width: anchor-size(width);
		height: anchor-size(height);
		background: var(--color-primary);
		opacity: 0.5;
		border-radius: 100svw;
		z-index: -1;
		transition:
			left calc(var(--transition-duration) * 1.5) var(--default-ease),
			width calc(var(--transition-duration) * 1) ease-in-out;
	}
}

.tab-content {
	display: grid;
	grid-auto-flow: column;
	grid-auto-columns: 100%;
	align-items: start;
	width: 100%;
	overflow-x: scroll;
	overflow-y: hidden;
	scroll-snap-type: x mandatory;
	overscroll-behavior-x: contain;
	scrollbar-width: none;
	&::-webkit-scrollbar {
		display: none;
	}

	& > * {
		min-width: 0;
		scroll-snap-align: start;
		scroll-snap-stop: always;
	}
}
</style>
