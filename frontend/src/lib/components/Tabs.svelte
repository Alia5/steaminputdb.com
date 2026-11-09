<script lang="ts">
import { goto } from '$app/navigation';
import { page } from '$app/state';
import { onMount, type Snippet } from 'svelte';

let {
	tabs,
	activeTab = $bindable(-1)
}: {
	tabs: { title: string | Snippet; content: Snippet }[];
	activeTab?: number;
} = $props();

const uid = $props.id();
let tabContainer = $state<HTMLElement>()!;

if (activeTab <= 0) {
	activeTab = Math.max(
		0,
		// eslint-disable-next-line svelte/no-unused-svelte-ignore
		// svelte-ignore state_referenced_locally
		tabs.findIndex(
			(tab, idx) =>
				(typeof tab.title === 'string' ? tab.title.toLowerCase().replaceAll(' ', '-') : `${idx}`) ===
				page.url.searchParams.get('tab')
		)
	);
}

const initialTab = activeTab;

const scrollToTabIdx = (idx: number, behavior: 'smooth' | 'instant' = 'smooth') => {
	activeTab = idx;
	tabContainer?.scrollTo({
		left: idx * (tabContainer.clientWidth + parseFloat(getComputedStyle(tabContainer).columnGap)),
		behavior
	});
};

onMount(() => {
	tabContainer.style.removeProperty('--initial-tab');
});
</script>

<div class="tabs-root">
	<div class="tabs" role="tablist" style:--active-tab={activeTab} style:--tab-count={tabs.length}>
		{#each tabs as tab, idx (idx)}
			<button
				type="button"
				role="tab"
				id={`${uid}-tab-${idx}`}
				aria-selected={activeTab === idx}
				aria-controls={`${uid}-tabpanel-${idx}`}
				class:active={activeTab === idx}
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
		style:--initial-tab={initialTab}
		onscrollend={() => {
			const idx = Math.round(
				tabContainer.scrollLeft /
					(tabContainer.clientWidth + parseFloat(getComputedStyle(tabContainer).columnGap))
			);
			if (idx !== activeTab) {
				activeTab = idx;
			}
			const url = new URL(page.url.href);
			url.searchParams.set(
				'tab',
				typeof tabs[activeTab]!.title === 'string'
					? (tabs[activeTab]!.title as string).toLowerCase().replaceAll(' ', '-')
					: `${activeTab}`
			);
			// eslint-disable-next-line svelte/no-navigation-without-resolve
			goto(url, {
				replace: true,
				reset: false,
				shallow: true
			});
		}}
	>
		{#each tabs as tab, idx (idx)}
			<div
				role="tabpanel"
				style:height={idx === activeTab
					? 'auto'
					: tabContainer
						? `${window.innerHeight - document.documentElement.scrollHeight + tabContainer.clientHeight}px`
						: 'auto'}
				id={`${uid}-tabpanel-${idx}`}
				aria-labelledby={`${uid}-tab-${idx}`}
				aria-hidden={activeTab !== idx}
				inert={activeTab !== idx}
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
	overflow-wrap: anywhere;
}

.tabs {
	position: relative;
	isolation: isolate;
	display: grid;
	grid-auto-flow: column;
	grid-auto-columns: minmax(0, 1fr);
	gap: 1em;
	&::after {
		content: '';
		position: absolute;
		top: 0;
		height: 100%;
		width: calc((100% - (var(--tab-count) - 1) * 1em) / var(--tab-count));
		left: calc(var(--active-tab) * (100% + 1em) / var(--tab-count));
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
	column-gap: 1em;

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
		translate: calc(-1 * var(--initial-tab, 0) * (100% + 1em));
	}
}
</style>
