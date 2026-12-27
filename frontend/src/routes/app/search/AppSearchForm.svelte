<script lang="ts">
import Searchbar from '#lib/components/search/searchbar.svelte';
import { enhance } from '$app/forms';
import { cubicInOut } from 'svelte/easing';
import type { HTMLFormAttributes } from 'svelte/elements';
import { fade, slide } from 'svelte/transition';

import BPMSelect from '#lib/components/BPM_Select/BPM_Select.svelte';
import BPMOption from '#lib/components/BPM_Select/BPM_option.svelte';
import { CONTROLLER_LIST } from '#lib/components/search/controllerlist.svelte.js';
import { browser } from '$app/env';
import IcoDropdown from '~icons/mdi/chevron-down';

import { tick } from 'svelte';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import ChevronDown from '~icons/mdi/chevron-down';
import ChevronUp from '~icons/mdi/chevron-up';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';

import { tooltip } from '#lib/attachments/tooltip.svelte';
import IconHelp from '~icons/material-symbols/help-outline';

import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IcoXbox from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IcoDotsPer360 from '#lib/components/layout_preview/glyphs/cmnd_dots_per_360_calibration_spin.svg?component';
import IcoActionSets from '~icons/material-symbols/layers-rounded';
import IconMdiGamepad from '~icons/mdi/controller';
import IcoMdiSetRight from '~icons/mdi/set-right';

import {
	ControllerSupportRating,
	HWFeature,
	HWFeatureControllerType,
	HWFeaturesForFamily
} from '#lib/api/steaminputdbEnums.js';
import IcoHaptics from '#lib/assets/icohaptics.svg?component';
import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import RatingUnknown from '#lib/assets/ratings/RatingUnknown.svg?component';
import IcoCtrlGeneric from '#lib/assets/steam_controller_type_svgs/controller_generic.svg?component';
import IcoDs5 from '#lib/assets/steam_controller_type_svgs/ps5.svg?component';
import IcoSwitch from '#lib/assets/steam_controller_type_svgs/switchpro.svg?component';
import IcoTrigger from '#lib/components/layout_preview/glyphs/shared_trigger.svg?component';
import IcoTouchpads from '~icons/fluent/cursor-hover-16-filled';
import IcoRumble from '~icons/fluent/haptic-strong-16-filled';
import IcoGyro from '~icons/game-icons/gyroscope';
import IcoLightbar from '~icons/mdi/lightbulb-on';
import IcoSteam from '~icons/mdi/steam';
import IcoSpeaker from '~icons/mdi/volume';
import IcoAudioHaptics from '~icons/mdi/volume-vibrate';

let {
	showAdvancedFilters = true,
	form = $bindable(),

	searchtext = $bindable(),
	disabled = false,
	method = 'GET',
	values = $bindable({}),
	submitOnChange = false,
	showTotalCount = true,
	enhanceParams,
	...rest
}: {
	showAdvancedFilters?: boolean;
	showFeatureFilter?: boolean;
	showExcludedFeatureFilter?: boolean;
	form?: HTMLFormElement;
	searchtext?: string;
	disabled?: boolean;
	method?: string;
	values?: Record<string, unknown>;
	submitOnChange?: boolean;
	showTotalCount?: boolean | number;
	enhanceParams?: Parameters<typeof enhance>[1];
} & HTMLFormAttributes = $props();

const changeSubmitHandler = () => {
	if (submitOnChange) {
		form!.requestSubmit();
	}
};

let collapsed = $state({
	'controller-support-rating': false,
	'mixed-input': false,
	'controller-support-mods': false,
	glyphs: false,
	steaminputapi: false,
	'hw-features': false
});

let isSteamBigPicture = $derived(browser ? navigator?.userAgent?.includes('Steam Gamepad') : false);
</script>

{#if method === 'POST' || method === 'post'}
	<form
		bind:this={form}
		class="card glass"
		data-sveltekit-reset="false"
		{...rest}
		use:enhance={enhanceParams}
	>
		{@render formcontents()}
	</form>
{:else}
	<form bind:this={form} class="card glass" data-sveltekit-reset="false" {...rest}>
		{@render formcontents()}
	</form>
{/if}

{#snippet controllerSupportRatingHelp()}
	<div
		style="display: grid; place-items: center; max-width: 80svw; filter: drop-shadow(0 0 0.3rem rgba(0, 0, 0, 0.5));"
	>
		<p style="text-align: center; font-size: 1.2em; font-weight: bold; margin-bottom: 0.5em;">
			Controller support rating
		</p>
		<p style="text-align: center;">
			The controller support rating system is a work and progress and to be determined
		</p>
		<p style="text-align: center;">
			Ratings will be based on a set of criteria including native controller support, SteamInputAPI,
			glyphs, and mixed input support.
		</p>
	</div>
{/snippet}

{#snippet controllerSupportHelp()}
	<div style="max-width: 80svw; filter: drop-shadow(0 0 0.3rem rgba(0, 0, 0, 0.5));">
		<p>This information is community sourced and may be outdated or incomplete</p>
		<p>Check the reports tab for the latest user reports</p>
	</div>
{/snippet}

{#snippet formcontents()}
	<div>
		<Searchbar
			name="searchtext"
			placeholder="Game name, Steam App ID or Keywords..."
			disabled={disabled}
			bind:value={values.searchtext}
			inlineButton={false}
		/>
		{#if values.report}
			<input type="hidden" name="report" value={values.report} />
		{/if}
		<button type="submit" disabled={disabled}>Search</button>
		{#if isSteamBigPicture}
			<BPMSelect
				bind:value={values['sort-by']}
				name="sorting"
				onchange={(v) => {
					values['sort-by'] = v;
					changeSubmitHandler();
				}}
				disabled={disabled}
			>
				{#snippet children({ ...rest })}
					<span>Sort by:</span>
					{#if !values['sort-by']}
						<span>Relevance</span>
					{/if}
					<BPMOption value="default" {...rest}>Relevance</BPMOption>
					<BPMOption value="name" {...rest}>Name</BPMOption>
					<BPMOption value="controller_support_rating" {...rest}>
						Controller support rating
					</BPMOption>
					<BPMOption value="updated" {...rest}>Last updated</BPMOption>
					<BPMOption value="release_date" {...rest}>Release date</BPMOption>
					<IcoDropdown />
				{/snippet}
			</BPMSelect>
		{/if}
		<label class="dropdown" for="sort-by" style={isSteamBigPicture ? 'display: none;' : ''}>
			<span>Sort by:</span>
			<select
				id="sort-by"
				name="sort-by"
				disabled={disabled}
				bind:value={values['sort-by']}
				onchange={changeSubmitHandler}
			>
				<option value="default">Relevance</option>
				<option value="name">Name</option>
				<option value="controller_support_rating">Controller support rating</option>
				<option value="updated">Last updated</option>
				<option value="release_date">Release date</option>
			</select>

			<IcoDropdown />
		</label>
		<button
			type="button"
			class="filter"
			onclick={() => {
				showAdvancedFilters = !showAdvancedFilters;
			}}
		>
			{#if showAdvancedFilters}
				Show
			{:else}
				Hide
			{/if}
			Advanced Filters
			{#if showAdvancedFilters}
				<ChevronUp style="transform: scale(1.6) translateX(4px)" />
			{:else}
				<ChevronDown style="transform: scale(1.6) translateX(4px)" />
			{/if}
		</button>
	</div>
	{#if typeof showTotalCount === 'number'}
		<dl transition:fade={{ duration: 196, easing: cubicInOut }}>
			<dt>Total matching criteria</dt>
			<dd>{showTotalCount ?? 0}</dd>
		</dl>
	{/if}

	{#if showAdvancedFilters}
		<fieldset
			id="controller-support-rating"
			transition:slide={{ duration: 196, easing: cubicInOut }}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				if (target.name !== 'controller-support-rating') {
					return;
				}

				if (values[target.name] == target.value) {
					values[target.name] = undefined;
					values['controller-support-rating-or-better'] = false;
					tick().then(() => {
						changeSubmitHandler();
					});
				}
			}}
			disabled={disabled}
		>
			<legend>
				<button
					type="button"
					class="plain"
					onclick={() => {
						collapsed['controller-support-rating'] = !collapsed['controller-support-rating'];
					}}
				>
					Controller Support Rating
					<span
						{@attach tooltip({
							snippet: controllerSupportRatingHelp,
							snippetInDefaultBackground: true,
							autoPlacement: true,
							outDelay: 200,
							arrow: true,
							arrowFollowCursor: true
						})}
					>
						<IconHelp style="width: 1.4em; height: 1.4em; color: var(--text-muted);" />
					</span>
					{#if collapsed['controller-support-rating']}
						<ChevronDown style="height: 1.6em; width: 1.6em;" />
					{:else}
						<ChevronUp style="height: 1.6em; width: 1.6em;" />
					{/if}
				</button>
			</legend>

			{#if !collapsed['controller-support-rating']}
				<fieldset
					id="controller-support-rating-select"
					style="display: grid;"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<div style="display: flex; gap: 1em; flex-flow: row wrap;">
						{#each Object.entries(ControllerSupportRating).reverse() as [ratingName, rating] (rating)}
							<label for={`controller-support-rating-${ratingName.toLowerCase()}`}>
								<input
									type="radio"
									id={`controller-support-rating-${ratingName.toLowerCase()}`}
									name="controller-support-rating"
									value={rating}
									bind:group={values['controller-support-rating'] as string}
									onchange={changeSubmitHandler}
								/>
								{#if rating === ControllerSupportRating.Platinum}
									<RatingPlatinum style="width: 1.4em; height: 1.4em;" />
									<span>Platinum</span>
								{:else if rating === ControllerSupportRating.Gold}
									<RatingGold style="width: 1.4em; height: 1.4em;" />
									<span>Gold</span>
								{:else if rating === ControllerSupportRating.Silver}
									<RatingSilver style="width: 1.4em; height: 1.4em;" />
									<span>Silver</span>
								{:else if rating === ControllerSupportRating.Bronze}
									<RatingBronze style="width: 1.4em; height: 1.4em;" />
									<span>Bronze</span>
								{:else if rating === ControllerSupportRating.Stone}
									<RatingCoal style="width: 1.4em; height: 1.4em;" />
									<span>Coal</span>
								{:else if rating === ControllerSupportRating.Wood}
									<RatingNoSupport style="width: 1.4em; height: 1.4em; color: firebrick;" />
									<span>No controller support</span>
								{:else}
									<RatingUnknown style="width: 1.4em; height: 1.4em;" />
									<span>Not yet rated</span>
								{/if}
							</label>
						{/each}
					</div>

					<label for="controller-support-rating-or-better">
						<input
							type="checkbox"
							id="controller-support-rating-or-better"
							name="controller-support-rating-or-better"
							value="true"
							disabled={disabled ||
								values['controller-support-rating'] == undefined ||
								values['controller-support-rating'] == ControllerSupportRating.None ||
								values['controller-support-rating'] == ControllerSupportRating.Platinum}
							bind:checked={values['controller-support-rating-or-better'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<span>Or better</span>
					</label>
				</fieldset>
			{/if}
		</fieldset>
	{/if}

	{#if showAdvancedFilters}
		<fieldset
			id="mixed-input"
			transition:slide={{ duration: 196, easing: cubicInOut }}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				if (target.name !== 'mixed-input-type' && target.name !== 'mixed-input-glyph-flicker') {
					return;
				}

				if (values[target.name] == target.value) {
					values[target.name] = undefined;
					if (target.name === 'mixed-input-type') {
						values['mixed-input-or-better'] = false;
					}
					tick().then(() => {
						changeSubmitHandler();
					});
				}
			}}
			disabled={disabled}
		>
			<legend>
				<button
					type="button"
					class="plain"
					onclick={() => {
						collapsed['mixed-input'] = !collapsed['mixed-input'];
					}}
				>
					Mixed Input
					<span
						{@attach tooltip({
							snippet: controllerSupportHelp,
							snippetInDefaultBackground: true,
							autoPlacement: true,
							outDelay: 100,
							arrow: true,
							arrowFollowCursor: false
						})}
					>
						<IconHelp style="width: 1.4em; height: 1.4em; color: var(--text-muted);" />
					</span>
					{#if collapsed['mixed-input']}
						<ChevronDown style="height: 1.6em; width: 1.6em;" />
					{:else}
						<ChevronUp style="height: 1.6em; width: 1.6em;" />
					{/if}
				</button>
			</legend>

			{#if !collapsed['mixed-input']}
				<fieldset
					id="mixed-input-type"
					style="display: grid;"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<!-- <legend><span>Type</span></legend> -->
					<div style="display: flex; gap: 1em; flex-flow: row wrap;">
						<label for="mixed-input-type-supported">
							<input
								type="radio"
								id="mixed-input-type-supported"
								name="mixed-input-type"
								value="2"
								bind:group={values['mixed-input-type'] as string}
								onchange={() => {
									values['mixed-input-or-better'] = false;
									changeSubmitHandler();
								}}
							/>
							<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
							<span>Supported</span>
						</label>
						<label for="mixed-input-type-requires-mod">
							<input
								type="radio"
								id="mixed-input-type-requires-mod"
								name="mixed-input-type"
								value="3"
								bind:group={values['mixed-input-type'] as string}
								onchange={changeSubmitHandler}
							/>
							<IconMDIChecked style="width: 1.2em; height: 1.2em; color: yellowgreen" />
							<span>Requires Mod</span>
						</label>
						<label for="mixed-input-type-partial">
							<input
								type="radio"
								id="mixed-input-type-partial"
								name="mixed-input-type"
								value="4"
								bind:group={values['mixed-input-type'] as string}
								onchange={changeSubmitHandler}
							/>
							<IcoMdiDash style="width: 1.2em; height: 1.2em; color: orange" />
							<span>Partial</span>
						</label>
						<label for="mixed-input-type-unknown">
							<input
								type="radio"
								id="mixed-input-type-unknown"
								name="mixed-input-type"
								value="0"
								bind:group={values['mixed-input-type'] as string}
								onchange={() => {
									values['mixed-input-or-better'] = false;
									changeSubmitHandler();
								}}
							/>
							<IcoMdiDash style="width: 1.2em; height: 1.2em; color: gray" />
							<span>Unknown</span>
						</label>
						<label for="mixed-input-type-unsupported">
							<input
								type="radio"
								id="mixed-input-type-unsupported"
								name="mixed-input-type"
								value="1"
								bind:group={values['mixed-input-type'] as string}
								onchange={() => {
									values['mixed-input-or-better'] = false;
									changeSubmitHandler();
								}}
							/>
							<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
							<span>Unsupported</span>
						</label>
					</div>

					<label for="mixed-input-or-better">
						<input
							type="checkbox"
							id="mixed-input-or-better"
							name="mixed-input-or-better"
							value="true"
							disabled={disabled ||
								(values['mixed-input-type'] != '3' && values['mixed-input-type'] != '4')}
							bind:checked={values['mixed-input-or-better'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<span>Or better</span>
					</label>
				</fieldset>

				<fieldset
					id="mixed-input-glyph-flicker"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<!-- <legend><span>Glyph Flicker</span></legend> -->
					<label for="mixed-input-glyph-flicker-false">
						<input
							type="radio"
							id="mixed-input-glyph-flicker-false"
							name="mixed-input-glyph-flicker"
							value="false"
							bind:group={values['mixed-input-glyph-flicker'] as string}
							onchange={changeSubmitHandler}
						/>
						<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
						<span>Without Flicker</span>
					</label>
					<label for="mixed-input-glyph-flicker-true">
						<input
							type="radio"
							id="mixed-input-glyph-flicker-true"
							name="mixed-input-glyph-flicker"
							value="true"
							bind:group={values['mixed-input-glyph-flicker'] as string}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
						<span>Flicker</span>
					</label>
				</fieldset>
			{/if}

			<!-- <label
				for="steaminputdb-enhanced"
				transition:slide|global={{ duration: 196, easing: cubicInOut }}
			>
				<input
					type="checkbox"
					id="steaminputdb-enhanced"
					name="steaminputdb-enhanced"
					value="true"
					bind:checked={values['steaminputdb-enhanced'] as boolean}
					onchange={changeSubmitHandler}
				/>
				<span>
					Has Steam Input DB specific info only (TODO: RENAME! DO NOT USE "enhanced" or whatever )</span
				>
			</label>
			<label
				for="steaminputdb-enhanced-exclude"
				transition:slide|global={{ duration: 196, easing: cubicInOut }}
			>
				<input
					type="checkbox"
					id="steaminputdb-enhanced-exclude"
					name="exclude-steaminputdb-enhanced"
					value="true"
					bind:checked={values['exclude-steaminputdb-enhanced'] as boolean}
					onchange={changeSubmitHandler}
				/>
				<span> DOES NOT HAVE prior options whatever </span>
			</label> -->
		</fieldset>
	{/if}

	{#if showAdvancedFilters}
		<fieldset
			id="controller-support-mods"
			transition:slide={{ duration: 196, easing: cubicInOut }}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				if (target.name !== 'controller-support-mods') {
					return;
				}

				if (values[target.name] == target.value) {
					values[target.name] = undefined;
					tick().then(() => {
						changeSubmitHandler();
					});
				}
			}}
			disabled={disabled}
		>
			<legend>
				<button
					type="button"
					class="plain"
					onclick={() => {
						collapsed['controller-support-mods'] = !collapsed['controller-support-mods'];
					}}
				>
					Controller Support Mods
					<span
						{@attach tooltip({
							snippet: controllerSupportHelp,
							snippetInDefaultBackground: true,
							autoPlacement: true,
							outDelay: 100,
							arrow: true,
							arrowFollowCursor: false
						})}
					>
						<IconHelp style="width: 1.4em; height: 1.4em; color: var(--text-muted);" />
					</span>
					{#if collapsed['controller-support-mods']}
						<ChevronDown style="height: 1.6em; width: 1.6em;" />
					{:else}
						<ChevronUp style="height: 1.6em; width: 1.6em;" />
					{/if}
				</button>
			</legend>
			{#if !collapsed['controller-support-mods']}
				<label
					for="controller-support-mods-true"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<input
						type="radio"
						id="controller-support-mods-true"
						name="controller-support-mods"
						value="true"
						bind:group={values['controller-support-mods'] as string}
						onchange={changeSubmitHandler}
					/>
					<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
					<span>Has Mods</span>
				</label>
				<label
					for="controller-support-mods-false"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<input
						type="radio"
						id="controller-support-mods-false"
						name="controller-support-mods"
						value="false"
						bind:group={values['controller-support-mods'] as string}
						onchange={changeSubmitHandler}
					/>
					<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
					<span>No Mods</span>
				</label>
			{/if}
		</fieldset>
	{/if}

	{#if showAdvancedFilters}
		<fieldset
			id="glyphs"
			transition:slide={{ duration: 196, easing: cubicInOut }}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				if (target.name !== 'glyph-autodetect' && target.name !== 'glyph-manual-select') {
					return;
				}

				if (values[target.name] == target.value) {
					values[target.name] = undefined;
					tick().then(() => {
						changeSubmitHandler();
					});
				}
			}}
			disabled={disabled}
		>
			<legend>
				<button
					type="button"
					class="plain"
					onclick={() => {
						collapsed['glyphs'] = !collapsed['glyphs'];
					}}
				>
					Glyphs
					<span
						{@attach tooltip({
							snippet: controllerSupportHelp,
							snippetInDefaultBackground: true,
							autoPlacement: true,
							outDelay: 100,
							arrow: true,
							arrowFollowCursor: false
						})}
					>
						<IconHelp style="width: 1.4em; height: 1.4em; color: var(--text-muted);" />
					</span>
					{#if collapsed['glyphs']}
						<ChevronDown style="height: 1.6em; width: 1.6em;" />
					{:else}
						<ChevronUp style="height: 1.6em; width: 1.6em;" />
					{/if}
				</button>
			</legend>

			{#if !collapsed['glyphs']}
				<fieldset
					id="glyph-autodetect"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<label for="glyph-autodetect-true">
						<input
							type="radio"
							id="glyph-autodetect-true"
							name="glyph-autodetect"
							value="true"
							bind:group={values['glyph-autodetect'] as string}
							onchange={changeSubmitHandler}
						/>
						<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
						<span>Autodetect</span>
					</label>
					<label for="glyph-autodetect-false">
						<input
							type="radio"
							id="glyph-autodetect-false"
							name="glyph-autodetect"
							value="false"
							bind:group={values['glyph-autodetect'] as string}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
						<span>No Autodetect</span>
					</label>
				</fieldset>

				<fieldset
					id="glyph-manual-select"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<label for="glyph-manual-select-true">
						<input
							type="radio"
							id="glyph-manual-select-true"
							name="glyph-manual-select"
							value="true"
							bind:group={values['glyph-manual-select'] as string}
							onchange={changeSubmitHandler}
						/>
						<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
						<span>Manual Override / Lock</span>
					</label>
					<label for="glyph-manual-select-false">
						<input
							type="radio"
							id="glyph-manual-select-false"
							name="glyph-manual-select"
							value="false"
							bind:group={values['glyph-manual-select'] as string}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
						<span>No Manual Override / Lock</span>
					</label>
				</fieldset>

				<fieldset
					id="glyph-controllers"
					class="no-border"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					{#each CONTROLLER_LIST.filter((c) => {
						return c.type === 'controller_xboxone' || c.type === 'controller_triton' || c.type === 'controller_steamcontroller_gordon' || c.type === 'controller_neptune' || c.type === 'controller_steamframe_pair' || c.type === 'controller_ps5' || c.type === 'controller_ps4' || c.type === 'controller_switch_pro' || c.type === 'controller_generic';
					}) as controller (controller.type)}
						<label
							for={`glyph-controller-${controller.type}`}
							transition:slide|global={{ duration: 196, easing: cubicInOut }}
						>
							<input
								type="checkbox"
								id={`glyph-controller-${controller.type}`}
								name={`glyph-controller-${controller.type}`}
								value="true"
								bind:checked={values[`glyph-controller-${controller.type}`] as boolean}
								onchange={changeSubmitHandler}
							/>
							<controller.icon style="width: 1.2em; height: 1.2em;" />
							<span> {controller.niceName} </span>
						</label>
					{/each}
				</fieldset>
			{/if}
		</fieldset>
	{/if}

	{#if showAdvancedFilters}
		<fieldset
			id="steaminputapi"
			transition:slide={{ duration: 196, easing: cubicInOut }}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				if (target.name !== 'siapi-type' && target.name !== 'siapi-camera-support') {
					return;
				}

				if (values[target.name] == target.value) {
					values[target.name] = undefined;
					tick().then(() => {
						changeSubmitHandler();
					});
				}
			}}
			disabled={disabled}
		>
			<legend>
				<button
					type="button"
					class="plain"
					onclick={() => {
						collapsed['steaminputapi'] = !collapsed['steaminputapi'];
					}}
				>
					Steam Input API
					<span
						{@attach tooltip({
							snippet: controllerSupportHelp,
							snippetInDefaultBackground: true,
							autoPlacement: true,
							outDelay: 100,
							arrow: true,
							arrowFollowCursor: false
						})}
					>
						<IconHelp style="width: 1.4em; height: 1.4em; color: var(--text-muted);" />
					</span>
					{#if collapsed['steaminputapi']}
						<ChevronDown style="height: 1.6em; width: 1.6em;" />
					{:else}
						<ChevronUp style="height: 1.6em; width: 1.6em;" />
					{/if}
				</button>
			</legend>

			{#if !collapsed['steaminputapi']}
				<fieldset id="siapi-type" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
					<label for="siapi-type-native-api">
						<input
							type="radio"
							id="siapi-type-native-api"
							name="siapi-type"
							value="3"
							bind:group={values['siapi-type'] as string}
							onchange={changeSubmitHandler}
						/>
						<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
						<span>Native Steam Input API</span>
					</label>
					<label for="siapi-type-required">
						<input
							type="radio"
							id="siapi-type-required"
							name="siapi-type"
							value="4"
							bind:group={values['siapi-type'] as string}
							onchange={changeSubmitHandler}
						/>
						<IconMDIChecked style="width: 1.2em; height: 1.2em; color: orange" />
						<span>Steam Input Required</span>
					</label>
					<label for="siapi-type-virtual-gamepad">
						<input
							type="radio"
							id="siapi-type-virtual-gamepad"
							name="siapi-type"
							value="2"
							bind:group={values['siapi-type'] as string}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiDash style="width: 1.2em; height: 1.2em;" />
						<span>Steam Virtual Gamepad</span>
					</label>
					<label for="siapi-type-none">
						<input
							type="radio"
							id="siapi-type-none"
							name="siapi-type"
							value="1"
							bind:group={values['siapi-type'] as string}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiCross style="width: 1.2em; height: 1.2em;" />
						<span>Steam Input unaware</span>
					</label>
				</fieldset>

				<fieldset
					id="siapi-support-tags"
					transition:slide|global={{ duration: 196, easing: cubicInOut }}
				>
					<label for="siapi-support-ingameactions">
						<input
							type="checkbox"
							id="siapi-support-ingameactions"
							name="siapi-support-ingameactions"
							value="true"
							bind:checked={values['siapi-support-ingameactions'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiSetRight style="width: 1.2em; height: 1.2em;" />
						<span>In-Game Actions</span>
					</label>
					<label for="siapi-support-actionsets">
						<input
							type="checkbox"
							id="siapi-support-actionsets"
							name="siapi-support-actionsets"
							value="true"
							bind:checked={values['siapi-support-actionsets'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IcoActionSets style="width: 1.2em; height: 1.2em;" />
						<span>Action Sets</span>
					</label>
					<label for="siapi-support-xinputactions">
						<input
							type="checkbox"
							id="siapi-support-xinputactions"
							name="siapi-support-xinputactions"
							value="true"
							bind:checked={values['siapi-support-xinputactions'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IcoXbox style="width: 1.2em; height: 1.2em;" />
						<span>XInput Style Actions</span>
					</label>
					<label for="siapi-support-discontinued">
						<input
							type="checkbox"
							id="siapi-support-discontinued"
							name="siapi-support-discontinued"
							value="true"
							bind:checked={values['siapi-support-discontinued'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiCross style="width: 1.2em; height: 1.2em;" />
						<span>Discontinued</span>
					</label>
				</fieldset>

				<fieldset id="siapi-glyphs" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
					<label for="siapi-glyph-steaminputapibuttons">
						<input
							type="checkbox"
							id="siapi-glyph-steaminputapibuttons"
							name="siapi-glyph-steaminputapibuttons"
							value="true"
							bind:checked={values['siapi-glyph-steaminputapibuttons'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IcoSIAPI style="width: 1.2em; height: 1.2em;" />
						<span>Steam Input API Glyphs</span>
					</label>
					<label for="siapi-glyph-ingamebuttons">
						<input
							type="checkbox"
							id="siapi-glyph-ingamebuttons"
							name="siapi-glyph-ingamebuttons"
							value="true"
							bind:checked={values['siapi-glyph-ingamebuttons'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IconMdiGamepad style="width: 1.2em; height: 1.2em;" />
						<span>Steam Input API In-Game Glyphs</span>
					</label>
					<label for="siapi-glyph-steaminputapitexts">
						<input
							type="checkbox"
							id="siapi-glyph-steaminputapitexts"
							name="siapi-glyph-steaminputapitexts"
							value="true"
							bind:checked={values['siapi-glyph-steaminputapitexts'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiDash style="width: 1.2em; height: 1.2em;" />
						<span>Steam Input API Button Text</span>
					</label>
				</fieldset>

				<fieldset id="siapi-camera" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
					<label for="siapi-camera-support-full">
						<input
							type="radio"
							id="siapi-camera-support-full"
							name="siapi-camera-support"
							value="3"
							bind:group={values['siapi-camera-support'] as string}
							onchange={changeSubmitHandler}
						/>
						<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
						<span>Full Camera Support</span>
					</label>
					<label for="siapi-camera-support-partial">
						<input
							type="radio"
							id="siapi-camera-support-partial"
							name="siapi-camera-support"
							value="2"
							bind:group={values['siapi-camera-support'] as string}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiDash style="width: 1.2em; height: 1.2em; color: orange" />
						<span>Partial Camera Support</span>
					</label>
					<label for="siapi-camera-support-none">
						<input
							type="radio"
							id="siapi-camera-support-none"
							name="siapi-camera-support"
							value="1"
							bind:group={values['siapi-camera-support'] as string}
							onchange={changeSubmitHandler}
						/>
						<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
						<span>No Camera Support</span>
					</label>
					<label for="siapi-pixels-per-360-known">
						<input
							type="checkbox"
							id="siapi-pixels-per-360-known"
							name="siapi-pixels-per-360-known"
							value="true"
							bind:checked={values['siapi-pixels-per-360-known'] as boolean}
							onchange={changeSubmitHandler}
						/>
						<IcoDotsPer360 style="width: 1.2em; height: 1.2em;" />
						<span>Pixels Per 360° in DB</span>
					</label>
				</fieldset>
			{/if}
		</fieldset>
	{/if}

	{#if showAdvancedFilters}
		<fieldset
			id="hw-features"
			transition:slide={{ duration: 196, easing: cubicInOut }}
			disabled={disabled}
		>
			<legend>
				<button
					type="button"
					class="plain"
					onclick={() => {
						collapsed['hw-features'] = !collapsed['hw-features'];
					}}
				>
					Hardware Features
					<span
						{@attach tooltip({
							snippet: controllerSupportHelp,
							snippetInDefaultBackground: true,
							autoPlacement: true,
							outDelay: 100,
							arrow: true,
							arrowFollowCursor: false
						})}
					>
						<IconHelp style="width: 1.4em; height: 1.4em; color: var(--text-muted);" />
					</span>
					{#if collapsed['hw-features']}
						<ChevronDown style="height: 1.6em; width: 1.6em;" />
					{:else}
						<ChevronUp style="height: 1.6em; width: 1.6em;" />
					{/if}
				</button>
			</legend>

			{#if !collapsed['hw-features']}
				{#each Object.entries(HWFeatureControllerType) as [familyName, family] (family)}
					<fieldset
						id={`hw-features-${familyName.toLowerCase()}`}
						transition:slide|global={{ duration: 196, easing: cubicInOut }}
					>
						<legend>
							<span>
								{#if family === HWFeatureControllerType.Common}
									<IcoCtrlGeneric style="width: 1.4em;" /> Common
								{:else if family === HWFeatureControllerType.Steam}
									<IcoSteam style="width: 1.4em;" /> Steam
								{:else if family === HWFeatureControllerType.PlayStation}
									<IcoDs5 style="width: 1.2em;" /> PlayStation
								{:else if family === HWFeatureControllerType.Xbox}
									<IcoXbox style="width: 1.2em;" /> Xbox
								{:else if family === HWFeatureControllerType.Nintendo}
									<IcoSwitch style="width: 1.2em;" /> Nintendo
								{/if}
							</span>
						</legend>
						{#each Object.entries(HWFeature).filter( ([, feature]) => HWFeaturesForFamily[family].includes(feature) ) as [featureName, feature] (feature)}
							<label
								for={`hw-feature-${familyName.toLowerCase()}-${featureName.toLowerCase()}`}
							>
								<input
									type="checkbox"
									id={`hw-feature-${familyName.toLowerCase()}-${featureName.toLowerCase()}`}
									name={`hw-feature-${familyName.toLowerCase()}-${featureName.toLowerCase()}`}
									value="true"
									bind:checked={
										values[
											`hw-feature-${familyName.toLowerCase()}-${featureName.toLowerCase()}`
										] as boolean
									}
									onchange={changeSubmitHandler}
								/>
								{#if feature === HWFeature.MotionInputs}
									<IcoGyro style="width: 1.4em; height: 1.4em;" />
									<span>Motion Inputs</span>
								{:else if feature === HWFeature.NativeGyroCamera}
									<IcoDotsPer360 style="width: 1.2em; height: 1.2em;" />
									<span>Native gyro camera</span>
								{:else if feature === HWFeature.Rumble}
									<IcoRumble style="width: 1.2em; height: 1.2em;" />
									<span>Rumble</span>
								{:else if feature === HWFeature.HDHaptics}
									<IcoHaptics style="width: 1.2em; height: 1.2em;" />
									<span>
										{family === HWFeatureControllerType.Steam
											? 'Steam Haptics'
											: 'HD Haptics'}
									</span>
								{:else if feature === HWFeature.Lightbar}
									<IcoLightbar style="width: 1.2em; height: 1.2em;" />
									<span>Lightbar</span>
								{:else if feature === HWFeature.AdaptiveTriggersWired}
									<IcoTrigger style="width: 1.2em; height: 1.2em;" />
									<span>Adaptive Triggers (Wired)</span>
								{:else if feature === HWFeature.AdaptiveTriggersWireless}
									<IcoTrigger style="width: 1.2em; height: 1.2em;" />
									<span>Adaptive Triggers (Wireless)</span>
								{:else if feature === HWFeature.ImpulseTriggers}
									<IcoTrigger style="width: 1.2em; height: 1.2em;" />
									<span>Impulse Triggers</span>
								{:else if feature === HWFeature.Touchpads}
									<IcoTouchpads style="width: 1.2em; height: 1.2em;" />
									<span>Touchpads</span>
								{:else if feature === HWFeature.AudioHaptics}
									<IcoAudioHaptics style="width: 1.2em; height: 1.2em;" />
									<span>Audio-based Haptics</span>
								{:else if feature === HWFeature.Speaker}
									<IcoSpeaker style="width: 1.2em; height: 1.2em;" />
									<span>Speaker / Audio Output</span>
								{/if}
							</label>
						{/each}
					</fieldset>
				{/each}
			{/if}
		</fieldset>
	{/if}
	<!-- {#if showAdvancedFilters}
		<fieldset id="features" transition:slide={{ duration: 196, easing: cubicInOut }} disabled={disabled}>
			<legend
				><button
					type="button"
					class="plain"
					onclick={() => {
						showFeatureFilter = !showFeatureFilter;
					}}
					>Must have features
					{#if showFeatureFilter}
						<Icon icon="mdi:chevron-up" height="1.6em" />
					{:else}
						<Icon icon="mdi:chevron-down" height="1.6em" />
					{/if}
				</button></legend
			>
		</fieldset>
	{/if} -->
{/snippet}

<style lang="postcss">
form {
	display: flex;
	flex-flow: row wrap;
	width: 100%;
	gap: 1em;
	backdrop-filter: blur(12px);
	justify-content: space-evenly;
	align-items: flex-start;

	& > :first-child {
		width: 100%;
		flex-grow: 1;
		gap: 1em;
		width: 100%;
		display: flex;
		flex-flow: row wrap;
		position: relative;
		margin-bottom: 1em;
		:global(> :first-child) {
			flex-grow: 1;
			max-width: max(52ch, 25dvw);
		}
	}

	label {
		display: flex;
		gap: 0.5em;
		align-items: center;
		&:has([disabled]) {
			opacity: 0.5;
			cursor: not-allowed;
		}
	}

	:global(.bpm-select) {
		margin-left: auto;
		font-size: 1.2em;
	}

	& .dropdown {
		width: fit-content;
		/* margin: auto; */
		display: grid;
		grid-template-columns: auto auto;
		gap: 0.5em;
		align-items: center;
		font-size: 1.2em;
		position: relative;
		isolation: isolate;
		border: 1px solid color-mix(in srgb, var(--text-color), transparent 90%);
		padding: 0.5em 1em;
		box-shadow: 0 1px 4px 0 rgb(0 0 0 / 0.25);
		border-radius: 100vw;
		transition: all var(--transition-duration) var(--default-ease);

		& :global([disabled]) {
			opacity: 0.5;
		}

		&:has([disabled]) {
			opacity: 0.5;
		}

		&:hover,
		&:focus-within {
			outline: 0.1em solid var(--color-primary);
			box-shadow: 0 0 1.3em -0.4em var(--color-primary);
		}

		& > :first-child {
			white-space: nowrap;
		}
		:global(> :last-child) {
			content: '';
			color: var(--text-color);
			position: absolute;
			z-index: 1;
			height: 100%;
			width: 1.4em;
			top: 50%;
			translate: 0 -50%;
			right: 0.5em;
			background-size: contain;
			pointer-events: none;
		}
	}
}

select {
	font-style: inherit;
	background: transparent;
	border: 1px solid transparent;
	outline: none;
	color: var(--text-color);
	cursor: pointer;
	appearance: none;
	padding-right: 2em;
	position: relative;
	width: 100%;

	& option {
		color: var(--text-color);
		background: var(--card-color);
	}
}

.no-border {
	border: none;
	box-shadow: none;
}

fieldset {
	border-radius: 0.5em;
	padding: 0 1em;
	gap: 1em;
	display: flex;
	flex-flow: row wrap;
	background: var(--card-background-noise);
	border: 1px solid color-mix(in srgb, var(--text-color), transparent 90%);
	position: relative;
	box-shadow: inset 0.1em 0.2em 0.5em 0 light-dark(#0f0f0f27, #0e0e0e7e);

	transition: all var(--transition-duration);
	&:has(label) {
		padding: 1em;
	}

	&[disabled] {
		opacity: 0.5;
	}

	width: 100%;
	/* width: auto; */
	flex: 1 1 auto;
	justify-content: space-evenly;

	& fieldset {
		width: auto;
		background: transparent;
		/* border: none; */
		/* & legend {
			background: transparent;
			&::before {
				display: none;
			}
		} */
	}

	& legend {
		font-size: 1.1em;
		border-radius: 100vw;
		background: var(--card-background-noise);
		isolation: isolate;
		position: relative;
		& > :first-child {
			padding: 0.25em 0.75em;
			display: block;
		}
		&::before {
			content: '';
			position: absolute;
			inset: 0;
			z-index: -1;
			border-radius: inherit;
			border: 1px solid transparent;
			background: linear-gradient(0deg, transparent 0%, transparent 40%, var(--text-color) 100%)
				border-box;
			mask:
				linear-gradient(black, black) border-box,
				linear-gradient(black, black) padding-box;
			mask-composite: subtract;
			opacity: 0.2;
		}
	}
}

#steaminputapi > fieldset {
	flex-flow: column wrap;
}

#hw-features > fieldset {
	flex: unset;
}

#hw-features {
}

#glyph-controllers {
	width: 100%;
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(25ch, 1fr));
	gap: 1em;
	position: relative;
	inset: 0;

	& input {
		min-width: 1.4em;
		min-height: 1.4em;
	}

	& label {
		display: grid;
		grid-template-columns: min-content min-content auto;
		align-items: center;
		gap: 0.5em;
	}
}

button.plain {
	background: none;
	border: none;
	padding: 0;
	box-shadow: none;
	display: flex !important;
	align-items: center;
	gap: 1ch;
	& > span {
		display: flex;
	}
	&:hover,
	&:focus-visible {
		background-color: color-mix(in srgb, var(--color-primary), transparent 50%);
	}
}
button:not(.plain) {
	color: var(--text-color-dark);
	font-weight: bold;
	background:
		linear-gradient(
			215deg,
			color-mix(in srgb, var(--card-color), transparent 75%) 0%,
			color-mix(in srgb, var(--card-color), transparent 90%) 70%
		),
		var(--bg-noise-transparent);
	background-color: color-mix(in srgb, var(--color-primary), transparent 20%);

	&[disabled] {
		opacity: 0.5;
	}

	&:hover,
	&:focus-visible {
		color: var(--text-color-dark) !important;
		background-color: color-mix(in srgb, var(--color-primary), rgb(128 128 255 / 0.8) 50%);
	}

	&:is(.filter) {
		width: min(100%, 28ch);
		justify-content: center;
		align-items: center;
		margin-left: auto;
	}
}

.show-more {
	width: 100%;
	display: flex;
	justify-content: end;
	& button {
		display: flex;
		gap: 1ch;
		background: none;
		padding: 0.5em 1em;
		color: var(--text-color);
		&:hover,
		&:focus-visible {
			background-color: color-mix(in srgb, var(--color-primary), transparent 75%);
			color: var(--text-color) !important;
		}
	}
}

dl {
	display: flex;
	width: 100%;
	gap: 0.5em;
	align-items: center;
	font-size: 1.2em;
	color: var(--text-color);
	& dt {
		font-weight: bold;
	}
	& dd {
		opacity: 0.8;
	}
}
</style>
