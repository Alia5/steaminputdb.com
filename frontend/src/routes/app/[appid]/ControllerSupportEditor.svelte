<script lang="ts">
import type { components } from '#lib/api/openapi';
import {
	AppGlyphTagType,
	ControllerSupportRating,
	HWFeature,
	HWFeatureControllerType,
	HWFeaturesForFamily,
	SteamInputAPISupportType,
	type ControllerSupportRatingValue
} from '#lib/api/steaminputdbEnums';
import ControllerSupportBronze from '#lib/components/ratings/controller_support/Bronze.svx';
import ControllerSupportGold from '#lib/components/ratings/controller_support/Gold.svx';
import ControllerSupportPlatinum from '#lib/components/ratings/controller_support/Platinum.svx';
import ControllerSupportSilver from '#lib/components/ratings/controller_support/Silver.svx';
import ControllerSupportStone from '#lib/components/ratings/controller_support/Stone.svx';
import MixedInputBronze from '#lib/components/ratings/mixed_input/Bronze.svx';
import MixedInputGold from '#lib/components/ratings/mixed_input/Gold.svx';
import MixedInputPlatinum from '#lib/components/ratings/mixed_input/Platinum.svx';
import MixedInputSilver from '#lib/components/ratings/mixed_input/Silver.svx';
import MixedInputStone from '#lib/components/ratings/mixed_input/Stone.svx';
import SIAPIBronze from '#lib/components/ratings/steaminputapi/Bronze.svx';
import SIAPIGold from '#lib/components/ratings/steaminputapi/Gold.svx';
import SIAPIPlatinum from '#lib/components/ratings/steaminputapi/Platinum.svx';
import SIAPISilver from '#lib/components/ratings/steaminputapi/Silver.svx';
import SIAPIStone from '#lib/components/ratings/steaminputapi/Stone.svx';
import { CONTROLLER_LIST } from '#lib/components/search/controllerlist.svelte';
import { calculateCombinedRating, type suggestRatings } from '#lib/rating';
import { cubicOut } from 'svelte/easing';
import { slide } from 'svelte/transition';

import IcoHaptics from '#lib/assets/icohaptics.svg?component';
import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import RatingUnknown from '#lib/assets/ratings/RatingUnknown.svg?component';
import IcoCtrlGeneric from '#lib/assets/steam_controller_type_svgs/controller_generic.svg?component';
import IcoDs5 from '#lib/assets/steam_controller_type_svgs/ps5.svg?component';
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IcoSwitch from '#lib/assets/steam_controller_type_svgs/switchpro.svg?component';
import IcoXbone from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IcoDotsPer360 from '#lib/components/layout_preview/glyphs/cmnd_dots_per_360_calibration_spin.svg?component';
import IcoTrigger from '#lib/components/layout_preview/glyphs/shared_trigger.svg?component';
import IcoTouchpads from '~icons/fluent/cursor-hover-16-filled';
import IcoRumble from '~icons/fluent/haptic-strong-16-filled';
import IcoGyro from '~icons/game-icons/gyroscope';
import IcoActionSets from '~icons/material-symbols/layers-rounded';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoChevronDown from '~icons/mdi/chevron-down';
import IcoChevronUp from '~icons/mdi/chevron-up';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IconMdiGamepad from '~icons/mdi/controller';
import IconMdiGamepadCircle from '~icons/mdi/gamepad-circle';
import IcoLightbar from '~icons/mdi/lightbulb-on';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';
import IcoPlus from '~icons/mdi/plus';
import IcoMdiSetRight from '~icons/mdi/set-right';
import IcoSteam from '~icons/mdi/steam';
import IcoTrash from '~icons/mdi/trash-can-outline';
import IcoSpeaker from '~icons/mdi/volume';
import IcoAudioHaptics from '~icons/mdi/volume-vibrate';

import { toast } from '#lib/toaster/toaster.svelte';
import { enhance } from '$app/forms';
import { refreshAll } from '$app/navigation';
import IcoCross from '~icons/mdi/close';
import IcoEye from '~icons/mdi/eye';
import IcoFloppy from '~icons/mdi/floppy';
import IcoPencil from '~icons/mdi/pencil';
import ControllerSupport from './ControllerSupport.svelte';
import { getModHostNameNice, getModUrlName } from './modsUrlNames';

let {
	appInfo = $bindable(),
	// eslint-disable-next-line no-useless-assignment
	editControllerSupport = $bindable<boolean>(false),
	// eslint-disable-next-line no-useless-assignment
	headerAppInfo = $bindable(),
	onApply,
	showPreviewButton = true,
	suggestedRatings
}: {
	appInfo: components['schemas']['AppItem'];
	editControllerSupport: boolean;
	headerAppInfo?: components['schemas']['AppItem'];
	onApply?: (info: components['schemas']['SIDBControllerSupport']) => void;
	showPreviewButton?: boolean;
	suggestedRatings?: ReturnType<typeof suggestRatings>;
} = $props();
let steaminputdbInfo = $derived.by(() => {
	const draft = $state({
		...appInfo
	});
	if (!draft?.steaminputdb_info) {
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		draft.steaminputdb_info = {} as any;
	}
	if (!draft?.steaminputdb_info?.mixed_input) {
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		draft.steaminputdb_info!.mixed_input = {} as any;
	}
	if (!draft?.steaminputdb_info?.glyphs) {
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		draft.steaminputdb_info!.glyphs = {} as any;
	}

	if (!draft?.steaminputdb_info?.steaminputapi_support) {
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		draft.steaminputdb_info!.steaminputapi_support = {} as any;
	}

	return draft?.steaminputdb_info as Exclude<
		Required<components['schemas']['AppItem']['steaminputdb_info']>,
		undefined
	>;
});

let preview = $state(false);
let showControllerSupportRatingInfo = $state(false);
let showMixedInputRatingInfo = $state(false);
let showSIAPIRatingInfo = $state(false);
let calculatedTotal = $derived.by(() =>
	calculateCombinedRating({
		rating: {
			controller_support_rating: steaminputdbInfo.controller_support_rating
		},
		mixed_input: {
			type: steaminputdbInfo.mixed_input.type ?? undefined,
			rating: steaminputdbInfo.mixed_input.rating
		},
		steaminputapi_support: {
			type: steaminputdbInfo.steaminputapi_support.steam_input_type ?? undefined,
			rating: steaminputdbInfo.steaminputapi_support.rating
		}
	})
);

let previewAppInfo = $derived({
	...appInfo,
	steaminputdb_info: {
		...steaminputdbInfo,
		steaminputdb_rating_total: steaminputdbInfo.steaminputdb_rating_total || calculatedTotal
	}
});
</script>

<form
	id="controller-support"
	method="POST"
	action="?/patchControllerSupportInfo"
	use:enhance={({ formData }) => {
		const data = previewAppInfo.steaminputdb_info;
		delete (data as Record<string, unknown>).approved_user_report_count;
		formData.set('info', JSON.stringify(data));
		appInfo = previewAppInfo;
		headerAppInfo = undefined;
		editControllerSupport = false;
		return async ({ result }) => {
			if (result.type !== 'success') {
				toast({
					message: 'Failed to save controller support info',
					color: 'firebrick'
				});
			} else {
				editControllerSupport = false;
				window.scrollTo(0, 0);
				toast({
					message: 'Successfully saved controller support info',
					color: 'green'
				});
				await refreshAll();
			}
		};
	}}
>
	{#if preview}
		<strong
			style="color: red; font-size: 1.4em; text-align: center; filter: drop-shadow(0 0 0.75rem black);"
			>Preview Mode</strong
		>
		<ControllerSupport appInfo={previewAppInfo} />
	{:else}
		{@render controllerSupportContent()}
	{/if}
	<div class="form-buttons">
		{#if !preview && showPreviewButton}
			<button
				class="edit-info-button"
				type="button"
				onclick={() => {
					preview = true;
					headerAppInfo = previewAppInfo;
					window.scrollTo(0, 0);
				}}
			>
				<IcoEye style="width: 1.2em; height: 1.2em; " />Preview
			</button>
		{:else if showPreviewButton}
			<button
				class="edit-info-button"
				type="button"
				onclick={() => {
					preview = false;
					headerAppInfo = undefined;
				}}
			>
				<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit
			</button>
		{/if}
		<button
			class="edit-info-button"
			type="button"
			onclick={() => {
				editControllerSupport = false;
				headerAppInfo = undefined;
			}}
		>
			<IcoCross style="width: 1.2em; height: 1.2em; " />Cancel Edit
		</button>
		{#if onApply}
			<button
				type="button"
				class="edit-info-button"
				onclick={() => {
					onApply(steaminputdbInfo);
				}}
			>
				<IcoFloppy style="width: 1.2em; height: 1.2em; " />Apply
			</button>
		{:else}
			<button type="submit" class="edit-info-button">
				<IcoFloppy style="width: 1.2em; height: 1.2em; " />Save
			</button>
		{/if}
	</div>
</form>

{#snippet controllerGlyphSelect(type: string | undefined, niceName: string)}
	{#each CONTROLLER_LIST.filter((c) => {
		return c.type === type;
	}) as controller (controller.type)}
		<div
			style="display: grid; gap: 0.25em; place-items: center; border: 1px solid #ccc2; padding: 0.5em; border-radius: 0.5em;"
		>
			<label for={`glyph-controller-${type}`} style="margin-bottom: 0.5em">
				<input
					type="checkbox"
					id={`glyph-controller-${type}`}
					name={`glyph-controller-${type}`}
					checked={steaminputdbInfo.glyphs.controllers?.some((t) => t.controller_type === type)}
					onchange={() => {
						steaminputdbInfo.glyphs.controllers = steaminputdbInfo.glyphs.controllers ?? [];
						const index = steaminputdbInfo.glyphs.controllers.findIndex(
							(t) => t.controller_type === type
						);
						if (index === -1) {
							steaminputdbInfo.glyphs.controllers.push({
								controller_type: type as 'controller_generic'
							});
						} else {
							steaminputdbInfo.glyphs.controllers.splice(index, 1);
						}
					}}
				/>
				{#if type?.includes('xbox')}
					<IcoXbone style="width: 1.4em; height: 1.4em;" />
				{:else}
					<controller.icon style="width: 1.4em; height: 1.4em;" />
				{/if}
				<span>
					{#if type?.includes?.('xbox')}
						Xbox
					{:else if type?.includes?.('switch')}
						Switch
					{:else}
						{niceName}
					{/if}
				</span>
			</label>
			<input
				type="text"
				placeholder="Tooltip notes..."
				disabled={steaminputdbInfo.glyphs.controllers?.find((t) => t.controller_type === type) ===
					undefined}
				value={steaminputdbInfo.glyphs.controllers?.find((t) => t.controller_type === type)?.notes ??
					''}
				onchange={(e) => {
					const controller = steaminputdbInfo.glyphs.controllers?.find(
						(t) => t.controller_type === type
					);
					if (controller) {
						// eslint-disable-next-line @typescript-eslint/no-explicit-any
						controller.notes = (e.target as any)?.value;
					}
				}}
			/>
		</div>
	{/each}
{/snippet}

{#snippet steamInputAPIGlyphTag(tag: 0 | 1 | 2 | 3, disabled: boolean)}
	<label
		for={`siapi-glyph-${tag}`}
		class={disabled ? 'feature disabled' : 'feature '}
		style="background-color: {tag === AppGlyphTagType.SteamInputAPIButtons
			? '#00dfff'
			: tag === AppGlyphTagType.InGameButtons
				? '#12ff12'
				: 'red'}; gap: 0.5em;"
	>
		<input
			type="checkbox"
			id={`siapi-glyph-${tag}`}
			name={`siapi-glyph-${tag}`}
			disabled={disabled}
			checked={steaminputdbInfo.steaminputapi_support?.glyphs?.includes(tag)}
			onchange={() => {
				steaminputdbInfo.steaminputapi_support = steaminputdbInfo.steaminputapi_support ?? {};
				steaminputdbInfo.steaminputapi_support.glyphs =
					steaminputdbInfo.steaminputapi_support.glyphs ?? [];
				const index = steaminputdbInfo.steaminputapi_support.glyphs.findIndex((t) => t === tag);
				if (index === -1) {
					steaminputdbInfo.steaminputapi_support.glyphs.push(tag);
				} else {
					steaminputdbInfo.steaminputapi_support.glyphs.splice(index, 1);
				}
			}}
		/>
		{#if tag === AppGlyphTagType.SteamInputAPIButtons}
			<IcoSIAPI style="width: 1.4em; height: 1.4em;" /> Steam Input API Glyphs
		{:else if tag === AppGlyphTagType.InGameButtons}
			<IconMdiGamepad style="width: 1.2em; height: 1.2em;" /> Steam Input API In-Game Glyphs
		{:else if tag === AppGlyphTagType.SteamInputAPITexts}
			<IcoMdiDash style="width: 1.2em; height: 1.2em;" /> Steam Input API Button Text
		{/if}
	</label>
{/snippet}

{#snippet hwFeature(
	feature: components['schemas']['HWFeature']['feature'],
	family: components['schemas']['HWFeature']['controller_family']
)}
	{@const entry = steaminputdbInfo.hw_features?.find(
		(f) => f.feature === feature && f.controller_family === family
	)}
	<div style="display: grid; gap: 0.25em; justify-items: center; align-self: start;">
		<label for={`hw-feature-${family}-${feature}`} class="feature">
			<input
				type="checkbox"
				id={`hw-feature-${family}-${feature}`}
				name={`hw-feature-${family}-${feature}`}
				checked={!!entry}
				onchange={() => {
					steaminputdbInfo.hw_features = steaminputdbInfo.hw_features ?? [];
					const index = steaminputdbInfo.hw_features.findIndex(
						(f) => f.feature === feature && f.controller_family === family
					);
					if (index === -1) {
						steaminputdbInfo.hw_features.push({ feature, controller_family: family });
					} else {
						steaminputdbInfo.hw_features.splice(index, 1);
					}
				}}
			/>
			{#if feature === HWFeature.MotionInputs}
				<IcoGyro style="width: 1.4em; height: 1.4em;" /> Motion Inputs
			{:else if feature === HWFeature.NativeGyroCamera}
				<IcoDotsPer360 style="width: 1.2em; height: 1.2em;" /> Native gyro camera
			{:else if feature === HWFeature.Rumble}
				<IcoRumble style="width: 1.2em; height: 1.2em;" /> Rumble
			{:else if feature === HWFeature.HDHaptics}
				<IcoHaptics style="width: 1.2em; height: 1.2em;" />
				{#if family == HWFeatureControllerType.Steam}
					Steam Haptics
				{:else}
					HD Haptics
				{/if}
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
		</label>
		{#if entry}
			<input
				type="text"
				placeholder="Tooltip Notes..."
				style="width: 0; min-width: 100%; box-sizing: border-box;"
				value={entry.notes ?? ''}
				onchange={(e) => {
					entry.notes = e.currentTarget.value;
				}}
			/>
		{/if}
	</div>
{/snippet}

{#snippet steamInputAPISupportTags(tag: number)}
	{#if tag === SteamInputAPISupportType.InGameActions}
		<label for={`siapi-support-${tag}`} class="feature" style="background-color: turquoise; gap: 0.5em;">
			<input
				type="checkbox"
				id={`siapi-support-${tag}`}
				name={`siapi-support-${tag}`}
				checked={steaminputdbInfo.steaminputapi_support?.support_tags?.includes(tag)}
				onchange={() => {
					steaminputdbInfo.steaminputapi_support = steaminputdbInfo.steaminputapi_support ?? {};
					steaminputdbInfo.steaminputapi_support.support_tags =
						steaminputdbInfo.steaminputapi_support.support_tags ?? [];
					const index = steaminputdbInfo.steaminputapi_support.support_tags.findIndex(
						(t) => t === tag
					);
					if (index === -1) {
						steaminputdbInfo.steaminputapi_support.support_tags.push(tag);
					} else {
						steaminputdbInfo.steaminputapi_support.support_tags.splice(index, 1);
					}
				}}
			/>
			<IcoMdiSetRight style="width: 1.2em; height: 1.2em;" />
			<span> In-Game Actions </span>
		</label>
	{:else if tag === SteamInputAPISupportType.ActionSets}
		<label for={`siapi-support-${tag}`} class="feature" style="background-color: yellowgreen">
			<input
				type="checkbox"
				id={`siapi-support-${tag}`}
				name={`siapi-support-${tag}`}
				checked={steaminputdbInfo.steaminputapi_support?.support_tags?.includes(tag)}
				onchange={() => {
					steaminputdbInfo.steaminputapi_support = steaminputdbInfo.steaminputapi_support ?? {};
					steaminputdbInfo.steaminputapi_support.support_tags =
						steaminputdbInfo.steaminputapi_support.support_tags ?? [];
					const index = steaminputdbInfo.steaminputapi_support.support_tags.findIndex(
						(t) => t === tag
					);
					if (index === -1) {
						steaminputdbInfo.steaminputapi_support.support_tags.push(tag);
					} else {
						steaminputdbInfo.steaminputapi_support.support_tags.splice(index, 1);
					}
				}}
			/>
			<IcoActionSets style="width: 1.2em; height: 1.2em;" /> Action Sets
		</label>
	{:else if tag === SteamInputAPISupportType.XInputActions}
		<label for={`siapi-support-${tag}`} class="feature" style="background-color: lightgreen; gap: 0.5em;">
			<input
				type="checkbox"
				id={`siapi-support-${tag}`}
				name={`siapi-support-${tag}`}
				checked={steaminputdbInfo.steaminputapi_support?.support_tags?.includes(tag)}
				onchange={() => {
					steaminputdbInfo.steaminputapi_support = steaminputdbInfo.steaminputapi_support ?? {};
					steaminputdbInfo.steaminputapi_support.support_tags =
						steaminputdbInfo.steaminputapi_support.support_tags ?? [];
					const index = steaminputdbInfo.steaminputapi_support.support_tags.findIndex(
						(t) => t === tag
					);
					if (index === -1) {
						steaminputdbInfo.steaminputapi_support.support_tags.push(tag);
					} else {
						steaminputdbInfo.steaminputapi_support.support_tags.splice(index, 1);
					}
				}}
			/>
			<IcoXbone style="width: 1.2em; height: 1.2em;" /> XInput Style Actions
		</label>
	{:else if tag === SteamInputAPISupportType.Discontinued}
		<label for={`siapi-support-${tag}`} class="feature" style="background-color: red; gap: 0.5em;">
			<input
				type="checkbox"
				id={`siapi-support-${tag}`}
				name={`siapi-support-${tag}`}
				checked={steaminputdbInfo.steaminputapi_support?.support_tags?.includes(tag)}
				onchange={() => {
					steaminputdbInfo.steaminputapi_support = steaminputdbInfo.steaminputapi_support ?? {};
					steaminputdbInfo.steaminputapi_support.support_tags =
						steaminputdbInfo.steaminputapi_support.support_tags ?? [];
					const index = steaminputdbInfo.steaminputapi_support.support_tags.findIndex(
						(t) => t === tag
					);
					if (index === -1) {
						steaminputdbInfo.steaminputapi_support.support_tags.push(tag);
					} else {
						steaminputdbInfo.steaminputapi_support.support_tags.splice(index, 1);
					}
				}}
			/>
			<IcoMdiCross style="width: 1.2em; height: 1.2em;" /> Discontinued
		</label>
	{/if}
{/snippet}

{#snippet ratingIcon(rating: ControllerSupportRatingValue, siapi?: boolean)}
	{#if rating === ControllerSupportRating.Platinum}
		<RatingPlatinum /> Platinum
	{:else if rating === ControllerSupportRating.Gold}
		<RatingGold /> Gold
	{:else if rating === ControllerSupportRating.Silver}
		<RatingSilver /> Silver
	{:else if rating === ControllerSupportRating.Bronze}
		<RatingBronze /> Bronze
	{:else if rating === ControllerSupportRating.Stone}
		<RatingCoal /> Coal
	{:else if rating === ControllerSupportRating.Wood}
		<RatingNoSupport style=" color: firebrick;" /> None
	{:else}
		<RatingUnknown />
		{#if siapi}
			N/A
		{:else}Not rated{/if}
	{/if}
{/snippet}

{#snippet controllerSupportContent()}
	<div class="card glass">
		<section class="group">
			<section id="mixed-input" class="info-group">
				<h3><IcoMixedInput style="width: 2em; height: 2em;" />Mixed Input</h3>
				<div>
					<div>
						<fieldset
							id="mixed-input-type"
							onclickcapture={(e) => {
								const target = e.target;
								if (!(target instanceof HTMLInputElement)) {
									return;
								}
								if (target.type !== 'radio') {
									return;
								}
								if (`${steaminputdbInfo.mixed_input.type}` === target.value) {
									steaminputdbInfo.mixed_input.type = undefined;
								}
							}}
						>
							<label for="mixed-input-type-supported">
								<input
									type="radio"
									id="mixed-input-type-supported"
									name="mixed-input-type"
									value={2}
									bind:group={steaminputdbInfo.mixed_input.type}
								/>
								<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
								<span>Supported</span>
							</label>
							<label for="mixed-input-type-requires-mod">
								<input
									type="radio"
									id="mixed-input-type-requires-mod"
									name="mixed-input-type"
									value={3}
									bind:group={steaminputdbInfo.mixed_input.type}
								/>
								<IconMDIChecked style="width: 1.2em; height: 1.2em; color: yellowgreen" />
								<span>Requires Mod</span>
							</label>
							<label for="mixed-input-type-partial">
								<input
									type="radio"
									id="mixed-input-type-partial"
									name="mixed-input-type"
									value={4}
									bind:group={steaminputdbInfo.mixed_input.type}
								/>
								<IcoMdiDash style="width: 1.2em; height: 1.2em; color: orange" />
								<span>Partial</span>
							</label>
							<label for="mixed-input-type-unknown">
								<input
									type="radio"
									id="mixed-input-type-unknown"
									name="mixed-input-type"
									value={0}
									bind:group={steaminputdbInfo.mixed_input.type}
								/>
								<IcoMdiDash style="width: 1.2em; height: 1.2em; color: gray" />
								<span>Unknown</span>
							</label>
							<label for="mixed-input-type-unsupported">
								<input
									type="radio"
									id="mixed-input-type-unsupported"
									name="mixed-input-type"
									value={1}
									bind:group={steaminputdbInfo.mixed_input.type}
								/>
								<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
								<span>Unsupported</span>
							</label>
						</fieldset>
						<fieldset
							id="mixed-input-glyph-flicker"
							onclickcapture={(e) => {
								const target = e.target;
								if (!(target instanceof HTMLInputElement)) {
									return;
								}
								if (target.type !== 'radio') {
									return;
								}
								if (`${steaminputdbInfo.mixed_input.glyph_flicker}` === target.value) {
									steaminputdbInfo.mixed_input.glyph_flicker = undefined;
								}
							}}
						>
							<label for="mixed-input-glyph-flicker-false">
								<input
									type="radio"
									id="mixed-input-glyph-flicker-false"
									name="mixed-input-glyph-flicker"
									value={false}
									bind:group={steaminputdbInfo.mixed_input.glyph_flicker}
								/>
								<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
								<span>Without Flicker</span>
							</label>
							<label for="mixed-input-glyph-flicker-true">
								<input
									type="radio"
									id="mixed-input-glyph-flicker-true"
									name="mixed-input-glyph-flicker"
									value={true}
									bind:group={steaminputdbInfo.mixed_input.glyph_flicker}
								/>
								<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
								<span>Flicker</span>
							</label>
						</fieldset>
					</div>
				</div>
			</section>
			<section id="glyphs" class="info-group">
				<h3><IconMdiGamepadCircle style="width: 1.6em; height: 1.6em;" /> Glyphs</h3>
				<div>
					<span>Provides Glyphs specific to...</span>
					<div class="ctrl-glyphs">
						<!-- eslint-disable prettier/prettier -->
						{#each CONTROLLER_LIST.filter((c) => {
                            return c.type === 'controller_xboxone'
                                || c.type === 'controller_triton'
                                || c.type === 'controller_steamcontroller_gordon'
                                || c.type === 'controller_neptune'
                                || c.type === 'controller_steamframe_pair'
                                || c.type === 'controller_ps5'
                                || c.type === 'controller_ps4'
                                || c.type === 'controller_switch_pro'
                                || c.type === 'controller_generic'
                                ;
						}) as controller (controller.type)}
							{@render controllerGlyphSelect(controller.type, controller.niceName)}
						{/each}
                    <!-- eslint-enable prettier/prettier -->
					</div>
					<div>
						<fieldset
							id="glyph-autodetect"
							onclickcapture={(e) => {
								const target = e.target;
								if (!(target instanceof HTMLInputElement)) {
									return;
								}
								if (target.type !== 'radio') {
									return;
								}
								if (`${steaminputdbInfo.glyphs.autodetect}` === target.value) {
									steaminputdbInfo.glyphs.autodetect = undefined;
								}
							}}
						>
							<label for="glyph-autodetect-true">
								<input
									type="radio"
									id="glyph-autodetect-true"
									name="glyph-autodetect"
									value={true}
									bind:group={steaminputdbInfo.glyphs.autodetect}
								/>
								<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
								<span>Autodetect</span>
							</label>
							<label for="glyph-autodetect-false">
								<input
									type="radio"
									id="glyph-autodetect-false"
									name="glyph-autodetect"
									value={false}
									bind:group={steaminputdbInfo.glyphs.autodetect}
								/>
								<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
								<span>No Autodetect</span>
							</label>
						</fieldset>
						<fieldset
							id="glyph-manual-select"
							onclickcapture={(e) => {
								const target = e.target;
								if (!(target instanceof HTMLInputElement)) {
									return;
								}
								if (target.type !== 'radio') {
									return;
								}
								if (`${steaminputdbInfo.glyphs.manual_select}` === target.value) {
									steaminputdbInfo.glyphs.manual_select = undefined;
								}
							}}
						>
							<label for="glyph-manual-select-true">
								<input
									type="radio"
									id="glyph-manual-select-true"
									name="glyph-manual-select"
									value={true}
									bind:group={steaminputdbInfo.glyphs.manual_select}
								/>
								<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
								<span>Manual Override / Lock</span>
							</label>
							<label for="glyph-manual-select-false">
								<input
									type="radio"
									id="glyph-manual-select-false"
									name="glyph-manual-select"
									value={false}
									bind:group={steaminputdbInfo.glyphs.manual_select}
								/>
								<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
								<span>No Manual Override / Lock</span>
							</label>
						</fieldset>
					</div>
					{#if (steaminputdbInfo.steaminputapi_support?.steam_input_type ?? 0) <= 1}
						<em style="margin-top: 1em;"
							>Requires Steam Input Type to be other than <code>Unknown</code> or
							<code>Steam Input unaware</code>
						</em>
					{/if}
					<div>
						{#each Object.values(AppGlyphTagType).filter((t) => {
							return t !== AppGlyphTagType.Unknown;
						}) as tag (tag)}
							{@render steamInputAPIGlyphTag(
								tag,
								(steaminputdbInfo.steaminputapi_support?.steam_input_type ?? 0) <= 1
							)}
						{/each}
					</div>
				</div>
			</section>
		</section>

		<div class="group">
			<section id="hw-features" class="info-group" style="margin-top: 1em;">
				<h3><IconMdiGamepad style="width: 1.6em; height: 1.6em;" /> Hardware Features</h3>
				<div>
					{#each Object.values(HWFeatureControllerType) as family_tag (family_tag)}
						{#if family_tag == HWFeatureControllerType.Common}
							<div>
								<IcoCtrlGeneric style="width: 1.4em;" />
								<span>Common</span>
							</div>
							<div>
								{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
									{@render hwFeature(feature, family_tag)}
								{/each}
							</div>
						{:else if family_tag == HWFeatureControllerType.Steam}
							<div class="feature-group-header">
								<IcoSteam style="width: 1.4em;" />
								<span>Steam</span>
							</div>
							<div>
								{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
									{@render hwFeature(feature, family_tag)}
								{/each}
							</div>
						{:else if family_tag == HWFeatureControllerType.PlayStation}
							<div class="feature-group-header">
								<IcoDs5 style="width: 1.2em" />
								<span>PlayStation</span>
							</div>
							<div>
								{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
									{@render hwFeature(feature, family_tag)}
								{/each}
							</div>
						{:else if family_tag == HWFeatureControllerType.Xbox}
							<div class="feature-group-header">
								<IcoXbone style="width: 1.2em;" />
								<span>Xbox</span>
							</div>
							<div>
								{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
									{@render hwFeature(feature, family_tag)}
								{/each}
							</div>
						{:else if family_tag == HWFeatureControllerType.Nintendo}
							<div class="feature-group-header">
								<IcoSwitch style="width:1.2em;" />
								<span>Nintendo</span>
							</div>
							<div>
								{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
									{@render hwFeature(feature, family_tag)}
								{/each}
							</div>
						{/if}
					{/each}
				</div>
			</section>
			<section id="steaminputapi" class="info-group" style="margin-bottom: 1em">
				<div>
					<h3><IcoSIAPI style="width: 2em; height: 2em;" /> Steam Input API Support</h3>
				</div>
				<div>
					<fieldset
						id="siapi-type"
						onclickcapture={(e) => {
							const target = e.target;
							if (!(target instanceof HTMLInputElement)) {
								return;
							}
							if (target.type !== 'radio') {
								return;
							}
							if (
								`${steaminputdbInfo.steaminputapi_support.steam_input_type}` === target.value
							) {
								steaminputdbInfo.steaminputapi_support.steam_input_type = undefined;
							}
						}}
					>
						<label for="siapi-type-native-api">
							<input
								type="radio"
								id="siapi-type-native-api"
								name="siapi-type"
								value={3}
								bind:group={steaminputdbInfo.steaminputapi_support.steam_input_type}
							/>
							<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
							<span>Native Steam Input API</span>
						</label>
						<label for="siapi-type-required">
							<input
								type="radio"
								id="siapi-type-required"
								name="siapi-type"
								value={4}
								bind:group={steaminputdbInfo.steaminputapi_support.steam_input_type}
							/>
							<IconMDIChecked style="width: 1.2em; height: 1.2em; color: orange" />
							<span>Steam Input Required</span>
						</label>
						<label for="siapi-type-virtual-gamepad">
							<input
								type="radio"
								id="siapi-type-virtual-gamepad"
								name="siapi-type"
								value={2}
								bind:group={steaminputdbInfo.steaminputapi_support.steam_input_type}
							/>
							<IcoMdiDash style="width: 1.2em; height: 1.2em;" />
							<span>Steam Virtual Gamepad</span>
						</label>
						<label for="siapi-type-none">
							<input
								type="radio"
								id="siapi-type-none"
								name="siapi-type"
								value={1}
								bind:group={steaminputdbInfo.steaminputapi_support.steam_input_type}
							/>
							<IcoMdiCross style="width: 1.2em; height: 1.2em;" />
							<span>Steam Input unaware</span>
						</label>
						<label for="siapi-type-unknown">
							<input
								type="radio"
								id="siapi-type-unknown"
								name="siapi-type"
								value={0}
								bind:group={steaminputdbInfo.steaminputapi_support.steam_input_type}
							/>
							<IcoMdiDash style="width: 1.2em; height: 1.2em; color: gray" />
							<span>Unknown</span>
						</label>
					</fieldset>
				</div>

				<div>
					<fieldset
						id="siapi-camera"
						onclickcapture={(e) => {
							const target = e.target;
							if (!(target instanceof HTMLInputElement)) {
								return;
							}
							if (target.type !== 'radio') {
								return;
							}
							if (`${steaminputdbInfo.steaminputapi_support.camera_support}` === target.value) {
								steaminputdbInfo.steaminputapi_support.camera_support = undefined;
							}
						}}
					>
						<label for="siapi-camera-support-full">
							<input
								type="radio"
								id="siapi-camera-support-full"
								name="siapi-camera-support"
								value={3}
								bind:group={steaminputdbInfo.steaminputapi_support.camera_support}
							/>
							<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
							<span>Full Camera Support</span>
						</label>
						<label for="siapi-camera-support-partial">
							<input
								type="radio"
								id="siapi-camera-support-partial"
								name="siapi-camera-support"
								value={2}
								bind:group={steaminputdbInfo.steaminputapi_support.camera_support}
							/>
							<IcoMdiDash style="width: 1.2em; height: 1.2em; color: orange" />
							<span>Partial Camera Support</span>
						</label>
						<label for="siapi-camera-support-unknown">
							<input
								type="radio"
								id="siapi-camera-support-unknown"
								name="siapi-camera-support"
								value={0}
								bind:group={steaminputdbInfo.steaminputapi_support.camera_support}
							/>
							<IcoMdiDash style="width: 1.2em; height: 1.2em; color: gray" />
							<span>Unknown</span>
						</label>
						<label for="siapi-camera-support-none">
							<input
								type="radio"
								id="siapi-camera-support-none"
								name="siapi-camera-support"
								value={1}
								bind:group={steaminputdbInfo.steaminputapi_support.camera_support}
							/>
							<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
							<span>No Camera Support</span>
						</label>
					</fieldset>
					<div style="gap: 1em;">
						<span style="display: flex; align-items: center; gap: 0.5ch;"
							><IcoDotsPer360 style="width: 1.6em; height: 1.6em;" />Pixels Per 360°
						</span>
						<input
							type="text"
							placeholder="Enter &quot;Native&quot; or value..."
							bind:value={steaminputdbInfo.steaminputapi_support.pixels_per_360}
						/>
					</div>
				</div>
				<div>
					<div>
						{#each Object.values(SteamInputAPISupportType) as tag (tag)}
							{@render steamInputAPISupportTags(tag)}
						{/each}
					</div>
				</div>
			</section>
		</div>
	</div>
	<aside>
		<div class="card glass">
			<h3>Ratings</h3>
			<p>
				Ideally, you'd leave the automatically placed rating suggestions
				<br />as those are the weighted average of all user reports combined
			</p>
			<p>Change only if needed or deviating too far from documented tiers</p>
			<p>You can click on the currently selected rating to revert to suggested values</p>
			<strong>Total</strong>
			<fieldset
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steaminputdbInfo.steaminputdb_rating_total}` === target.value) {
						steaminputdbInfo.steaminputdb_rating_total =
							suggestedRatings?.total ?? calculatedTotal;
					}
				}}
			>
				<div>
					<span
						>Individual <em
							style="font-weight: normal; color: var(--text-muted); font-size: 0.9em"
							>(selected, disregarding reports)</em
						></span
					>
					<span> {@render ratingIcon(calculatedTotal)}</span>
				</div>
				{#if suggestedRatings}
					<div>
						<span
							>Combined <em
								style="font-weight: normal; color: var(--text-muted); font-size: 0.9em"
								>(all reports)</em
							></span
						>
						<span> {@render ratingIcon(suggestedRatings.total)}</span>
					</div>
				{/if}
				{#each Object.values(ControllerSupportRating)
					.filter((rating) => rating !== ControllerSupportRating.None)
					.toReversed() as rating (rating)}
					<label for={`rating-total-${rating}`}>
						<input
							type="radio"
							id={`rating-total-${rating}`}
							name="rating-total"
							value={rating}
							bind:group={steaminputdbInfo.steaminputdb_rating_total}
						/>
						{@render ratingIcon(rating)}
					</label>
				{/each}
			</fieldset>
			<strong>
				General controller support
				<button
					type="button"
					onclick={() => (showControllerSupportRatingInfo = !showControllerSupportRatingInfo)}
				>
					{showControllerSupportRatingInfo ? 'Hide' : 'Show'} Tiers
					{#if showControllerSupportRatingInfo}
						<IcoChevronUp />
					{:else}
						<IcoChevronDown />
					{/if}
				</button>
			</strong>
			{#if showControllerSupportRatingInfo}
				<div class="rating-info" transition:slide={{ duration: 196, easing: cubicOut }}>
					{#each Object.values(ControllerSupportRating)
						.filter((rating) => rating >= ControllerSupportRating.Stone)
						.toReversed() as rating (rating)}
						<span>{@render ratingIcon(rating)}</span>
						<div class="muted">
							{#if rating === ControllerSupportRating.Platinum}
								<ControllerSupportPlatinum />
							{:else if rating === ControllerSupportRating.Gold}
								<ControllerSupportGold />
							{:else if rating === ControllerSupportRating.Silver}
								<ControllerSupportSilver />
							{:else if rating === ControllerSupportRating.Bronze}
								<ControllerSupportBronze />
							{:else}
								<ControllerSupportStone />
							{/if}
						</div>
					{/each}
				</div>
			{/if}
			<fieldset
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steaminputdbInfo.controller_support_rating}` === target.value) {
						steaminputdbInfo.controller_support_rating =
							suggestedRatings?.controllerSupport ?? ControllerSupportRating.None;
					}
				}}
			>
				{#each Object.values(ControllerSupportRating).toReversed() as rating (rating)}
					<label for={`rating-controller-support-${rating}`}>
						<input
							type="radio"
							id={`rating-controller-support-${rating}`}
							name="rating-controller-support"
							value={rating}
							bind:group={steaminputdbInfo.controller_support_rating}
						/>
						<span>
							{@render ratingIcon(rating)}
						</span>
					</label>
				{/each}
			</fieldset>
			<strong>
				Mixed Input
				<button type="button" onclick={() => (showMixedInputRatingInfo = !showMixedInputRatingInfo)}>
					{showMixedInputRatingInfo ? 'Hide' : 'Show'} Tiers
					{#if showMixedInputRatingInfo}
						<IcoChevronUp />
					{:else}
						<IcoChevronDown />
					{/if}
				</button>
			</strong>
			{#if showMixedInputRatingInfo}
				<div class="rating-info" transition:slide={{ duration: 196, easing: cubicOut }}>
					{#each Object.values(ControllerSupportRating)
						.filter((rating) => rating >= ControllerSupportRating.Stone)
						.toReversed() as rating (rating)}
						<span>{@render ratingIcon(rating)}</span>
						<div class="muted">
							{#if rating === ControllerSupportRating.Platinum}
								<MixedInputPlatinum />
							{:else if rating === ControllerSupportRating.Gold}
								<MixedInputGold />
							{:else if rating === ControllerSupportRating.Silver}
								<MixedInputSilver />
							{:else if rating === ControllerSupportRating.Bronze}
								<MixedInputBronze />
							{:else}
								<MixedInputStone />
							{/if}
						</div>
					{/each}
				</div>
			{/if}
			<fieldset
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steaminputdbInfo.mixed_input.rating}` === target.value) {
						steaminputdbInfo.mixed_input.rating = suggestedRatings?.mixedInput;
					}
				}}
			>
				{#each Object.values(ControllerSupportRating).toReversed() as rating (rating)}
					<label for={`rating-mixed-input-${rating}`}>
						<input
							type="radio"
							id={`rating-mixed-input-${rating}`}
							name="rating-mixed-input"
							value={rating}
							bind:group={steaminputdbInfo.mixed_input.rating}
						/>
						<span>
							{@render ratingIcon(rating)}
						</span>
					</label>
				{/each}
			</fieldset>
			<strong>
				Steam Input API
				<button type="button" onclick={() => (showSIAPIRatingInfo = !showSIAPIRatingInfo)}>
					{showSIAPIRatingInfo ? 'Hide' : 'Show'} Tiers
					{#if showSIAPIRatingInfo}
						<IcoChevronUp />
					{:else}
						<IcoChevronDown />
					{/if}
				</button>
			</strong>
			{#if showSIAPIRatingInfo}
				<div class="rating-info" transition:slide={{ duration: 196, easing: cubicOut }}>
					{#each Object.values(ControllerSupportRating)
						.filter((rating) => rating >= ControllerSupportRating.Stone)
						.toReversed() as rating (rating)}
						<span>{@render ratingIcon(rating)}</span>
						<div class="muted">
							{#if rating === ControllerSupportRating.Platinum}
								<SIAPIPlatinum />
							{:else if rating === ControllerSupportRating.Gold}
								<SIAPIGold />
							{:else if rating === ControllerSupportRating.Silver}
								<SIAPISilver />
							{:else if rating === ControllerSupportRating.Bronze}
								<SIAPIBronze />
							{:else}
								<SIAPIStone />
							{/if}
						</div>
					{/each}
				</div>
			{/if}
			<fieldset
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steaminputdbInfo.steaminputapi_support.rating}` === target.value) {
						steaminputdbInfo.steaminputapi_support.rating = suggestedRatings?.steamInputAPI;
					}
				}}
			>
				{#each Object.values(ControllerSupportRating)
					.filter((rating) => rating !== ControllerSupportRating.Wood)
					.toReversed() as rating (rating)}
					<label for={`rating-siapi-${rating}`}>
						<input
							type="radio"
							id={`rating-siapi-${rating}`}
							name="rating-siapi"
							value={rating}
							bind:group={steaminputdbInfo.steaminputapi_support.rating}
						/>
						<span>
							{@render ratingIcon(rating, true)}
						</span>
					</label>
				{/each}
			</fieldset>
		</div>
		<div class="card glass">
			<h3 class="additional-info-header">Any extra Information</h3>
			<span>Markdown is supported!</span>
			<a href="https://www.markdownguide.org/basic-syntax/" target="_blank" rel="noopener noreferrer"
				>Markdown Cheat Sheet</a
			>
			<div class="notes-container">
				<div class="notes">
					<h3><IcoMixedInput style="width: 1.4em; height: 1.4em;" />Mixed Input</h3>
					<textarea
						placeholder="Extra information related to Mixed Input..."
						style="width: 0; min-width: 100%; resize: vertical;"
						bind:value={steaminputdbInfo.mixed_input.notes}></textarea>
				</div>
				<div class="notes">
					<h3><IconMdiGamepadCircle style="width: 1.2em; height: 1.2em;" /> Glyphs</h3>
					<textarea
						placeholder="Extra information related to Glyphs..."
						style="width: 0; min-width: 100%; resize: vertical;"
						bind:value={steaminputdbInfo.glyphs.notes}></textarea>
				</div>
				<div class="notes">
					<h3><IcoSIAPI style="width: 1.4em; height: 1.4em;" /> Steam Input</h3>
					<textarea
						placeholder="Extra information related to Steam Input..."
						style="width: 0; min-width: 100%; resize: vertical;"
						bind:value={steaminputdbInfo.steaminputapi_support.notes}></textarea>
				</div>
				<div class="notes">
					<h3><IconMdiGamepad style="width: 1.2em; height: 1.2em;" /> Hardware Features</h3>
					<textarea
						placeholder="Extra information related to Hardware Features..."
						style="width: 0; min-width: 100%; resize: vertical;"
						bind:value={steaminputdbInfo.hw_feature_notes}></textarea>
				</div>
				<div class="notes">
					<h3>Additional Information</h3>
					<textarea
						placeholder="Any additional info here..."
						style="width: 0; min-width: 100%; resize: vertical;"
						bind:value={steaminputdbInfo.controller_support_notes}></textarea>
				</div>
			</div>

			<div class="mod-link-list">
				<strong style="padding-top: 1.5em;">Mixed Input / Controller support Mods </strong>
				{#each steaminputdbInfo.mixed_input.mixed_input_mods ?? [] as mod, idx (idx)}
					<div
						style="display: flex; gap: 0.5em; width: 100%; align-items: center; overflow: hidden; padding-right: 0.25em;"
					>
						<!-- eslint-disable-next-line -->
					<a href={mod.url}
							target="_blank"
							rel="noopener noreferrer"
							style="min-width: 0; width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;"
						>
							{mod.name
								? `${mod.name} (${getModHostNameNice(mod.url)})`
								: getModUrlName(mod.url)}
						</a>
						<button
							type="button"
							style="padding: 0.75em;"
							onclick={() => {
								steaminputdbInfo.mixed_input.mixed_input_mods?.splice(idx, 1);
							}}
						>
							<IcoTrash style="width: 1.2em; height: 1.2em;" />
						</button>
					</div>
				{/each}
				<div
					style="display: flex; gap: 0.5em; align-items: center; width: 100%; overflow: clip; overflow-clip-margin: 2em;"
				>
					<div
						style="display: grid; gap: 0.5em; align-items: center; width: 100%; overflow: clip; overflow-clip-margin: 2em;"
					>
						<input type="url" placeholder="https://..." style="min-width: 0;" />
						<input type="text" placeholder="Name (Optional)" style="min-width: 0;" />
					</div>
					<button
						type="button"
						style="padding: 0.75em;"
						onclick={(e) => {
							const urlInput = e.currentTarget.previousElementSibling
								?.firstChild as HTMLInputElement;
							const nameInput = e.currentTarget.previousElementSibling
								?.lastChild as HTMLInputElement;
							let url = urlInput.value.trim();
							try {
								const parsed = new URL(url);
								const hasHost = !!parsed.host;
								const hasTLD = !!parsed.hostname.split('.').pop();
								if (!hasHost || !hasTLD) {
									throw new Error('Invalid URL');
								}
							} catch (_) {
								// TODO
								toast({
									message: 'Invalid URL',
									color: 'firebrick',
									duration: 5000
								});
								return;
							}
							if (!url) {
								return;
							}
							steaminputdbInfo.mixed_input.mixed_input_mods =
								steaminputdbInfo.mixed_input.mixed_input_mods ?? [];
							steaminputdbInfo.mixed_input.mixed_input_mods.push({
								url,
								name: nameInput.value.trim()
							});
							urlInput.value = '';
							nameInput.value = '';
						}}
					>
						<IcoPlus style="width: 1.2em; height: 1.2em;" />
					</button>
				</div>
			</div>
		</div>
	</aside>
{/snippet}

<style lang="postcss">
#controller-support {
	display: flex;
	flex-flow: row wrap;
	overflow: clip;
	overflow-clip-margin: 2em;

	--gap: 1em;
	--info-min-width: 42ch;
	width: 100%;
	align-items: stretch;

	gap: 1em;
	& > :first-child {
		flex: 3 1 var(--info-min-width);
		min-width: 0;
		display: grid;
		align-content: start;
		gap: 1em;
	}
	& > aside {
		flex: 1 1 24ch;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
		gap: 1em;
		& > :first-child {
			display: grid;
			gap: 0.5em;

			& fieldset:first-of-type {
				& > div {
					width: 100%;
					display: flex;
					align-items: center;
					gap: 1em;
					font-size: 1.05em;
					justify-content: center;
					& > span:first-of-type {
						font-weight: bold;
					}
					& > * {
						display: flex;
						align-items: center;
						gap: 1ch;
					}
				}
			}

			& :global(svg) {
				width: 1.4em;
				height: 1.4em;
			}

			& label > span {
				display: flex;
				align-items: center;
				gap: 1ch;
			}

			& > strong {
				display: flex;
				align-items: center;
				gap: 1ch;
				& > button {
					margin-left: auto;
					font-size: 0.9em;
				}
			}

			& .rating-info {
				display: grid;
				gap: 0.5em;
				padding: 0 1em;
				& > span {
					display: flex;
					align-items: center;
					gap: 1ch;
					font-weight: bold;
				}
				& :global(ul) {
					margin: 0;
					padding-left: 2em;
				}
			}
		}
		& > :last-child {
			min-width: 0;
			display: flex;
			flex-flow: column nowrap;
			align-items: stretch;
			gap: 1em;
			flex: 1 0 auto;
		}
		& .mod-link-list {
			display: grid;
			gap: 0.5em;
		}
	}
}

.additional-info-header {
	font-size: 1.4em;
	font-weight: bold;
}

.notes-container {
	height: 100%;
	display: grid;
	gap: 1em;
}

h3 {
	align-items: center;
	display: flex;
	gap: 0.5ch;
}

.feature-group-header {
	margin-top: 1em;
}

.group {
	display: flex;
	flex-flow: column wrap;
	gap: 1em;
	justify-content: space-evenly;
	align-items: center;
}

.info-group {
	display: flex;
	flex-flow: column wrap;
	gap: 1em;
	align-items: center;
	& > div {
		display: grid;
		align-items: center;
		justify-items: center;
		gap: 0.5em;
		& > div {
			display: flex;
			flex-flow: row wrap;
			gap: 0.5em;
			align-items: center;
			justify-content: center;
		}
	}
	.ctrl-glyphs {
		display: flex;
		flex-flow: row wrap;
		gap: 1em;
		align-items: center;
	}
}

#steaminputapi {
	display: flex;
	flex-flow: row wrap;
	gap: 1em;
	align-items: center;
	justify-content: space-evenly;
	& > :first-child,
	& > :last-child {
		width: 100%;
		flex-basis: 100%;
		text-align: center;
	}
}

#mixed-input {
	display: flex;
	flex-flow: column wrap;
	gap: 1em;
	align-items: center;
	& > div {
		display: grid;
		align-items: center;
		justify-items: center;
		gap: 0.5em;
		& > div {
			display: flex;
			flex-flow: row wrap;
			gap: 0.5em;
			align-items: center;
		}
	}
}
.notes {
	display: flex !important;
	flex-flow: column !important;
	gap: 0.5ch;
	width: 100%;
	min-width: 100%;
	justify-content: center;
	margin-top: 1em;
}

.feature {
	display: flex;
	align-items: center;
	gap: 0.2ch;
	padding: 0.4em 0.6em;
	border-radius: var(--border-radius);
	box-shadow: var(--card-shadow);
	background: var(--card-background-noise);
	font-size: 0.9em;
	font-weight: bold;
	white-space: nowrap;
	& > :global(:first-child) {
		margin-right: 0.5ch;
	}

	&:is(.disabled) {
		opacity: 0.5;
		cursor: not-allowed;
	}
}

.official-configs {
	display: flex;
	flex-flow: row wrap;
	gap: 1ch;
	margin-left: auto;
	justify-content: center;
	width: 100%;
	align-items: baseline;
	height: fit-content;
	& > :first-child {
		width: 100%;
		padding-bottom: 0.5ch;
		justify-content: center;
		/* filter: drop-shadow(2px 2px 2px rgba(0, 0, 0, 0.452)) drop-shadow(0px 0px 8px rgba(0, 0, 0, 0.63)); */
	}
	& > a {
		display: grid;
		place-items: center;
		font-weight: bold;
		display: grid;
		align-items: center;
		justify-content: center;
		height: fit-content;
		padding: 0.5em 1em;
		gap: 0.5ch;
		background: linear-gradient(
			215deg,
			color-mix(in srgb, var(--card-color), transparent 35%) 0%,
			color-mix(in srgb, var(--card-color), transparent 60%) 70%
		);
		& > :global(svg) {
			width: 2em;
			height: 2em;
		}
	}
}

label {
	display: flex;
	align-items: center;
	gap: 1ch;
}

fieldset {
	border-radius: 0.5em;
	padding: 1em;
	gap: 1em;
	display: flex;
	flex-flow: row wrap;
	justify-content: space-evenly;
	border: 1px solid color-mix(in srgb, var(--text-color), transparent 90%);
	transition: all var(--transition-duration);
}

#siapi-type,
#siapi-camera {
	flex-flow: column wrap;
}

textarea {
	width: 100%;
	min-height: 100%;
	resize: vertical;
	min-height: 192px;
}

button {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 0.5ch;
	font-weight: bold;
	padding: 0.5em 1em;
}

.form-buttons {
	flex: 1 0 auto;
	display: grid;
	grid-auto-flow: column;
	gap: 1em;
	width: 100%;
	justify-content: end;
}
</style>
