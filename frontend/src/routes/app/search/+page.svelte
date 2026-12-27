<script lang="ts">
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client.js';
import {
	AppGlyphTagType,
	ControllerSupportRating,
	HWFeature,
	isHWFeatureForFamily,
	MixedInputSupportType,
	SteamInputAPISupportType,
	SteamInputCameraSupport,
	SteamInputType
} from '#lib/api/steaminputdbEnums.js';
import IcoHaptics from '#lib/assets/icohaptics.svg?component';
import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import RatingUnknown from '#lib/assets/ratings/RatingUnknown.svg?component';
import SC2 from '#lib/assets/SC2_Googley.svg.svelte';
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IcoXbox from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import { intersectionObserver } from '#lib/attachments/intersectionObserver.svelte.js';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import IcoDotsPer360 from '#lib/components/layout_preview/glyphs/cmnd_dots_per_360_calibration_spin.svg?component';
import IcoTrigger from '#lib/components/layout_preview/glyphs/shared_trigger.svg?component';
import { CONTROLLER_LIST } from '#lib/components/search/controllerlist.svelte.js';
import Spinner from '#lib/components/Spinner.svelte';
import { log } from '#lib/log.js';
import { createSearchSchemaJsonLd } from '#lib/schema/search.js';
import { statusCodeNames } from '#lib/statuscodes.js';
import { assetUrlBase } from '#lib/steamapi/const.js';
import { deserialize } from '$app/forms';
import { afterNavigate, beforeNavigate } from '$app/navigation';
import { resolve } from '$app/paths';
import { page } from '$app/state';
import Icon from '@iconify/svelte';
import { onMount } from 'svelte';
import { cubicIn, cubicInOut, cubicOut } from 'svelte/easing';
import { fade, fly, slide } from 'svelte/transition';
import IcoTouchpads from '~icons/fluent/cursor-hover-16-filled';
import IcoRumble from '~icons/fluent/haptic-strong-16-filled';
import IcoGyro from '~icons/game-icons/gyroscope';
import IcoActionSets from '~icons/material-symbols/layers-rounded';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IconMdiGamepad from '~icons/mdi/controller';
import IcoLightbar from '~icons/mdi/lightbulb-on';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';
import IcoMdiSetRight from '~icons/mdi/set-right';
import IcoSpeaker from '~icons/mdi/volume';
import IcoAudioHaptics from '~icons/mdi/volume-vibrate';
import { PAGE_SIZE } from '../../../lib/api/searchApps';
import type { PageProps } from './$types';
import AppSearchForm from './AppSearchForm.svelte';

const pageTitle = 'Game Search - Controller Compatibility & Mixed Input Support | SteamInputDB';
const pageDescription =
	'Search Steam games by controller compatibility, mixed input support, glyphs and Steam Input API support on SteamInputDB, the Steam Input DB.';

let { data }: PageProps = $props();

// svelte-ignore state_referenced_locally
let results = $state(data?.results);
$effect(() => {
	if (data?.hasSearched) {
		results = data?.results;
	}
});

let loadingMore = $state(false);
let showBackToTop = $state(false);
const loadMore = async () => {
	log.debug('Load more triggered');
	if (!results?.items) {
		log.error('No results to load more for');
		return;
	}
	if (loadingMore) {
		return;
	}

	loadingMore = true;
	const searchParams = new URL(page.url.href).searchParams;
	searchParams.set('page', `${Math.floor(results.items.length / PAGE_SIZE) + 1}`);
	try {
		const response = await fetch('?/searchApps', {
			method: 'POST',
			body: searchParams
		});
		const res = deserialize(await response.text());
		if (res.type !== 'success') {
			throw res;
		}
		results.items = results.items
			.concat(
				(res.data as ResponseVariantByKey<ResponseData<'POST', '/v1/search/games'>, 'items'>)
					?.items ?? []
			)
			.filter((item, index, self) => index === self.findIndex((i) => i.app_id === item.app_id));
	} catch (e) {
		log.error('Error loading more results', 'error', e);
	}
	loadingMore = false;
};

let form = $state<HTMLFormElement>()!;
let loading = $state(false);
let hasSearched = $derived(data.hasSearched);
let searchError = $derived(data.searchError);

let formValues = $state(
	Array.from(page.url.searchParams).reduce((acc, [key, value]) => {
		return Object.assign(acc, { [key]: value });
	}, {})
);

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
onMount(() => {
	findEyes();
});

beforeNavigate((event) => {
	if (event.shallow && event.type === 'goto') return;

	if (event.type == 'form') {
		loading = true;
	}
});

afterNavigate(({ shallow, type }) => {
	if (shallow && type === 'goto') return;

	loading = false;
});
</script>

<svelte:head>
	<title>{pageTitle}</title>
	<meta
		name="keywords"
		content="Steam Input DB, Steam DB, DB, Steam Deck, Steam Input, Steam controller configs, controller layouts, controller-compatibility, mixed input compatibility, mixed input database, community database, Steam API, gamepad configurations, controller presets"
	/>
	<meta
		name="robots"
		content="index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1"
	/>

	<meta property="og:site_name" content="SteamInputDB" />
	<meta property="og:type" content="website" />
	<meta property="og:title" content={pageTitle} />

	<meta name="description" content={pageDescription} />

	<meta property="og:description" content={pageDescription} />
	<meta property="og:image" content="https://www.steaminputdb.com/ogimage-new.png" />
	<meta property="og:image:alt" content="SteamInputDB preview image" />
	<meta name="twitter:card" content="summary_large_image" />

	<meta name="twitter:title" content={pageTitle} />

	<meta name="twitter:description" content={pageDescription} />

	<meta name="twitter:image" content="https://www.steaminputdb.com/ogimage-new.png" />

	<meta name="twitter:image:alt" content="SteamInputDB preview image" />

	<svelte:element this={'script'} type="application/ld+json">
		{createSearchSchemaJsonLd({ path: '/app/search', name: pageTitle, description: pageDescription })}
	</svelte:element>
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
	<search>
		<AppSearchForm
			bind:form={form}
			disabled={loading}
			method="GET"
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
					{#if hasSearched && !searchError}
						<span>No results found</span>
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
					{#each results?.items ?? [] as item (item.app_id)}
						<a
							class="plain"
							style={loading ? 'pointer-events: none; opacity: 0.4;' : ''}
							href={resolve(
								page.url.searchParams.has('report')
									? `app/${item.app_id}/report`
									: `app/${item.app_id}`
							)}
							transition:slide|global={{ duration: 196, easing: cubicInOut }}
						>
							<div class="thumb">
								<svelte:boundary>
									{@const assets = item.assets!}
									{@const srcChosen = assets?.asset_url_format
										? `${assetUrlBase}${assets?.asset_url_format?.replace(
												'${FILENAME}',
												assets.small_capsule ??
													assets.main_capsule ??
													assets.header ??
													assets.hero_capsule ??
													assets.library_hero ??
													assets.library_capsule ??
													assets.page_background ??
													'undefined'
											)}`
										: undefined}
									{#if srcChosen}
										<picture transition:fade={{ duration: 196, easing: cubicOut }}>
											<enhanced:img src={srcChosen} alt="Thumbnail" height="100%"
											></enhanced:img>
										</picture>
									{/if}
								</svelte:boundary>
							</div>
							<div class="info">
								<div>
									<strong class="title">{item.name}</strong>
									{#if item.steaminputdb_info?.glyphs}
										{@const glyphs = item.steaminputdb_info.glyphs}
										<div>
											<strong>Glyphs:</strong>
											<div>
												{#each CONTROLLER_LIST.filter( (c) => glyphs.controllers?.some((g) => g.controller_type === c.type) ) as controller (controller.type)}
													<controller.icon
														style="width: 1.6em; height: 1.6em;"
														{@attach tooltip({ content: controller.niceName })}
													/>
												{/each}
											</div>
											{#if glyphs.autodetect === true}
												<span>
													<IconMDIChecked
														style="width: 1.2em; height: 1.2em; color: green"
													/> Autodetect
												</span>
											{:else if glyphs.autodetect === false}
												<span>
													<IcoMdiCross
														style="width: 1.2em; height: 1.2em; color: firebrick"
													/> No Autodetect
												</span>
											{/if}
											{#if glyphs.manual_select === true}
												<span>
													<IconMDIChecked
														style="width: 1.2em; height: 1.2em; color: green"
													/> Manual Override / Lock
												</span>
											{:else if glyphs.manual_select === false}
												<span>
													<IcoMdiCross
														style="width: 1.2em; height: 1.2em; color: firebrick"
													/> No Manual Override / Lock
												</span>
											{/if}
										</div>
									{/if}
									{#if item.steaminputdb_info?.mixed_input && item.steaminputdb_info.mixed_input.type !== MixedInputSupportType.Unknown}
										{@const mixedInput = item.steaminputdb_info.mixed_input}
										<div>
											<strong>Mixed Input:</strong>
											{#if mixedInput.type === MixedInputSupportType.Unsupported}
												<span>
													<IcoMdiCross
														style="width: 1.2em; height: 1.2em; color: firebrick"
													/> Unsupported
												</span>
											{:else if mixedInput.type === MixedInputSupportType.Supported}
												<span>
													<IconMDIChecked
														style="width: 1.2em; height: 1.2em; color: green"
													/> Supported
												</span>
											{:else if mixedInput.type === MixedInputSupportType.WithMod}
												<span>
													<IconMDIChecked
														style="width: 1.2em; height: 1.2em; color: yellowgreen"
													/> Requires Mod
												</span>
											{:else if mixedInput.type === MixedInputSupportType.Partial}
												<span>
													<IcoMdiDash
														style="width: 1.2em; height: 1.2em; color: orange"
													/> Partial
												</span>
											{/if}
											{#if mixedInput.type !== MixedInputSupportType.Unsupported}
												{#if mixedInput.glyph_flicker === false}
													<span>
														<IconMDIChecked
															style="width: 1.2em; height: 1.2em; color: green"
														/> Without Glyph Flicker
													</span>
												{:else if mixedInput.glyph_flicker === true}
													<span>
														<IcoMdiCross
															style="width: 1.2em; height: 1.2em; color: firebrick"
														/> Glyph Flicker
													</span>
												{/if}
											{/if}
										</div>
									{/if}
									{#if item.steaminputdb_info?.steaminputapi_support && Object.values(item.steaminputdb_info.steaminputapi_support).filter((v) => v !== undefined && v !== null).length}
										{@const siapi = item.steaminputdb_info.steaminputapi_support}
										{#if siapi.steam_input_type || siapi.support_tags?.length || siapi.glyphs?.length || siapi.camera_support}
											<div>
												<strong>Steam Input API:</strong>
												{#if siapi.steam_input_type === SteamInputType.None}
													<span>
														<IcoMdiCross style="width: 1.2em; height: 1.2em;" /> Steam
														Input unaware
													</span>
												{:else if siapi.steam_input_type === SteamInputType.VirtualGamepad}
													<span>
														<IcoMdiDash style="width: 1.2em; height: 1.2em;" /> Steam
														Virtual Gamepad
													</span>
												{:else if siapi.steam_input_type === SteamInputType.NativeAPI}
													<span>
														<IconMDIChecked
															style="width: 1.2em; height: 1.2em; color: green"
														/> Native Steam Input API
													</span>
												{:else if siapi.steam_input_type === SteamInputType.Required}
													<span>
														<IconMDIChecked
															style="width: 1.2em; height: 1.2em; color: orange"
														/> Steam Input Required
													</span>
												{/if}
												{#each siapi.support_tags ?? [] as tag (tag)}
													{#if tag === SteamInputAPISupportType.InGameActions}
														<span
															class="feature"
															style="background-color: turquoise;"
														>
															<IcoMdiSetRight
																style="width: 1.2em; height: 1.2em;"
															/> In-Game Actions
														</span>
													{:else if tag === SteamInputAPISupportType.ActionSets}
														<span
															class="feature"
															style="background-color: yellowgreen;"
														>
															<IcoActionSets
																style="width: 1.2em; height: 1.2em;"
															/> Action Sets
														</span>
													{:else if tag === SteamInputAPISupportType.XInputActions}
														<span
															class="feature"
															style="background-color: lightgreen;"
														>
															<IcoXbox style="width: 1.2em; height: 1.2em;" /> XInput
															Style Actions
														</span>
													{:else if tag === SteamInputAPISupportType.Discontinued}
														<span class="feature" style="background-color: red;">
															<IcoMdiCross
																style="width: 1.2em; height: 1.2em;"
															/> Discontinued
														</span>
													{/if}
												{/each}
												{#each siapi.glyphs ?? [] as tag (tag)}
													{#if tag === AppGlyphTagType.SteamInputAPIButtons}
														<span
															class="feature"
															style="background-color: #00dfff;"
														>
															<IcoSIAPI style="width: 1.4em; height: 1.4em;" /> Steam
															Input API Glyphs
														</span>
													{:else if tag === AppGlyphTagType.InGameButtons}
														<span
															class="feature"
															style="background-color: #12ff12;"
														>
															<IconMdiGamepad
																style="width: 1.2em; height: 1.2em;"
															/> Steam Input API In-Game Glyphs
														</span>
													{:else if tag === AppGlyphTagType.SteamInputAPITexts}
														<span class="feature" style="background-color: red;">
															<IcoMdiDash
																style="width: 1.2em; height: 1.2em;"
															/> Steam Input API Button Text
														</span>
													{/if}
												{/each}
												{#if siapi.camera_support === SteamInputCameraSupport.None}
													<span>
														<IcoMdiCross
															style="width: 1.2em; height: 1.2em; color: red"
														/> No SIAPI Camera Support
													</span>
												{:else if siapi.camera_support === SteamInputCameraSupport.Partial}
													<span>
														<IcoMdiDash
															style="width: 1.2em; height: 1.2em; color: orange"
														/> Partial SIAPI Camera Support
													</span>
												{:else if siapi.camera_support === SteamInputCameraSupport.Full}
													<span>
														<IconMDIChecked
															style="width: 1.2em; height: 1.2em; color: green"
														/> Full SIAPI Camera Support
													</span>
												{/if}
												{#if siapi.camera_support && siapi.pixels_per_360}
													<span>
														<IcoDotsPer360 style="width: 1.2em; height: 1.2em;" />
														<code>{siapi.pixels_per_360}</code> Pixels Per 360°
													</span>
												{/if}
											</div>
										{/if}
									{/if}
									{#if item.steaminputdb_info?.hw_features?.length}
										{@const hwFeatures = item.steaminputdb_info.hw_features.filter((f) =>
											isHWFeatureForFamily(f.controller_family, f.feature)
										)}
										{#if hwFeatures.length}
											<div>
												<strong>Hardware Features:</strong>
												{#each Object.values(HWFeature).filter( (feature) => hwFeatures.some((f) => f.feature === feature) ) as feature (feature)}
													{@render hwFeature(feature)}
												{/each}
											</div>
										{/if}
									{/if}
								</div>
								<div class="rating">
									{#if !item.steaminputdb_info}
										<div>
											<RatingUnknown />
											<span>Not yet rated</span>
										</div>
									{:else}
										{#if item.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Platinum}
											<div>
												<RatingPlatinum />
												<span style="color: #afd5e0;">Platinum</span>
											</div>
										{:else if item.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Gold}
											<div>
												<RatingGold />
												<span style="color: #d4a74f;">Gold</span>
											</div>
										{:else if item.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Silver}
											<div>
												<RatingSilver />
												<span style="color: silver;">Silver</span>
											</div>
										{:else if item.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Bronze}
											<div>
												<RatingBronze />
												<span style="color: #b1865b;">Bronze</span>
											</div>
										{:else if item.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Stone}
											<div>
												<RatingCoal />
												<span>Coal</span>
											</div>
										{:else if item.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Wood}
											<div>
												<RatingNoSupport style="color: firebrick;" />
												<span>No controller support</span>
											</div>
										{:else}
											<div>
												<RatingUnknown />
												<span>Not yet rated</span>
											</div>
										{/if}
										<div>
											{#if item.steaminputdb_info?.controller_support_rating}
												<div>
													{#if item.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Platinum}
														<RatingPlatinum />
														<IcoXbox
															style="width: 1.4em; height: 1.4em; color: #afd5e0;"
														/>
													{:else if item.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Gold}
														<RatingGold />
														<IcoXbox
															style="width: 1.4em; height: 1.4em; color: #d4a74f;"
														/>
													{:else if item.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Silver}
														<RatingSilver />
														<IcoXbox
															style="width: 1.4em; height: 1.4em; color: silver;"
														/>
													{:else if item.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Bronze}
														<RatingBronze />
														<IcoXbox
															style="width: 1.4em; height: 1.4em; color: #b1865b;"
														/>
													{:else if item.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Stone}
														<RatingCoal />
														<IcoXbox style="width: 1.4em; height: 1.4em;" />
													{:else if item.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Wood}
														<RatingNoSupport style="color: firebrick;" />
														<IcoXbox style="width: 1.4em; height: 1.4em;" />
													{:else}
														<RatingUnknown />
														<IcoXbox style="width: 1.4em; height: 1.4em;" />
													{/if}
												</div>
											{/if}
											{#if item.steaminputdb_info?.mixed_input?.rating}
												<div>
													{#if item.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Platinum}
														<RatingPlatinum />
														<IcoMixedInput
															style="width: 1.4em; height: 1.4em; color: #afd5e0;"
														/>
													{:else if item.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Gold}
														<RatingGold />
														<IcoMixedInput
															style="width: 1.4em; height: 1.4em; color: #d4a74f;"
														/>
													{:else if item.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Silver}
														<RatingSilver />
														<IcoMixedInput
															style="width: 1.4em; height: 1.4em; color: silver;"
														/>
													{:else if item.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Bronze}
														<RatingBronze />
														<IcoMixedInput
															style="width: 1.4em; height: 1.4em; color: #b1865b;"
														/>
													{:else if item.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Stone}
														<RatingCoal />
														<IcoMixedInput style="width: 1.4em; height: 1.4em;" />
													{:else if item.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Wood}
														<RatingNoSupport style="color: firebrick;" />
														<IcoMixedInput style="width: 1.4em; height: 1.4em;" />
													{/if}
												</div>
											{/if}
											{#if item.steaminputdb_info?.steaminputapi_support?.rating}
												<div>
													{#if item.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Platinum}
														<RatingPlatinum />
														<IcoSIAPI
															style="width: 1.4em; height: 1.4em; color: #afd5e0;"
														/>
													{:else if item.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Gold}
														<RatingGold />
														<IcoSIAPI
															style="width: 1.4em; height: 1.4em; color: #d4a74f;"
														/>
													{:else if item.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Silver}
														<RatingSilver />
														<IcoSIAPI
															style="width: 1.4em; height: 1.4em; color: silver;"
														/>
													{:else if item.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Bronze}
														<RatingBronze />
														<IcoSIAPI
															style="width: 1.4em; height: 1.4em; color: #b1865b;"
														/>
													{:else if item.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Stone}
														<RatingCoal />
														<IcoSIAPI style="width: 1.4em; height: 1.4em;" />
													{:else if item.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Wood}
														<RatingNoSupport style="color: firebrick;" />
														<IcoSIAPI style="width: 1.4em; height: 1.4em;" />
													{/if}
												</div>
											{/if}
										</div>
									{/if}
								</div>
							</div>
						</a>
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
				<Icon icon="mdi:arrow-up" width="1.5em" />
			</button>
		{/if}
	</search>
</main>

{#snippet hwFeature(feature: number)}
	<span class="feature">
		{#if feature === HWFeature.MotionInputs}
			<IcoGyro style="width: 1.4em; height: 1.4em;" /> Motion Inputs
		{:else if feature === HWFeature.NativeGyroCamera}
			<IcoDotsPer360 style="width: 1.2em; height: 1.2em;" /> Native gyro camera
		{:else if feature === HWFeature.Rumble}
			<IcoRumble style="width: 1.2em; height: 1.2em;" /> Rumble
		{:else if feature === HWFeature.HDHaptics}
			<IcoHaptics style="width: 1.2em; height: 1.2em;" /> HD Haptics
		{:else if feature === HWFeature.Lightbar}
			<IcoLightbar style="width: 1.2em; height: 1.2em;" /> Lightbar
		{:else if feature === HWFeature.AdaptiveTriggersWired}
			<IcoTrigger style="width: 1.2em; height: 1.2em;" /> Adaptive Triggers (Wired)
		{:else if feature === HWFeature.AdaptiveTriggersWireless}
			<IcoTrigger style="width: 1.2em; height: 1.2em;" /> Adaptive Triggers (Wireless)
		{:else if feature === HWFeature.ImpulseTriggers}
			<IcoTrigger style="width: 1.2em; height: 1.2em;" /> Impulse Triggers
		{:else if feature === HWFeature.Touchpads}
			<IcoTouchpads style="width: 1.2em; height: 1.2em;" /> Touchpads
		{:else if feature === HWFeature.AudioHaptics}
			<IcoAudioHaptics style="width: 1.2em; height: 1.2em;" /> Audio-based Haptics
		{:else if feature === HWFeature.Speaker}
			<IcoSpeaker style="width: 1.2em; height: 1.2em;" /> Speaker / Audio Output
		{/if}
	</span>
{/snippet}

<style lang="postcss">
main {
	display: grid;
	place-items: center;
	padding: 0 1em;
}

search {
	display: grid;
	place-self: center;
	grid-template-rows: min-content auto;
	gap: 1em;
	place-items: center;
	min-width: 60%;
	--max-width: 1440px;
	max-width: min(100%, var(--max-width));
	isolation: isolate;

	min-height: min(100%, 55dvh);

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

	& #load-more-trigger {
		justify-self: center;
		padding: 2em 1em;
		overflow: hidden;
	}
}

a {
	display: grid;
	grid-template-columns: minmax(3em, 24em) auto;

	@media (max-width: 1000px) {
		grid-template-columns: 100%;
	}

	--gap: 1em;
	column-gap: var(--gap);
	row-gap: 0;
	padding: calc(0.5 * var(--gap)) calc(0.5 * var(--gap));
	width: 100%;
	color: var(--text-color);
	position: relative;
	isolation: isolate;
	&::before {
		content: '';
		height: 0.1em;
		width: 100%;
		bottom: calc(0.1em * -0.5);
		left: 0;
		position: absolute;
		background: color-mix(in srgb, currentColor, transparent 80%);
	}

	&:hover,
	&:focus-visible {
		&::after {
			opacity: 0.3;
		}
	}
	&::after {
		content: '';
		position: absolute;
		inset: 0px;
		background: var(--color-primary);
		opacity: 0;
		z-index: -1;
		transition: opacity var(--transition-duration) var(--default-ease);
	}

	& > div {
		overflow: hidden;
		width: 100%;
		display: grid;
	}
}

.title {
	text-overflow: ellipsis;
	overflow: hidden;
	white-space: nowrap;
	font-size: 1.2em;
}

.thumb {
	aspect-ratio: 21 / 8;
	width: auto;
	height: 100%;
	width: 100%;

	border-radius: 0.5em;
	box-shadow: var(--card-shadow);

	color: var(--text-color-dark);
	isolation: isolate;

	align-self: center;

	& picture,
	& img {
		object-fit: cover;
		object-position: center;
		width: 100%;
		height: 100%;
		overflow: hidden;
		z-index: -1;
	}

	& picture {
		isolation: isolate;
		position: relative;
	}

	display: grid;
	background: linear-gradient(rgb(90 90 90 / 1), rgb(150 150 150 / 0.9));
	& > * {
		grid-row: 1;
		grid-column: 1;
	}
}

.rating {
	align-self: center;
	margin: 0 auto;
	height: fit-content;
	min-width: calc(3 * 2.4em + 2ch);
	display: grid;
	place-items: center;
	color: var(--text-color);
	& > :first-child {
		display: grid;
		place-items: center;

		& > :global(svg) {
			max-height: 6.66em;
			width: 6.66em;
			filter: drop-shadow(1px 2px 2px rgb(0 0 0 / 0.5));
		}
		& span {
			color: var(--text-color-dark);
			white-space: nowrap;
			font-size: 1.6em;
			font-weight: bold;
			text-align: center;
			filter: drop-shadow(2px 2px 0px black) drop-shadow(-1px -1px 0px black)
				drop-shadow(2px 0 1px black) drop-shadow(0 2px 1px black);
		}
		& :global(> *) {
			grid-row: 1 / span 1;
			grid-column: 1 / span 1;
		}
	}
	& > :nth-child(2) {
		display: flex;
		flex-flow: row nowrap;
		gap: 1ch;
		align-items: center;
		justify-content: center;

		& > div {
			display: grid;
			place-items: center;
			color: var(--text-color-dark);

			& :global(> *) {
				grid-row: 1;
				grid-column: 1;
			}
			& :global(> :last-child) {
				z-index: 10;
			}
		}
		& :global(svg:first-of-type) {
			margin-top: 1em;
			height: 2.4em;
			width: 2.4em;
			filter: drop-shadow(1px 2px 2px rgb(0 0 0 / 0.5));
		}
		& :global(svg:last-of-type) {
			margin-top: 1em;
			filter: drop-shadow(2px 2px 0px rgb(0 0 0 / 0.5)) drop-shadow(-1px -1px 0px black)
				drop-shadow(1px 0 1px black) drop-shadow(0 1px 1px black);
		}
	}
}

.info {
	display: flex;
	flex-flow: row wrap;
	gap: 0.5em;

	& > :first-child {
		display: grid;
		gap: 0.5em;
		flex: 1;
		min-width: min(calc(100dvw - 2em), 300px);

		& > strong {
			padding-bottom: 0.5em;
		}

		overflow: clip;
		overflow-clip-margin: 1em;

		& > div {
			display: flex;
			flex-flow: row wrap;
			column-gap: 1em;
			row-gap: 0.5ch;
			overflow: clip;
			overflow-clip-margin: 1em;
			align-items: center;
			& > span {
				align-items: center;
				display: flex;
				gap: 0.5ch;
			}
			& > div {
				display: flex;
				flex-flow: row wrap;
				align-items: center;
				gap: 0.5em;
			}
			& > strong {
				color: var(--highlight-color);
				margin-right: -0.5em;
			}
		}

		& > :last-child {
			margin: auto 0;
			height: fit-content;
		}
	}
}

.loading {
	align-self: baseline;
	z-index: 1;
}

.feature {
	display: flex;
	align-items: center;
	gap: 0.2ch;
	padding: 0.25em 0.5em;
	border-radius: var(--border-radius);
	box-shadow: var(--card-shadow);
	background: var(--card-background-noise);
	font-size: 0.9em;
	font-weight: bold;
	white-space: nowrap;
	& > :global(:first-child) {
		margin-right: 0.5ch;
	}
}

#back-to-top {
	position: fixed;
	bottom: 2dvh;
	right: 2dvw;
	border-radius: 100dvh;
	aspect-ratio: 1/1;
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
