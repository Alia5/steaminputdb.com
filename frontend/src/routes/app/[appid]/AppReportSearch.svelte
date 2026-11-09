<script lang="ts">
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client.js';
import type { components } from '#lib/api/openapi.js';
import { PAGE_SIZE } from '#lib/api/searchReports.js';
import SC2 from '#lib/assets/SC2_Googley.svg.svelte';
import { intersectionObserver } from '#lib/attachments/intersectionObserver.svelte.js';
import UserReport from '#lib/components/report/UserReport.svelte';
import ReportSearchForm from '#lib/components/search/reportsearchform.svelte';
import Spinner from '#lib/components/Spinner.svelte';
import { log } from '#lib/log.js';
import { statusCodeNames } from '#lib/statuscodes.js';
import { deserialize } from '$app/forms';
import { afterNavigate, beforeNavigate } from '$app/navigation';
import { page } from '$app/state';
import { onMount } from 'svelte';
import { cubicIn, cubicInOut, cubicOut } from 'svelte/easing';
import { fade, slide } from 'svelte/transition';
import type { PageProps } from './$types';

let {
	data,
	loading = $bindable(false),
	// eslint-disable-next-line no-useless-assignment
	showBackToTop = $bindable(false),
	playerInfoMap = $bindable(),
	results = $bindable()
}: {
	data: PageProps['data'];
	loading?: boolean;
	showBackToTop: boolean;
	playerInfoMap: Record<string, components['schemas']['UserInfoResponse']>;
	results: PageProps['data']['reports'];
} = $props();

let eyes = $state<{
	left: HTMLElement;
	right: HTMLElement;
}>({
	left: undefined!,
	right: undefined!
})!;
const findEyes = () => {
	const group = document.querySelector('#sc2>*>svg>g>:last-child');
	if (!group) {
		return;
	}
	eyes.left = group.children[0] as HTMLElement;
	eyes.right = group.children[1] as HTMLElement;
};

let form = $state<HTMLFormElement>()!;
let searchError = $derived(data.searchError);
let infoAppIdMap = $derived<Record<number, components['schemas']['AppItem']>>(
	data.appInfo?.app_id
		? { [data.appInfo.app_id]: data.appInfo as components['schemas']['AppItem'] }
		: {}
);
let formValues = $state(
	Array.from(page.url.searchParams).reduce((acc, [key, value]) => {
		return Object.assign(acc, { [key]: value });
	}, {})
);

let loadingMore = $state(false);
const loadMore = async () => {
	if (!results?.items) {
		log.error('No results to load more for');
		return;
	}
	if (loadingMore) {
		return;
	}
	if (!page.params.appid) {
		return;
	}

	loadingMore = true;
	const searchParams = page.url.searchParams as URLSearchParams;
	searchParams.set('page', `${Math.floor(results.items.length / PAGE_SIZE) + 1}`);
	try {
		const response = await fetch('?/searchReports', {
			method: 'POST',
			body: searchParams
		});
		const res = deserialize(await response.text());
		if (res.type !== 'success') {
			throw res;
		}
		results.items = results.items
			.concat(
				(
					res.data as ResponseVariantByKey<
						ResponseData<'GET', '/v1/userreport/app/{app_id}'>,
						'items'
					>
				)?.items ?? []
			)
			.filter((item, index, self) => index === self.findIndex((i) => i.id === item.id));
	} catch (e) {
		log.error('Error loading more results', 'error', e);
	}
	loadingMore = false;
};

beforeNavigate((event) => {
	if (event.shallow && event.type === 'goto') {
		if (results === undefined) {
			loading = true;
			results = { items: [], total: 0 };
			loadMore().finally(() => (loading = false));
		}
		return;
	}

	if (event.type == 'form') {
		loading = true;
	}
});

afterNavigate(({ shallow, type }) => {
	if (shallow && type === 'goto') {
		return;
	}

	loading = false;
});

onMount(() => {
	findEyes();
});

const showMoreOptions = $derived.by(() => {
	return data.userInfo?.steam_input_db_info?.is_admin || data.userInfo?.steam_input_db_info?.trusted_mod;
});
</script>

<svelte:window
	onmousemove={(e) => {
		if (!eyes || !eyes.left || !eyes.right) {
			return;
		}
		Object.values(eyes).forEach((eye, idx) => {
			const rect = eye.getBoundingClientRect();
			const eyeX = rect.left + rect.width / 2;
			const eyeY = rect.top + rect.height / 2;
			const deltaX = e.clientX - eyeX;
			const deltaY = e.clientY - eyeY;
			const angle = Math.atan2(deltaY, deltaX);
			const distance = Math.min(16, Math.hypot(deltaX, deltaY) / 2);
			const translateX = Math.cos(angle) * distance * (searchError ? (idx === 0 ? 1 : -1) : 1);
			const translateY = Math.sin(angle) * distance * (searchError ? (idx === 0 ? -1 : 1) : 1);
			eye.style.transform = `translate(${translateX}px, ${translateY}px)`;
		});
	}}
	onscroll={() => {
		showBackToTop = window.scrollY > window.innerHeight;
	}}
/>

<search>
	<ReportSearchForm
		bind:form={form}
		disabled={loading}
		method="GET"
		scope="app"
		bind:values={formValues}
		submitOnChange={true}
		showTotalCount={results?.total}
	/>
	<div class="results">
		{#if loading}
			<div
				class="loading"
				in:fade|global={{ duration: 196, easing: cubicOut }}
				out:fade|global={{ duration: 196, easing: cubicIn }}
			>
				<Spinner size="12em" />
			</div>
		{/if}
		{#if !loading && (searchError || (results?.items?.length ?? 0) == 0)}
			<div
				id="sc2"
				class={searchError ? 'error' : ''}
				in:fade|global={{ duration: 196, easing: cubicOut }}
				out:fade|global={{ duration: 196, easing: cubicIn }}
				onintrostartcapture={findEyes}
			>
				{#if !searchError}
					<span>No reports found</span>
				{/if}
				{#if searchError}
					{#if searchError.status}
						<h2>
							{searchError.status}
							{#if statusCodeNames[searchError.status] && statusCodeNames[searchError.status] !== searchError?.message}
								{statusCodeNames[searchError.status]}
							{/if}
						</h2>
					{/if}
					<span>{searchError?.message ?? 'An unknown error occurred'}</span>
				{/if}
				<SC2
					height="100%"
					--eyes-color="black"
					--eyes-white-color="var(--text-color-dark)"
					--eyes-border-color="light-dark(var(--text-color-light), transparent)"
				/>
			</div>
		{/if}
		{#if !searchError}
			<div class="list" transition:fade={{ duration: 196, easing: cubicInOut }}>
				{#each results?.items ?? [] as item (item.id)}
					<div
						class="card glass"
						style:opacity={loading ? 0.5 : 1}
						transition:slide={{ duration: 196 }}
					>
						<UserReport
							displayUser={true}
							bind:playerInfoMap={playerInfoMap}
							infoAppIdMap={infoAppIdMap}
							userReport={item}
							displayState={showMoreOptions ||
								(!!item.steam_user_id && item.steam_user_id === data.userInfo?.steamid)}
							displayApprove={showMoreOptions}
							displayDeleteButton={showMoreOptions}
						/>
					</div>
				{/each}
				{#if (results?.items?.length ?? 0) < (results?.total ?? 0)}
					<div
						id="load-more-trigger"
						{@attach intersectionObserver(() => {
							loadMore();
						})}
					>
						<Spinner size="12em" />
					</div>
				{/if}
			</div>
		{/if}
	</div>
</search>

<style lang="postcss">
search {
	display: grid;
	place-self: center;
	grid-template-rows: min-content auto;
	gap: 1em;
	place-items: center;
	width: 100%;

	& > :first-child {
		width: 100%;
	}
	margin-top: 1em;
}

.results {
	display: grid;
	place-items: center;
	width: 100%;
	grid-template-columns: auto;
	grid-template-rows: 1fr;
	padding: 1em 0;
	height: 100%;

	& > * {
		grid-row: 1;
		grid-column: 1;
	}
}

#sc2 {
	filter: drop-shadow(0px 0.25em 0.2em var(--shadow-color));
	width: 100%;
	display: grid;
	place-items: center;
	padding: 0.5em;
	gap: 1em;

	:global(svg) {
		max-height: 26em;
		max-width: min(100%, 26em);
		margin-bottom: auto;
	}

	@media (any-pointer: coarse) {
		:global(ellipse) {
			transition: transform calc(var(--transition-duration) * 2) var(--default-ease);
		}
	}

	& span {
		color: var(--highlight-color);
		font-size: 2em;
		font-weight: bold;
	}

	&.error {
		:global(svg) {
			transform: rotate(180deg);
		}

		:global(#qam),
		:global(#pad_r),
		:global(#y),
		:global(#x) {
			display: none;
		}

		:global(#logo_overlay) {
			fill: var(--background-color);
		}

		:global(#dpad) {
			transform: rotate(3deg);
			transform-origin: 25% 25%;
			translate: -0.1em 0.1em;
		}

		h2 {
			color: var(--highlight-color);
			font-size: 2em;
		}

		& span {
			color: var(--text-color);
			font-size: 1.4em;
			font-weight: bold;
		}
	}
}

.results .list {
	width: 100%;
	display: grid;
	position: relative;
	isolation: isolate;
	gap: 1em;

	& #load-more-trigger {
		justify-self: center;
		padding: 2em 1em;
		overflow: hidden;
	}
}

.loading {
	align-self: baseline;
	z-index: 1;
}
</style>
