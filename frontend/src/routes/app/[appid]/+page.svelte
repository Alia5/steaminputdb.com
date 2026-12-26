<script lang="ts">
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client.js';
import type { components } from '#lib/api/openapi';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import Tabs from '#lib/components/Tabs.svelte';
import { log } from '#lib/log.js';
import { createAppSchemaJsonLd } from '#lib/schema/app.js';
import { assetUrlBase, storePageBackgroundBase } from '#lib/steamapi/const.js';
import { deserialize } from '$app/forms';
import { afterNavigate, goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { page } from '$app/state';
import Icon from '@iconify/svelte';
import { cubicIn, cubicOut } from 'svelte/easing';
import { SvelteURL } from 'svelte/reactivity';
import { fade, fly } from 'svelte/transition';
import IcoPencil from '~icons/mdi/pencil';
import IcoReport from '~icons/mdi/receipt-text-edit-outline';
import type { PageProps } from './$types';
import AppConfigSearch from './AppConfigSearch.svelte';
import AppInfoHeader from './AppInfoHeader.svelte';
import AppReportSearch from './AppReportSearch.svelte';
import ControllerSupport from './ControllerSupport.svelte';
import ControllerSupportEditor from './ControllerSupportEditor.svelte';

let { data }: PageProps = $props();

let appInfo: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'> | undefined =
	$derived(data.appInfo);

const appName = $derived(appInfo?.name ?? `${page.params.appid} (non-Steam)`);
const pageTitle = $derived(
	appInfo
		? `${appName} - Steam Input Configs & Controller Support | SteamInputDB`
		: `${appName} - Steam Input Configs | SteamInputDB`
);
const pageDescription = $derived(
	appInfo
		? `Steam Input configs, controller layouts and controller support for ${appName} on SteamInputDB, the Steam Input DB.`
		: `Steam Input configs and controller layouts for ${appName} on SteamInputDB, the Steam Input DB.`
);

const pageBGURL = $derived.by(() => {
	if (!appInfo?.assets) {
		return;
	}
	if (appInfo.assets.page_background) {
		return `${assetUrlBase}${appInfo.assets.asset_url_format?.replace(
			'${FILENAME}',
			appInfo.assets.page_background
		)}`;
	}
	if (appInfo.assets.raw_page_background) {
		return `${storePageBackgroundBase}${appInfo.assets.asset_url_format?.replace(
			'${FILENAME}',
			appInfo.assets.raw_page_background
		)}`;
	}
	if (appInfo.assets.page_background_path) {
		return `${storePageBackgroundBase}${appInfo.assets.page_background_path}`;
	}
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

let playerInfoMap = $state<Record<string, components['schemas']['UserInfoResponse']>>({});

$effect(() => {
	(reportResults?.items ?? []).forEach((report) => {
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

let isAllowedEditInfo = $derived(
	data.userInfo?.steam_input_db_info?.is_admin || data.userInfo?.steam_input_db_info?.trusted_mod
);
let editControllerSupport = $state(false);
let headerAppInfo = $state<typeof appInfo>();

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
</script>

<svelte:head>
	<title>{pageTitle}</title>
	{#if !appInfo && !data.searchError && !data.configs?.items?.length}
		<meta name="robots" content="noindex" />
	{/if}
	<meta property="og:site_name" content="SteamInputDB" />
	<meta property="og:type" content="website" />
	<meta property="og:title" content={pageTitle} />
	<meta name="description" content={pageDescription} />
	<meta property="og:description" content={pageDescription} />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={pageTitle} />
	<meta name="twitter:description" content={pageDescription} />
	{#if appInfo?.assets}
		{@const assets = appInfo?.assets}
		{@const assetChosen =
			assets.main_capsule ?? assets.header ?? assets.hero_capsule ?? assets.library_hero ?? 'none.svg'}
		{#if assetChosen}
			<meta
				property="og:image"
				content={`${assetUrlBase}${assets.asset_url_format?.replace('${FILENAME}', assetChosen)}`}
			/>

			<meta property="og:image:alt" content="SteamInputDB - {appInfo?.name ?? page.params.appid}" />

			<meta
				name="twitter:image"
				content={`${assetUrlBase}${assets.asset_url_format?.replace('${FILENAME}', assetChosen)}`}
			/>
			<meta name="twitter:image:alt" content="SteamInputDB - {appInfo?.name ?? page.params.appid}" />
		{/if}
	{/if}
	<svelte:element this={'script'} type="application/ld+json">
		{createAppSchemaJsonLd({
			appId: page.params.appid ?? '',
			appName,
			imageUrl:
				appInfo?.assets?.asset_url_format &&
				(appInfo?.assets?.main_capsule ??
					appInfo?.assets?.header ??
					appInfo?.assets?.hero_capsule ??
					appInfo?.assets?.library_hero)
					? `${assetUrlBase}${appInfo.assets.asset_url_format.replace(
							'${FILENAME}',
							appInfo.assets.main_capsule ??
								appInfo.assets.header ??
								appInfo.assets.hero_capsule ??
								appInfo.assets.library_hero ??
								''
						)}`
					: undefined
		})}
	</svelte:element>
</svelte:head>

<main style={pageBGURL ? `--bg: url('${pageBGURL}')` : ''}>
	<div>
		<div>
			<AppInfoHeader
				appInfo={headerAppInfo ?? appInfo}
				fallbackName={page.params.appid}
				steamVersion={data.steamVersion}
				isAllowedEditInfo={isAllowedEditInfo}
				bind:editControllerSupport={editControllerSupport}
			/>
		</div>
		{#if appInfo}
			{#if editControllerSupport}
				<ControllerSupportEditor
					bind:appInfo={appInfo}
					bind:editControllerSupport={editControllerSupport}
					bind:headerAppInfo={headerAppInfo}
				/>
			{:else}
				<ControllerSupport appInfo={appInfo} />
			{/if}
		{/if}
		<div class="edit-info-buttons">
			{#if data.userInfo}
				<strong>Data wrong? Report it!</strong>
				<a
					class="button edit-info-button"
					href={resolve('/app/[appid]/report', {
						appid: page.params.appid!
					})}
				>
					<IcoReport style="width: 1.2em; height: 1.2em; " />Submit Report
				</a>
			{:else}
				<strong>Data wrong? <a href={resolve('/login')}>Log in</a> and submit a Report!</strong>
			{/if}
			{#if isAllowedEditInfo}
				{#if !editControllerSupport}
					<button
						class="edit-info-button"
						type="button"
						onclick={() => (editControllerSupport = true)}
					>
						<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit
					</button>
				{/if}
			{/if}
		</div>
		{#snippet configSearch()}
			<AppConfigSearch data={data} bind:showBackToTop={showBackToTop} bind:results={configResults} />
		{/snippet}
		{#snippet reportSearch()}
			<AppReportSearch
				data={data}
				bind:showBackToTop={showBackToTop}
				bind:playerInfoMap={playerInfoMap}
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
				<Icon icon="mdi:arrow-up" width="1.5em" />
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
	&::before {
		content: '';
		position: fixed;
		left: 0;
		right: 0;
		top: 0;
		height: min(100%, 100dvh);
		background: var(--bg, transparent) top/cover no-repeat;
		mask: linear-gradient(0deg, transparent, white 100%);
		mask-type: alpha;
		z-index: -2;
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
}

.edit-info-buttons {
	display: flex;
	gap: 0.5em;
	justify-content: flex-end;
	width: 100%;
	align-items: center;

	& .edit-info-button {
		font-weight: bold;
		display: flex;
		gap: 0.5em;
		padding: 0.5em 1em;
		&:hover,
		&:focus-visible {
			color: var(--text-color);
		}
	}
}

#back-to-top {
	position: fixed;
	bottom: 2dvh;
	right: 2dvw;
	aspect-ratio: 1/1;
	border-radius: 100dvh;
	background:
		linear-gradient(
			215deg,
			color-mix(in srgb, var(--card-color), transparent 75%) 0%,
			color-mix(in srgb, var(--card-color), transparent 90%) 70%
		),
		var(--bg-noise-transparent);
	background-color: color-mix(in srgb, var(--color-primary), transparent 20%);
}
</style>
