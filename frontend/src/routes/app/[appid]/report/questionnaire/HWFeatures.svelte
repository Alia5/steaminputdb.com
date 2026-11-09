<script lang="ts">
import IcoHaptics from '#lib/assets/icohaptics.svg?component';
import IcoCtrlGeneric from '#lib/assets/steam_controller_type_svgs/controller_generic.svg?component';
import IcoDs5 from '#lib/assets/steam_controller_type_svgs/ps5.svg?component';
import IcoSwitch from '#lib/assets/steam_controller_type_svgs/switchpro.svg?component';
import IcoXbone from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IcoDotsPer360 from '#lib/components/layout_preview/glyphs/cmnd_dots_per_360_calibration_spin.svg?component';
import IcoTrigger from '#lib/components/layout_preview/glyphs/shared_trigger.svg?component';
import IcoTouchpads from '~icons/fluent/cursor-hover-16-filled';
import IcoRumble from '~icons/fluent/haptic-strong-16-filled';
import IcoGyro from '~icons/game-icons/gyroscope';
import IconHelp from '~icons/material-symbols/help-outline';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IconMdiGamepad from '~icons/mdi/controller';
import IcoLightbar from '~icons/mdi/lightbulb-on';
import IcoSteam from '~icons/mdi/steam';
import IcoSpeaker from '~icons/mdi/volume';
import IcoAudioHaptics from '~icons/mdi/volume-vibrate';

import type { ResponseData, ResponseVariantByKey } from '#lib/api/client';
import type { components } from '#lib/api/openapi.js';
import { HWFeature, HWFeatureControllerType, HWFeaturesForFamily } from '#lib/api/steaminputdbEnums.js';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import Markdown from '#lib/components/markdown/markdown.svelte';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IcoChevronDown from '~icons/mdi/chevron-down';
import IcoChevronUp from '~icons/mdi/chevron-up';
import IcoEye from '~icons/mdi/eye';
import IcoPencil from '~icons/mdi/pencil';

let {
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	appInfo,
	userReportGeneral,
	userReportHWFeatures = $bindable(),
	// eslint-disable-next-line no-useless-assignment
	canContinue = $bindable()
}: {
	appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
	userReportGeneral: components['schemas']['UserReport']['general'];
	userReportHWFeatures: NonNullable<components['schemas']['UserReport']['hw_features']>;
	canContinue: boolean;
} = $props();

// eslint-disable-next-line no-useless-assignment
canContinue = true;

// TODO: once cross step data is available: show families of the controllers ticked in the General step first,
// pack all other families into a details/summary block ("show others") with slide transition

type HWFamily = keyof typeof HWFeatureControllerType;
type HWFeatureName = keyof typeof HWFeature;

type HWFeatureData = {
	features: Record<HWFamily, Partial<Record<HWFeatureName, boolean | undefined>>>;
	feature_notes: Record<HWFamily, Partial<Record<HWFeatureName, string | undefined>>>;
};

let hwFeatureData = $state<HWFeatureData>({
	features: { Common: {}, Steam: {}, PlayStation: {}, Xbox: {}, Nintendo: {} },
	feature_notes: { Common: {}, Steam: {}, PlayStation: {}, Xbox: {}, Nintendo: {} }
});
(userReportHWFeatures.features ?? []).forEach((f) => {
	const family = (Object.keys(HWFeatureControllerType) as HWFamily[]).find(
		(k) => HWFeatureControllerType[k] === f.controller_family
	);
	const feature = (Object.keys(HWFeature) as HWFeatureName[]).find((k) => HWFeature[k] === f.feature);
	if (!family || !feature) {
		return;
	}
	hwFeatureData.features[family][feature] = f.selected;
	hwFeatureData.feature_notes[family][feature] = f.notes;
});

let notesPreview = $state(false);
let showOtherFamilies = $state(false);

let currentStep = $state<HWFamily | 'notes'>('Common');

$effect(() => {
	userReportHWFeatures.features = (Object.keys(hwFeatureData.features) as HWFamily[]).flatMap((family) => {
		return (Object.keys(hwFeatureData.features[family]) as HWFeatureName[])
			.filter((feature) => hwFeatureData.features[family][feature] !== undefined)
			.map((feature) => ({
				feature: HWFeature[feature],
				controller_family: HWFeatureControllerType[family],
				selected: hwFeatureData.features[family][feature] as boolean,
				notes: hwFeatureData.feature_notes[family][feature]
			}));
	});
});
</script>

<section id="hw-features" class="card glass" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
	<h3>
		<IconMdiGamepad style="width: 1.6em; height: 1.6em;" /> Hardware Features
	</h3>
	<div class="description">
		<h4>Things the game does by itself, without Steam helping</h4>
		<ul class="muted">
			<li>Select "Yes" if the game <strong>does</strong> use that feature</li>
			<li>Select "No" if the game <strong>does not</strong> use that feature</li>
			<li>
				<p>
					<!-- eslint-disable -->
					<strong>Select none</strong> if you don't know or haven't tested
                    You can deselect by clicking on the selected option again
                    <!-- eslint-enable -->
				</p>
			</li>
			<li>
				<div style="display: flex; gap: 0.5ch;">
					<strong>PlayStation:</strong>
					<div style="display: grid;">
						<span> Some games require you to "Disable Steam Input" first</span>
						<span style="display: inline-flex; align-items: center; gap: 0.5ch;"
							>You can do this in Steams game properties
							<div
								{@attach tooltip({
									snippet: steamInputDisableImage,
									snippetInDefaultBackground: true,
									outDelay: 200,
									arrow: true,
									placement: 'bottom',
									autoPlacement: false,

									arrowFollowCursor: false
								})}
							>
								<IconHelp style="width: 1.2em; height: 1.2em; transform: translateY(3px);" />
							</div>
						</span>
					</div>
				</div>
			</li>
			<li>
				<strong
					>If something is already set in "Common", don't set it again for specific controller
					families</strong
				>
			</li>
		</ul>
	</div>
	{#snippet featureFamiliy(family: HWFamily)}
		<div class="feature-family">
			<h4 id={`hw-family-${family}`} class={currentStep === family ? 'active-header' : ''}>
				{#if HWFeatureControllerType[family] === HWFeatureControllerType.Common}
					<IcoCtrlGeneric style="width: 1.4em;" /> Common
				{:else if HWFeatureControllerType[family] === HWFeatureControllerType.Steam}
					<IcoSteam style="width: 1.4em;" /> Steam
				{:else if HWFeatureControllerType[family] === HWFeatureControllerType.PlayStation}
					<IcoDs5 style="width: 1.2em" /> PlayStation
				{:else if HWFeatureControllerType[family] === HWFeatureControllerType.Xbox}
					<IcoXbone style="width: 1.2em;" /> Xbox
				{:else if HWFeatureControllerType[family] === HWFeatureControllerType.Nintendo}
					<IcoSwitch style="width:1.2em;" /> Nintendo
				{/if}
			</h4>
			{#if HWFeatureControllerType[family] === HWFeatureControllerType.Common}
				<span class="muted">Works with every controller, no matter the brand</span>
			{/if}
			{#if HWFeatureControllerType[family] === HWFeatureControllerType.Steam}
				<span class="muted">Includes Steam Controller (2015 and 2) as well as Steam Deck</span>
			{/if}
			<div class="features">
				{#each (Object.keys(HWFeature) as HWFeatureName[]).filter((f) => {
					return HWFeaturesForFamily[HWFeatureControllerType[family]].includes(HWFeature[f]);
				}) as feature (feature)}
					{@render hwFeatureSelect(feature, family)}
				{/each}
			</div>
		</div>
	{/snippet}
	<svelte:boundary>
		{@const filteredFamilies = Object.keys(HWFeatureControllerType).filter((f) => {
			if (HWFeatureControllerType[f as HWFamily] === HWFeatureControllerType.Common) {
				return true;
			}
			const used = userReportGeneral.used_controllers ?? [];
			switch (HWFeatureControllerType[f as HWFamily]) {
				case HWFeatureControllerType.Steam:
					return used.some((c) =>
						[
							'controller_steamcontroller_gordon',
							'controller_steamcontroller_headcrab',
							'controller_neptune',
							'controller_triton',
							'controller_steamframe_pair'
						].includes(c)
					);
				case HWFeatureControllerType.PlayStation:
					return used.some((c) =>
						[
							'controller_ps3',
							'controller_ps4',
							'controller_ps5',
							'controller_ps5_edge'
						].includes(c)
					);
				case HWFeatureControllerType.Xbox:
					return used.some((c) =>
						['controller_xbox360', 'controller_xboxone', 'controller_xboxelite'].includes(c)
					);
				case HWFeatureControllerType.Nintendo:
					return used.some((c) =>
						[
							'controller_switch_pro',
							'controller_switch2_pro',
							'controller_switch_joycon_left',
							'controller_switch_joycon_right',
							'controller_switch_joycon_pair'
						].includes(c)
					);
			}
			return false;
		})}

		{#each filteredFamilies as HWFamily[] as family (family)}
			{@render featureFamiliy(family)}
		{/each}
		<details bind:open={showOtherFamilies}>
			<summary class="button">
				Show all
				{#if showOtherFamilies}
					<IcoChevronUp style="width: 1.6em; height: 1.6em;" />
				{:else}
					<IcoChevronDown style="width: 1.6em; height: 1.6em;" />
				{/if}
			</summary>
			{#if showOtherFamilies}
				<div transition:slide={{ duration: 196, easing: cubicInOut }}>
					{#each Object.keys(HWFeatureControllerType).filter((f) => {
						return !filteredFamilies.includes(f);
					}) as HWFamily[] as family (family)}
						{@render featureFamiliy(family)}
					{/each}
				</div>
			{/if}
		</details>
	</svelte:boundary>
	<div class="notes-container" onfocusin={() => (currentStep = 'notes')}>
		<h4 id="notes" class={currentStep === 'notes' ? 'active-header' : ''}>Additional Info</h4>
		<span class="muted"
			>(Optional) Any extra regarding Hardware Features that cannot be expressed with the above</span
		>
		<strong class="muted">Only fill in if needed</strong>

		<div class="row muted">
			<span>Markdown is supported!</span>
			<a href="https://www.markdownguide.org/basic-syntax/" target="_blank" rel="noopener noreferrer"
				>Markdown Cheat Sheet</a
			>
		</div>
		<div class="notes">
			{#if !notesPreview}
				<textarea
					placeholder="Extra information related to Hardware Features..."
					style="width: 0; min-width: 100%; resize: vertical;"
					onfocus={() => (currentStep = 'notes')}
					bind:value={userReportHWFeatures.notes}></textarea>
				<button
					class="edit-info-button"
					type="button"
					onclick={() => {
						notesPreview = true;
					}}
				>
					<IcoEye style="width: 1.2em; height: 1.2em; " />Preview
				</button>
			{:else}
				<div class="mdcontainer" style="padding: 0 1em;">
					{#if !userReportHWFeatures.notes}
						<span class="muted"> Nothing entered...</span>
					{:else}
						<Markdown content={userReportHWFeatures.notes ?? ''} />
					{/if}
				</div>
				<button class="edit-info-button" type="button" onclick={() => (notesPreview = false)}>
					<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit
				</button>
			{/if}
		</div>
	</div>
</section>

{#snippet steamInputDisableImage()}
	<div class="tooltip-screenshot">
		<enhanced:img src="./disable-steam-input.png" />
	</div>
{/snippet}

{#snippet hwFeatureSelect(feature: HWFeatureName, family: HWFamily)}
	<fieldset
		id={`hw-feature-${family}-${feature}`}
		onfocusin={() => (currentStep = family)}
		onclickcapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio') {
				return;
			}
			const deselect = `${hwFeatureData.features[family][feature]}` === target.value;
			if (deselect) {
				hwFeatureData.features[family][feature] = undefined;
			}
			if (deselect || target.value !== 'true') {
				hwFeatureData.feature_notes[family][feature] = undefined;
			}
			currentStep = family;
		}}
		onkeydowncapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio' || e.key !== ' ') {
				return;
			}
			if (`${hwFeatureData.features[family][feature]}` === target.value) {
				hwFeatureData.features[family][feature] = undefined;
				hwFeatureData.feature_notes[family][feature] = undefined;
				e.preventDefault();
			}
		}}
	>
		<div class="hw-feature-header">
			<div>
				{#if HWFeature[feature] === HWFeature.MotionInputs}
					<IcoGyro style="width: 1.4em; height: 1.4em;" />
					<strong>Motion Inputs</strong>
				{:else if HWFeature[feature] === HWFeature.NativeGyroCamera}
					<IcoDotsPer360 style="width: 1.2em; height: 1.2em;" />
					<strong>Native gyro camera</strong>
				{:else if HWFeature[feature] === HWFeature.Rumble}
					<IcoRumble style="width: 1.2em; height: 1.2em;" />
					<strong>Rumble</strong>
				{:else if HWFeature[feature] === HWFeature.HDHaptics}
					<IcoHaptics style="width: 1.2em; height: 1.2em;" />
					<strong>
						{#if HWFeatureControllerType[family] === HWFeatureControllerType.Steam}
							Steam Haptics
						{:else}
							HD Haptics
						{/if}
					</strong>
				{:else if HWFeature[feature] === HWFeature.Lightbar}
					<IcoLightbar style="width: 1.2em; height: 1.2em;" />
					<strong>Lightbar</strong>
				{:else if HWFeature[feature] === HWFeature.AdaptiveTriggersWired}
					<IcoTrigger style="width: 1.2em; height: 1.2em;" />
					<strong>Adaptive Triggers (Wired)</strong>
				{:else if HWFeature[feature] === HWFeature.AdaptiveTriggersWireless}
					<IcoTrigger style="width: 1.2em; height: 1.2em;" />
					<strong>Adaptive Triggers (Wireless)</strong>
				{:else if HWFeature[feature] === HWFeature.ImpulseTriggers}
					<IcoTrigger style="width: 1.2em; height: 1.2em;" />
					<strong>Impulse Triggers</strong>
				{:else if HWFeature[feature] === HWFeature.Touchpads}
					<IcoTouchpads style="width: 1.2em; height: 1.2em;" />
					<strong>Touchpads</strong>
				{:else if HWFeature[feature] === HWFeature.AudioHaptics}
					<IcoAudioHaptics style="width: 1.2em; height: 1.2em;" />
					<strong>Audio-based Haptics</strong>
				{:else if HWFeature[feature] === HWFeature.Speaker}
					<IcoSpeaker style="width: 1.2em; height: 1.2em;" />
					<strong>Speaker / Audio Output</strong>
				{/if}
			</div>
			{#if HWFeature[feature] === HWFeature.MotionInputs}
				<span class="muted"
					>The game itself uses motion inputs for things other than the camera, e.g. steering,
					throwing, puzzles</span
				>
			{:else if HWFeature[feature] === HWFeature.NativeGyroCamera}
				<span class="muted">Camera or aiming can be controlled via gyro</span>
			{:else if HWFeature[feature] === HWFeature.HDHaptics}
				<span class="muted">Taps and textures, not just buzzing</span>
			{:else if HWFeature[feature] === HWFeature.ImpulseTriggers}
				<span class="muted">The triggers vibrate</span>
			{:else if HWFeature[feature] === HWFeature.Touchpads}
				<span class="muted">The game itself uses the touchpads (without Steam Input)</span>
			{:else if HWFeature[feature] === HWFeature.Speaker}
				<span class="muted">Sound from the controllers speaker</span>
			{/if}
		</div>

		<div>
			<label for={`hw-feature-${family}-${feature}-yes`}>
				<input
					type="radio"
					id={`hw-feature-${family}-${feature}-yes`}
					name={`hw-feature-${family}-${feature}-yes`}
					value={true}
					bind:group={hwFeatureData.features[family][feature]}
				/>
				<IconMDIChecked
					style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
				/>
				<span>Yes</span>
			</label>
			<label for={`hw-feature-${family}-${feature}-no`}>
				<input
					type="radio"
					id={`hw-feature-${family}-${feature}-no`}
					name={`hw-feature-${family}-${feature}-no`}
					value={false}
					bind:group={hwFeatureData.features[family][feature]}
				/>
				<IcoMdiCross
					style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
				/>
				<span>No</span>
			</label>
		</div>

		{#if hwFeatureData.features[family][feature]}
			<p class="muted" transition:slide={{ duration: 196, easing: cubicInOut }}>
				<!-- eslint-disable -->
                <em>Optional</em> Any notes regarding this feature
                They will be shown in a tooltip
                <!-- eslint-enable -->
			</p>
			<input
				transition:slide={{ duration: 196, easing: cubicInOut }}
				type="text"
				placeholder="(Optional) Notes"
				maxlength="69"
				bind:value={hwFeatureData.feature_notes[family][feature]}
			/>
		{/if}
	</fieldset>
{/snippet}

<style lang="postcss">
.row {
	display: inline-flex;
	align-items: center;
	width: 100%;
	flex-flow: row wrap;
	gap: 1ch;
}

.feature-family {
	display: grid;
	gap: 0.5em;
	width: 100%;

	& h4 {
		display: flex;
		align-items: center;
		gap: 0.5ch;
	}
}

.features {
	display: grid;
	gap: 1em;
	width: 100%;
}

.hw-feature-header {
	display: grid;
	gap: 0.5em;
	& > :first-child {
		display: flex;
		gap: 0.5ch;
		align-items: center;
	}
	& > :last-child {
		padding-left: calc(1.2em + 0.5ch);
	}
}

fieldset {
	display: grid;
	align-items: center;
	gap: 1em;
	padding: 1em 2.5em;

	transition: all var(--transition-duration);

	& > div {
		display: flex;
		gap: 1em;
		align-items: center;
	}
}

details {
	width: 100%;
	display: grid;
	gap: 1em;
	justify-items: start;

	& > div {
		display: grid;
		gap: 1em;
		width: 100%;
	}
}

.notes {
	button {
		margin-top: 0.5em;
	}
}
</style>
