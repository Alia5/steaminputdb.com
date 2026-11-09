<script lang="ts">
import type { components } from '#lib/api/openapi';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import Tabs from '#lib/components/Tabs.svelte';
import { log } from '#lib/log';
import { createUserSchemaJsonLd } from '#lib/schema/user';
import { communityUrlBase } from '#lib/steamapi/const';
import { deserialize } from '$app/forms';
import { afterNavigate, goto } from '$app/navigation';
import { page } from '$app/state';
import { cubicIn, cubicOut } from 'svelte/easing';
import { SvelteURL } from 'svelte/reactivity';
import { fade, fly } from 'svelte/transition';
import IcoArrowUp from '~icons/mdi/arrow-up';
import IcoSteam from '~icons/mdi/steam';
import type { PageProps } from './$types';
import UserConfigSearch from './UserConfigSearch.svelte';
import UserReportSearch from './UserReportSearch.svelte';

let { data }: PageProps = $props();

const playerInfo = $derived(
	data.playerInfo as unknown as components['schemas']['UserInfoResponse'] | undefined
);

const pageBGURL = $derived.by(() => {
	if (!playerInfo?.profilebackground) {
		return undefined;
	}
	return `${communityUrlBase.replace('/apps/', '/')}${playerInfo.profilebackground}`;
});

let showBackToTop = $state(false);

// svelte-ignore state_referenced_locally
// eslint-disable-next-line svelte/prefer-writable-derived
let configResults = $state(data?.configs);
$effect(() => {
	configResults = data?.configs;
});

// svelte-ignore state_referenced_locally
// eslint-disable-next-line svelte/prefer-writable-derived
let reportResults = $state(data?.reports);
$effect(() => {
	reportResults = data?.reports;
});

let infoAppIdMap = $state<Record<number, components['schemas']['AppItem']>>({});

afterNavigate(() => {
	if (data.searchError) {
		const url = new SvelteURL(location.href);
		if (!url.search) {
			return;
		}
		url.search = '';
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(url, {
			replace: true,
			reset: false,
			shallow: true
		});
	}
});

$effect(() => {
	const combinedResults = [...(configResults?.items ?? []), ...(reportResults?.items ?? [])];
	combinedResults.forEach((cfg) => {
		if (!cfg.app_id) {
			return;
		}
		if (infoAppIdMap[cfg.app_id]) {
			return;
		}
		const idCopy = cfg.app_id;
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
</script>

<svelte:head>
	<title>SteamInputDB | UserProfile {playerInfo?.personaname ?? page.params.userid}</title>
	<meta property="og:site_name" content="SteamInputDB" />
	<meta property="og:type" content="website" />
	<meta property="og:url" content={page.url.href} />

	<meta property="og:title" content="SteamInputDB | {playerInfo?.personaname ?? page.params.userid} " />

	<meta
		name="description"
		content="Search for Steam Input configurations from {playerInfo?.personaname ?? page.params.userid}"
	/>
	<meta
		property="og:description"
		content="Search for Steam Input configurations from {playerInfo?.personaname ?? page.params.userid}"
	/>
	<meta name="twitter:card" content="summary_large_image" />
	<meta
		name="twitter:title"
		content="SteamInputDB | UserProfile {playerInfo?.personaname ?? page.params.userid} "
	/>
	<meta
		name="twitter:description"
		content="Search for Steam Input configurations from {playerInfo?.personaname ?? page.params.userid}"
	/>
	{#if playerInfo?.avatarfull}
		<meta property="og:image" content={playerInfo.avatarfull} />

		<meta
			property="og:image:alt"
			content="SteamInputDB | UserProfile {playerInfo?.personaname ?? page.params.userid} "
		/>

		<meta name="twitter:image" content={playerInfo.avatarfull} />

		<meta
			name="twitter:image:alt"
			content="SteamInputDB | UserProfile {playerInfo?.personaname ?? page.params.userid} "
		/>
	{/if}
	<svelte:element this={"script"} type="application/ld+json">
		{createUserSchemaJsonLd({
			userId: page.params.userid ?? '',
			personName: playerInfo?.personaname ?? page.params.userid ?? '',
			imageUrl: playerInfo?.avatarfull
		})}
	</svelte:element>
</svelte:head>

<main style={pageBGURL ? `--bg: url('${pageBGURL}')` : ''}>
	<div>
		<section class="user-header">
			<div>
				{#if playerInfo?.mini_profile_background?.movie_webm}
					<video autoplay loop muted playsinline>
						<source
							src={`${communityUrlBase.replace('/apps/', '/')}${playerInfo.mini_profile_background.movie_webm}`}
							type="video/webm"
						/>
					</video>
				{/if}
				{#if playerInfo?.avatarfull}
					<enhanced:img src={playerInfo?.avatarfull}></enhanced:img>
					{#if playerInfo?.avatarframe?.small}
						<enhanced:img
							src={`${communityUrlBase.replace('/apps/', '/')}${playerInfo.avatarframe.small}`}
							class="avatar-frame"
						></enhanced:img>
					{/if}
				{:else}
					<div></div>
				{/if}
				<h1>{playerInfo?.personaname ?? page.params.userid}</h1>
			</div>
			<div>
				<a
					href={playerInfo?.profileurl}
					class="button"
					target="_blank"
					rel="external"
					{@attach tooltip({
						content: 'View Steam profile',
						outDelay: 200,
						arrow: true,
						placement: 'bottom',
						autoPlacement: false,

						arrowFollowCursor: true
					})}
				>
					<IcoSteam style="width: 1.4em; height: 1.4em;" />
					<!-- <Icon icon="mdi:local-grocery-store" width="1.4em" height="1.4em" /> -->
				</a>
			</div>
		</section>

		{#snippet configSearch()}
			<UserConfigSearch
				data={data}
				bind:showBackToTop={showBackToTop}
				infoAppIdMap={infoAppIdMap}
				bind:results={configResults}
			/>
		{/snippet}
		{#snippet reportSearch()}
			<UserReportSearch
				data={data}
				bind:showBackToTop={showBackToTop}
				bind:infoAppIdMap={infoAppIdMap}
				bind:results={reportResults}
			/>
		{/snippet}
		<Tabs
			tabs={[
				{ title: 'Configs', content: configSearch },
				{ title: 'Reports', content: reportSearch }
			]}
		/>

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
	&::before {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		top: 0;
		height: 100dvh;
		background: var(--bg, transparent) top/cover no-repeat;
		mask: linear-gradient(0deg, transparent, white 100%);
		mask-type: alpha;
		z-index: -2;
		transition: all 0.75s ease-in-out;
	}
	& > :first-child {
		display: grid;
		place-self: baseline center;
		gap: 1em;
		place-items: center;
		min-width: 50%;
		--max-width: 1440px;
		max-width: min(100%, var(--max-width));
		isolation: isolate;
		& > :first-child {
			width: 100%;
			color: var(--text-color-dark);
		}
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

section.user-header {
	display: grid;
	width: 100%;
	gap: 1em;
	grid-template-columns: repeat(auto-fit, minmax(min(100%, 32em), auto));
	max-width: calc(100dvw -2em);
	container-type: inline-size;

	& > :first-child {
		position: relative;
		display: grid;
		grid-template-columns: minmax(min-content, 10em) auto;
		align-items: center;
		width: 100%;
		height: fit-content;
		grid-column-gap: 1em;
		grid-row-gap: 0.25em;
		padding: 1em 1.6em;
		margin-right: auto;
		overflow: hidden;
		@container (width > 1200px) {
			max-width: 40cqw;
		}

		& video {
			position: absolute;
			inset: 0;
			height: 100%;
			width: 100%;
			object-fit: cover;
			object-position: center;
			z-index: -1;
			border-radius: 1em;
			box-shadow: 0 0.25em 0.5em black;
		}

		& picture,
		& img {
			object-fit: cover;
			object-position: center;
			overflow: hidden;
			width: fit-content;
			grid-row: 1 / span 1;
			grid-column: 1 / span 1;
			min-height: 56px;
			min-width: 56px;
		}
		& .avatar-frame {
			scale: 1.2;
		}

		& > i {
			grid-row: 2 / span 1;
			grid-column: 1 / span 2;
		}

		& > :last-child {
			margin-right: auto;
			filter: drop-shadow(2px 2px 2px black) drop-shadow(0px 0px 8px black);
			text-overflow: ellipsis;
			width: 100%;
			overflow: hidden;
		}
	}
	& > :last-child {
		display: flex;
		flex-flow: row wrap;
		align-items: center;
		justify-content: end;
		justify-self: end;
		gap: 1em;

		& > a {
			white-space: nowrap;
			display: grid;
			align-items: center;
			justify-content: center;
			gap: 0.5ch;
			font-weight: bold;
			background: linear-gradient(
				215deg,
				color-mix(in srgb, var(--card-color), transparent 35%) 0%,
				color-mix(in srgb, var(--card-color), transparent 60%) 70%
			);
			& > span {
				width: fit-content;
			}
		}
		& .button {
			padding: 1em;
			&:hover,
			&:focus-visible {
				color: var(--text-color-dark);
				background-color: var(--color-primary);
			}
		}
		/* & .button:is(:first-child) {
			background-color: #1a9fff;
			&:hover,
			&:focus-visible {
				background-color: color-mix(in srgb, #1a9fff, var(--color-primary) 50%);
			}
		} */
	}
}
</style>
