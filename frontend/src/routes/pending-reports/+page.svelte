<script lang="ts">
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client.js';
import type { components } from '#lib/api/openapi';
import { PAGE_SIZE } from '#lib/api/searchReports.js';
import SC2 from '#lib/assets/SC2_Googley.svg.svelte';
import { intersectionObserver } from '#lib/attachments/intersectionObserver.svelte.js';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import UserReport from '#lib/components/report/UserReport.svelte';
import Spinner from '#lib/components/Spinner.svelte';
import { log } from '#lib/log.js';
import { statusCodeNames } from '#lib/statuscodes.js';
import { deserialize } from '$app/forms';
import { onMount } from 'svelte';
import { cubicIn, cubicInOut, cubicOut } from 'svelte/easing';
import { fade, fly, slide } from 'svelte/transition';
import IcoArrowUp from '~icons/mdi/arrow-up';
import type { PageProps } from './$types';

let { data }: PageProps = $props();

let showBackToTop = $state(false);

// svelte-ignore state_referenced_locally
// eslint-disable-next-line svelte/prefer-writable-derived
let results = $state(data?.reports);
$effect(() => {
	results = data?.reports;
});

let searchError = $derived(data.searchError);

let playerInfoMap = $state<Record<string, components['schemas']['UserInfoResponse']>>({});
let infoAppIdMap = $state<Record<number, components['schemas']['AppItem']>>({});

$effect(() => {
	(results?.items ?? []).forEach((report) => {
		if (!report.steam_user_id) {
			return;
		}
		if (playerInfoMap[report.steam_user_id]) {
			return;
		}
		const idCopy = report.steam_user_id;
		playerInfoMap[idCopy] = {
			steamid: idCopy
		} as components['schemas']['UserInfoResponse'];
		const fields = new FormData();
		fields.set('user_id', idCopy);
		fetch('?/userinfo', {
			method: 'POST',
			body: fields
		})
			.then(async (response) => {
				const resp = deserialize(await response.text());
				if (resp.type !== 'success') {
					log.error('Error fetching user info', 'user_id', idCopy, 'error', resp);
					return;
				}
				if (!resp.data) {
					log.error('No data in response when fetching user info', 'user_id', idCopy);
					return;
				}
				playerInfoMap[idCopy] = resp.data as components['schemas']['UserInfoResponse'];
			})
			.catch((err) => {
				log.error('Error fetching user info', 'user_id', idCopy, 'error', err);
				delete playerInfoMap[idCopy];
			});
	});
});

$effect(() => {
	(results?.items ?? []).forEach((report) => {
		if (!report.app_id) {
			return;
		}
		if (infoAppIdMap[report.app_id]) {
			return;
		}
		const idCopy = report.app_id;
		infoAppIdMap[idCopy] = {
			app_id: idCopy
		} as components['schemas']['AppItem'];
		const fields = new FormData();
		fields.set('app_id', `${idCopy}`);
		fetch('?/appinfo', {
			method: 'POST',
			body: fields
		})
			.then(async (response) => {
				const resp = deserialize(await response.text());
				if (resp.type !== 'success') {
					log.error('Error fetching store info', 'appid', idCopy, 'error', resp);
					return;
				}
				if (!resp.data) {
					log.error('No data in response when fetching store info', 'appid', idCopy);
					return;
				}
				infoAppIdMap[idCopy] = resp.data as components['schemas']['AppItem'];
			})
			.catch((err) => {
				log.error('Error fetching store info', 'appid', idCopy, 'error', err);
				delete infoAppIdMap[idCopy];
			});
	});
});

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

let loadingMore = $state(false);
const loadMore = async () => {
	if (!results?.items) {
		log.error('No results to load more for');
		return;
	}
	if (loadingMore) {
		return;
	}

	loadingMore = true;
	const fields = new FormData();
	fields.set('page', `${Math.floor(results.items.length / PAGE_SIZE) + 1}`);
	try {
		const response = await fetch('?/searchReports', {
			method: 'POST',
			body: fields
		});
		const res = deserialize(await response.text());
		if (res.type !== 'success') {
			throw res;
		}
		results.items = results.items
			.concat(
				(res.data as ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/pending'>, 'items'>)
					?.items ?? []
			)
			.filter((item, index, self) => index === self.findIndex((i) => i.id === item.id));
	} catch (e) {
		log.error('Error loading more results', 'error', e);
	}
	loadingMore = false;
};

onMount(() => {
	findEyes();
});
</script>

<svelte:head>
	<title>SteamInputDB | Pending reports</title>
	<meta name="robots" content="noindex" />
</svelte:head>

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

<main>
	<div>
		<h1>Pending reports</h1>
		<div class="results">
			{#if searchError || (results?.items?.length ?? 0) == 0}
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
						<div class="card glass" transition:slide={{ duration: 196 }}>
							<UserReport
								displayApprove={true}
								displayUser={true}
								bind:playerInfoMap={playerInfoMap}
								displayGame
								bind:infoAppIdMap={infoAppIdMap}
								userReport={item}
								displayState={true}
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

		{#if showBackToTop}
			<button
				out:fade={{ duration: 196, easing: cubicIn }}
				in:fly={{ y: '2dvh', duration: 196, easing: cubicOut }}
				id="back-to-top"
				{@attach tooltip({ content: 'Back to top' })}
				onclick={() => window.scrollTo({ top: 0, behavior: 'smooth' })}
			>
				<IcoArrowUp style="width: 1.5em;" />
			</button>
		{/if}
	</div>
</main>

<style lang="postcss">
main {
	position: relative;
	isolation: isolate;
	display: grid;
	padding: 1em;
	width: 100%;
	overflow: clip;
	& > :first-child {
		display: grid;
		place-self: baseline center;
		gap: 1em;
		place-items: center;
		min-width: 50%;
		--max-width: 1440px;
		max-width: min(100%, var(--max-width));
		width: 100%;
		isolation: isolate;
	}
	:global(#back-to-top) {
		position: fixed;
		bottom: 2dvh;
		right: 2dvw;
		border-radius: 100dvh;
		aspect-ratio: 1/1;
		padding: 1em;
		background:
			linear-gradient(
				215deg,
				color-mix(in srgb, var(--card-color), transparent 75%) 0%,
				color-mix(in srgb, var(--card-color), transparent 90%) 70%
			),
			var(--bg-noise-transparent);
		background-color: color-mix(in srgb, var(--color-primary), transparent 20%);
	}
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
</style>
