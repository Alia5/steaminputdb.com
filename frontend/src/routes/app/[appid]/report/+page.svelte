<script lang="ts">
import type { components } from '#lib/api/openapi.js';
import { assetUrlBase, storePageBackgroundBase } from '#lib/steamapi/const';
import { toast } from '#lib/toaster/toaster.svelte';
import { enhance } from '$app/forms';
import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { page } from '$app/state';
import { onMount } from 'svelte';
import IcoBack from '~icons/mdi/arrow-left';
import IcoNext from '~icons/mdi/arrow-right';
import AppInfoHeader from '../AppInfoHeader.svelte';
import type { PageProps } from './$types';
import Final from './questionnaire/Final.svelte';
import General from './questionnaire/General.svelte';
import Glyphs from './questionnaire/Glyphs.svelte';
import HWFeatures from './questionnaire/HWFeatures.svelte';
import MixedInput from './questionnaire/MixedInput.svelte';
import SteamInputAPI from './questionnaire/SteamInputAPI.svelte';

let { data }: PageProps = $props();

let appInfo = $derived(data.appInfo);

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

let userReport = $state<components['schemas']['CreateUserReport']>({
	general: {},
	rating: {
		steaminputdb_rating_total: 0
	},
	glyphs: {},

	hw_features: {},

	mixed_input: {},

	controller_support_mods: [],

	steaminputapi_support: {}
});

const steps = ['general', 'glyphs', 'mixed-input', 'hw-features', 'steaminputapi', 'final'] as const;
let currentStep = $state<(typeof steps)[number]>('general');

let canContinue = $state(false);

onMount(() => {
	if (page.url.searchParams.get('step')) {
		currentStep = page.url.searchParams.get('step') as typeof currentStep;
	}
});
</script>

<svelte:head>
	<title>SteamInputDB - Submit report for {appInfo?.name ?? page.params.appid}</title>
	<meta name="robots" content="noindex" />
	<meta property="og:site_name" content="SteamInputDB" />
	<meta property="og:type" content="website" />
	<meta property="og:url" content={page.url.href} />
	<meta
		property="og:title"
		content="SteamInputDB - Submit report for {appInfo?.name ?? page.params.appid}"
	/>
	<meta
		name="description"
		content="Submit a controller support report for {appInfo?.name ?? page.params.appid}"
	/>
	<meta
		property="og:description"
		content="Submit a controller support report for {appInfo?.name ?? page.params.appid}"
	/>
	<meta name="twitter:card" content="summary_large_image" />
	<meta
		name="twitter:title"
		content="SteamInputDB - Submit report for {appInfo?.name ?? page.params.appid}"
	/>
	<meta
		name="twitter:description"
		content="Submit a controller support report for {appInfo?.name ?? page.params.appid}"
	/>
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
</svelte:head>

<main style={pageBGURL ? `--bg: url('${pageBGURL}')` : ''}>
	<div>
		<AppInfoHeader
			appInfo={appInfo}
			fallbackName={page.params.appid}
			showLinks={false}
			showRating={false}
		/>
		<h2>Submit report</h2>
		<form
			method="POST"
			action="?/submitUserReport"
			use:enhance={({ formData }) => {
				formData.set('info', JSON.stringify(userReport));
				return async ({ result }) => {
					if (result.type !== 'success') {
						toast({
							message:
								result.type === 'failure' && typeof result.data?.message === 'string'
									? 'Failed to submit report\n\n' + result.data.message
									: 'Failed to submit report',
							color: 'firebrick'
						});
					} else {
						window.scrollTo(0, 0);
						toast({
							message: 'Successfully submitted report',
							color: 'green'
						});
						goto(
							resolve('/app/[appid]/report/success', {
								appid: page.params.appid!
							})
						);
					}
				};
			}}
		>
			{#if currentStep === 'general'}
				<General
					appInfo={appInfo}
					bind:userReportGeneral={userReport.general}
					bind:canContinue={canContinue}
				/>
			{/if}
			{#if currentStep === 'glyphs'}
				<Glyphs
					appInfo={appInfo}
					userReportGeneral={userReport.general}
					bind:userReportGlyphs={userReport.glyphs!}
					bind:canContinue={canContinue}
				/>
			{/if}
			{#if currentStep === 'mixed-input'}
				<MixedInput
					appInfo={appInfo}
					bind:userReportMixedInput={userReport.mixed_input!}
					bind:controllerSupportMods={userReport.controller_support_mods!}
					bind:canContinue={canContinue}
				/>
			{/if}
			{#if currentStep === 'hw-features'}
				<HWFeatures
					appInfo={appInfo}
					bind:userReportHWFeatures={userReport.hw_features!}
					userReportGeneral={userReport.general}
					bind:canContinue={canContinue}
				/>
			{/if}
			{#if currentStep === 'steaminputapi'}
				<SteamInputAPI
					appInfo={appInfo}
					bind:userReportSIAPI={userReport.steaminputapi_support!}
					bind:canContinue={canContinue}
				/>
			{/if}
			{#if currentStep === 'final'}
				<Final appInfo={appInfo} bind:userReport={userReport!} bind:canContinue={canContinue} />
			{/if}
			<div class="button-row">
				{#if currentStep !== 'general'}
					<button
						type="button"
						onclick={() => {
							const step = steps[steps.indexOf(currentStep) - 1];
							if (step) {
								currentStep = step;
							}
							window.scrollTo(0, 0);
						}}
					>
						<IcoBack style="width: 1.2em; height: 1.2em;" />Back
					</button>
				{/if}
				{#if currentStep !== 'final'}
					<button
						type="button"
						disabled={!canContinue}
						onclick={() => {
							const step = steps[steps.indexOf(currentStep) + 1];
							if (step) {
								currentStep = step;
							}
							window.scrollTo(0, 0);
						}}
					>
						Next <IcoNext style="width: 1.2em; height: 1.2em;" />
					</button>
				{/if}
				{#if currentStep === 'final'}
					<button type="submit" disabled={!canContinue}>Submit</button>
				{/if}
			</div>
		</form>
	</div>
</main>

<style lang="postcss">
main {
	position: relative;

	display: grid;
	place-items: center;
	padding: 1em 1em;
	gap: 1em;

	isolation: isolate;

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
}

h2 {
	display: flex;
	flex-flow: row wrap;
	justify-content: space-between;
	column-gap: 2.5em;
	padding: 0 1em;
	filter: drop-shadow(2px 2px 2px var(--shadow-color));
	color: var(--text-color-dark);
}

form {
	display: grid;
	gap: 1em;
	place-items: center;
	margin-bottom: 5em;
	width: 100%;

	:global(section) {
		display: grid;
		gap: 1em;
		place-items: center;
		width: 100%;
		padding: 1em 2em;
	}

	:global(h3) {
		display: flex;
		align-items: center;
		gap: 0.5ch;
	}

	:global(.notes-container) {
		width: 100%;
		display: grid;
		gap: 0.5em;
		padding: 1em;
	}
	:global(.active-header) {
		color: var(--highlight-color);
	}

	:global(.description) {
		display: grid;
		gap: 1em;

		:global(ul) {
			padding-left: 0.5em;
		}
		:global(li) {
			margin-bottom: 0.5em;
		}
	}

	:global(section > div) {
		width: 100%;
	}

	:global(label) {
		display: flex;
		flex-flow: row nowrap;
		gap: 0.5ch;
		align-items: center;
	}

	:global(.muted) {
		color: var(--text-muted);
	}
}

:global(label > span) {
	flex: 1 0;
}
:global(button),
:global(.button) {
	display: flex;
	align-items: center;
	justify-content: center;
	justify-self: end;
	gap: 0.5ch;
	font-weight: bold;
	padding: 0.5em 1em;

	[disabled],
	&:disabled {
		opacity: 0.66;
	}
}

:global(.notes) {
	max-width: calc(100svw - 8em);
	overflow: auto;
	overflow-clip-margin: 2em;
}
:global(.notes:has(textarea)) {
	overflow: clip;
}

.button-row {
	display: flex;
	flex-flow: row wrap;
	justify-self: end;
	gap: 1em;
	margin-top: 0.5em;
}

:global(h4) {
	transition: all var(--transition-duration) ease-in-out;
}

:global(.tooltip-screenshot img) {
	height: auto;
	max-width: 75svw;
	max-height: 50svh;
}

:global(.tooltip-screenshot) {
	display: grid;
	gap: 1em;
}
</style>
