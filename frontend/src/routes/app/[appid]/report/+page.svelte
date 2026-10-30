<script lang="ts">
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client';
import type { components } from '#lib/api/openapi.js';
import { assetUrlBase, storePageBackgroundBase } from '#lib/steamapi/const';
import { page } from '$app/state';
import { onMount } from 'svelte';
import IcoBack from '~icons/mdi/arrow-left';
import IcoNext from '~icons/mdi/arrow-right';
import AppInfoHeader from '../AppInfoHeader.svelte';
import type { PageProps } from './$types';
import General from './questionnaire/General.svelte';
import Glyphs from './questionnaire/Glyphs.svelte';
import HWFeatures from './questionnaire/HWFeatures.svelte';
import MixedInput from './questionnaire/MixedInput.svelte';
import Review from './questionnaire/Review.svelte';
import SteamInputAPI from './questionnaire/SteamInputAPI.svelte';

let { data }: PageProps = $props();

let appInfo: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'> | undefined =
	$derived(data.appInfo);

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

let questionnaireData = $state<
	Exclude<Required<components['schemas']['AppItem']['steaminputdb_info']>, undefined>
>({
	glyphs: {},
	controller_support_notes: '',
	controller_support_rating: 0,
	hw_feature_notes: '',
	hw_features: [],
	mixed_input: {},
	steaminputapi_support: {}
}); // TODO: whatever! leave IT!!!!!!

const steps = ['general', 'glyphs', 'mixed-input', 'hw-features', 'steaminputapi', 'review'] as const;
let currentStep = $state<(typeof steps)[number]>('general');

onMount(() => {
	if (page.url.searchParams.get('step')) {
		currentStep = page.url.searchParams.get('step') as typeof currentStep;
	}
});
</script>

<main style={pageBGURL ? `--bg: url('${pageBGURL}')` : ''}>
	<div>
		<AppInfoHeader
			appInfo={appInfo}
			fallbackName={page.params.appid}
			showLinks={false}
			showRating={false}
		/>
		<h2>Submit report</h2>
		<form>
			{#if currentStep === 'general'}
				<General questionnaireData={questionnaireData} />
			{/if}
			{#if currentStep === 'glyphs'}
				<Glyphs questionnaireData={questionnaireData} />
			{/if}
			{#if currentStep === 'mixed-input'}
				<MixedInput questionnaireData={questionnaireData} />
			{/if}
			{#if currentStep === 'hw-features'}
				<HWFeatures questionnaireData={questionnaireData} />
			{/if}
			{#if currentStep === 'steaminputapi'}
				<SteamInputAPI questionnaireData={questionnaireData} />
			{/if}
			{#if currentStep === 'review'}
				<Review questionnaireData={questionnaireData} />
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
						><IcoBack style="width: 1.2em; height: 1.2em;" />Back
					</button>
				{/if}
				{#if currentStep !== 'review'}
					<button
						type="button"
						onclick={() => {
							const step = steps[steps.indexOf(currentStep) + 1];
							if (step) {
								currentStep = step;
							}
							window.scrollTo(0, 0);
						}}>Next <IcoNext style="width: 1.2em; height: 1.2em;" /></button
					>
				{/if}
				{#if currentStep === 'review'}
					<button type="submit">Submit</button>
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
		position: absolute;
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

h2 {
	display: flex;
	flex-flow: row wrap;
	justify-content: space-between;
	column-gap: 2.5em;
	padding: 0 1em;
	filter: drop-shadow(2px 2px 2px var(--shadow-color));
	color: var(--text-color-dark);
	& em {
		font-style: normal;
		color: var(--color-primary);
	}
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

:global(button) {
	display: flex;
	align-items: center;
	justify-content: center;
	justify-self: end;
	gap: 0.5ch;
	font-weight: bold;
	padding: 0.5em 1em;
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
</style>
