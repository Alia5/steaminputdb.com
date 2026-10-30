<script lang="ts">
import type { components } from '#lib/api/openapi';
import {
	AppGlyphTagType,
	HWFeature,
	HWFeatureControllerType,
	HWFeaturesForFamily,
	SteamInputAPISupportType
} from '#lib/api/steaminputdbEnums.js';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import { CONTROLLER_LIST } from '#lib/components/search/controllerlist.svelte.js';

import IcoHaptics from '#lib/assets/icohaptics.svg?component';
import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import IcoCtrlGeneric from '#lib/assets/steam_controller_type_svgs/controller_generic.svg?component';
import IcoDs5 from '#lib/assets/steam_controller_type_svgs/ps5.svg?component';
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IcoSwitch from '#lib/assets/steam_controller_type_svgs/switchpro.svg?component';
import IcoXbone from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IcoDotsPer360 from '#lib/components/layout_preview/glyphs/cmnd_dots_per_360_calibration_spin.svg?component';
import IcoKeyboard from '#lib/components/layout_preview/glyphs/cmnd_keyboard.svg?component';
import IcoButtonA from '#lib/components/layout_preview/glyphs/shared_button_a.svg?component';
import IcoTrigger from '#lib/components/layout_preview/glyphs/shared_trigger.svg?component';
import IcoTouchpads from '~icons/fluent/cursor-hover-16-filled';
import IcoRumble from '~icons/fluent/haptic-strong-16-filled';
import IcoGyro from '~icons/game-icons/gyroscope';
import IcoActionSets from '~icons/material-symbols/layers-rounded';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IconMdiGamepad from '~icons/mdi/controller';
import IconMdiGamepadCircle from '~icons/mdi/gamepad-circle';
import IcoHelp from '~icons/mdi/help-circle-outline';
import IcoLightbar from '~icons/mdi/lightbulb-on';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';
import IcoPlus from '~icons/mdi/plus';
import IcoMdiSetRight from '~icons/mdi/set-right';
import IcoSteam from '~icons/mdi/steam';
import IcoTrash from '~icons/mdi/trash-can-outline';
import IcoSpeaker from '~icons/mdi/volume';
import IcoAudioHaptics from '~icons/mdi/volume-vibrate';

import { toast } from '#lib/toaster/toaster.svelte';
import { getModHostNameNice, getModUrlName } from '../modsUrlNames';

let {
	appInfo = $bindable()
}: {
	appInfo?: components['schemas']['AppItem'];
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

const steps = ['glyphs', 'hw-features', 'mixed-input', 'steaminputapi', 'extra', 'preview'] as const;
let currentStep = $state<(typeof steps)[number]>('glyphs');

let noGlyphControllers = $state<string[]>([]);
let noHWFeatures = $state<string[]>([]);
let noSupportTags = $state<NonNullable<components['schemas']['SteamInputAPISupport']['support_tags']>>([]);
let noGlyphTags = $state<NonNullable<components['schemas']['SteamInputAPISupport']['glyphs']>>([]);

let siapiGameActions = $state<boolean | undefined>(undefined);
let siapiRequired = $state<boolean | undefined>(undefined);
let siapiSetByDeveloper = $state<boolean | undefined>(undefined);

let anySpecificGlyph = $derived(
	steaminputdbInfo.glyphs.controllers?.some(
		(c) => !c.controller_type?.includes('xbox') && c.controller_type !== 'controller_generic'
	) ?? false
);
</script>

<form id="user-report" onsubmit={(e) => e.preventDefault()}>
	{#if currentStep === 'glyphs'}
		<section id="glyphs">
			<h3><IconMdiGamepadCircle style="width: 1.6em; height: 1.6em;" /> Glyphs</h3>
			<div>
				<p>
					The button symbols the game shows, like "Press <IcoButtonA
						style="width: 1.2em; height: 1.2em;"
					/>".
				</p>
				<p>Xbox symbols on your PlayStation / Switch pad? Mark Yes under Xbox, No under your pad.</p>
			</div>
			<div>
				<span>What kind of button prompt icons did you see?</span>
				<div id="glyph-controllers">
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
			</div>
			{#if anySpecificGlyph}
				<div>
					<span>Does the game switch to those glyphs by itself?</span>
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
							<span>Yes</span>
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
							<span>No, you choose them in the game's settings</span>
						</label>
					</fieldset>
				</div>
			{/if}
			{#if anySpecificGlyph && steaminputdbInfo.glyphs.autodetect !== false}
				<div>
					<span>
						Can you manually choose the glyphs in the game's settings, regardless of what
						controller is used?
					</span>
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
							<span>Yes</span>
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
							<span>No</span>
						</label>
					</fieldset>
				</div>
			{/if}
			<div>
				<h4>Notes</h4>
				<textarea
					placeholder="Extra information related to Glyphs..."
					bind:value={steaminputdbInfo.glyphs.notes}></textarea>
			</div>
		</section>
	{/if}

	{#if currentStep === 'hw-features'}
		<section id="hw-features">
			<h3><IconMdiGamepad style="width: 1.6em; height: 1.6em;" /> Hardware Features</h3>
			<div>
				<p>Things the game does by itself, without Steam helping.</p>
				<p>Steam: Steam Controller Settings Gyro None first.</p>
				<p>
					Xbox / PlayStation: right click the game Properties Controller Disable Steam Input first.
				</p>
			</div>
			<div>
				{#each Object.values(HWFeatureControllerType) as family_tag (family_tag)}
					{#if family_tag == HWFeatureControllerType.Common}
						<div>
							<IcoCtrlGeneric style="width: 1.4em;" />
							<span>Common</span>
							<span
								{@attach tooltip({
									content: 'Works with every controller, no matter the brand',
									outDelay: 100,
									arrow: true,
									autoPlacement: true,
									arrowFollowCursor: false
								})}
							>
								<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
							</span>
						</div>
						<div>
							{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
								{@render hwFeature(feature, family_tag)}
							{/each}
						</div>
						<p>
							Below: per controller family. Answer for the family you tested; it may overlap
							with Common.
						</p>
					{:else if family_tag == HWFeatureControllerType.Steam}
						<div>
							<IcoSteam style="width: 1.4em;" />
							<span>Steam</span>
						</div>
						<div>
							{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
								{@render hwFeature(feature, family_tag)}
							{/each}
						</div>
					{:else if family_tag == HWFeatureControllerType.PlayStation}
						<div>
							<IcoDs5 style="width: 1.2em" />
							<span>PlayStation</span>
						</div>
						<div>
							{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
								{@render hwFeature(feature, family_tag)}
							{/each}
						</div>
					{:else if family_tag == HWFeatureControllerType.Xbox}
						<div>
							<IcoXbone style="width: 1.2em;" />
							<span>Xbox</span>
						</div>
						<div>
							{#each HWFeaturesForFamily[family_tag] ?? [] as feature (feature)}
								{@render hwFeature(feature, family_tag)}
							{/each}
						</div>
					{:else if family_tag == HWFeatureControllerType.Nintendo}
						<div>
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
			<div>
				<h4>Notes</h4>
				<textarea
					placeholder="Extra information related to Hardware Features..."
					bind:value={steaminputdbInfo.hw_feature_notes}></textarea>
			</div>
		</section>
	{/if}

	{#if currentStep === 'mixed-input'}
		<section id="mixed-input">
			<h3><IcoMixedInput style="width: 2em; height: 2em;" />Mixed Input</h3>
			<div>
				<p>
					Controller and mouse at the same time. Needed for Steam Input gyro-as-mouse or
					trackpad-as-mouse.
				</p>
				<p>
					Test with Steam Input: set gyro or trackpad to "Mouse" in Steam, walk with the stick, look
					around with gyro / trackpad.
				</p>
				<p>Test without: walk with the stick, look around with a real mouse.</p>
				<p>Flickering glyphs don't count, that's the next question.</p>
			</div>
			<div>
				<span>
					Using controller and mouse at the same time, is the game playable without any issues?
				</span>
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
						<span>No issues at all</span>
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
						<span>Some things break</span>
					</label>
					{#if steaminputdbInfo.mixed_input.type === 4}
						<textarea placeholder="What breaks?" bind:value={steaminputdbInfo.mixed_input.notes}
						></textarea>
					{/if}
					<label for="mixed-input-type-requires-mod">
						<input
							type="radio"
							id="mixed-input-type-requires-mod"
							name="mixed-input-type"
							value={3}
							bind:group={steaminputdbInfo.mixed_input.type}
						/>
						<IconMDIChecked style="width: 1.2em; height: 1.2em; color: yellowgreen" />
						<span>Only with a mod</span>
					</label>
					{#if steaminputdbInfo.mixed_input.type === 3}
						{@render modLinkList('Which mod?')}
						<textarea placeholder="Notes..." bind:value={steaminputdbInfo.mixed_input.notes}
						></textarea>
					{/if}
					<label for="mixed-input-type-unsupported">
						<input
							type="radio"
							id="mixed-input-type-unsupported"
							name="mixed-input-type"
							value={1}
							bind:group={steaminputdbInfo.mixed_input.type}
						/>
						<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
						<span>Not playable without major problems</span>
					</label>
				</fieldset>
			</div>
			{#if steaminputdbInfo.mixed_input.type !== undefined && steaminputdbInfo.mixed_input.type !== 1}
				<div>
					<span>Do the glyphs flicker between controller and keyboard/mouse while doing that?</span>
					<p>
						<IcoButtonA style="width: 1.2em; height: 1.2em;" />, then
						<IcoKeyboard style="width: 1.2em; height: 1.2em;" />, then
						<IcoButtonA style="width: 1.2em; height: 1.2em;" /> again.
					</p>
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
						<label for="mixed-input-glyph-flicker-true">
							<input
								type="radio"
								id="mixed-input-glyph-flicker-true"
								name="mixed-input-glyph-flicker"
								value={true}
								bind:group={steaminputdbInfo.mixed_input.glyph_flicker}
							/>
							<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
							<span>Yes, they flicker</span>
						</label>
						<label for="mixed-input-glyph-flicker-false">
							<input
								type="radio"
								id="mixed-input-glyph-flicker-false"
								name="mixed-input-glyph-flicker"
								value={false}
								bind:group={steaminputdbInfo.mixed_input.glyph_flicker}
							/>
							<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
							<span>No, they stay</span>
						</label>
					</fieldset>
				</div>
			{/if}
			{#if steaminputdbInfo.mixed_input.type !== 4 && steaminputdbInfo.mixed_input.type !== 3}
				<div>
					<h4>Notes</h4>
					<textarea
						placeholder="Extra information related to Mixed Input..."
						bind:value={steaminputdbInfo.mixed_input.notes}></textarea>
				</div>
			{/if}
		</section>
	{/if}

	{#if currentStep === 'steaminputapi'}
		<section id="steaminputapi">
			<h3><IcoSIAPI style="width: 2em; height: 2em;" /> Steam Input Support</h3>
			<div>
				<p>Open the Steam overlay in game, go to Controller Settings.</p>
			</div>
			<div>
				<span>In the list of buttons, can you pick game actions?</span>
				<fieldset
					id="siapi-game-actions"
					onclickcapture={(e) => {
						const target = e.target;
						if (!(target instanceof HTMLInputElement)) {
							return;
						}
						if (target.type !== 'radio' || target.name !== 'siapi-game-actions') {
							return;
						}
						if (`${siapiGameActions}` === target.value) {
							siapiGameActions = undefined;
						}
					}}
				>
					<label for="siapi-game-actions-true">
						<input
							type="radio"
							id="siapi-game-actions-true"
							name="siapi-game-actions"
							value={true}
							bind:group={siapiGameActions}
						/>
						<span>Yes, like "Jump", "Map"</span>
					</label>
					{#if siapiGameActions === true}
						<div>
							{#each Object.values(SteamInputAPISupportType) as tag (tag)}
								{@render steamInputAPISupportTags(tag)}
							{/each}
						</div>
						<div>
							<span>
								Right click the game Properties Controller Override "Disable Steam Input",
								restart the game. Does the controller still work?
							</span>
							<fieldset
								id="siapi-required"
								onclickcapture={(e) => {
									const target = e.target;
									if (!(target instanceof HTMLInputElement)) {
										return;
									}
									if (target.type !== 'radio') {
										return;
									}
									if (`${siapiRequired}` === target.value) {
										siapiRequired = undefined;
									}
								}}
							>
								<label for="siapi-required-false">
									<input
										type="radio"
										id="siapi-required-false"
										name="siapi-required"
										value={false}
										bind:group={siapiRequired}
									/>
									<span>Yes</span>
								</label>
								<label for="siapi-required-true">
									<input
										type="radio"
										id="siapi-required-true"
										name="siapi-required"
										value={true}
										bind:group={siapiRequired}
									/>
									<span>No, the game doesn't react to it anymore</span>
								</label>
							</fieldset>
						</div>
						<div>
							<span>
								In Steam, set tilt or a touchpad to the game's "camera" / "look" action. How
								does the camera follow?
							</span>
							<fieldset
								id="siapi-camera-support"
								onclickcapture={(e) => {
									const target = e.target;
									if (!(target instanceof HTMLInputElement)) {
										return;
									}
									if (target.type !== 'radio') {
										return;
									}
									if (
										`${steaminputdbInfo.steaminputapi_support.camera_support}` ===
										target.value
									) {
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
									<span>Like a mouse, everywhere</span>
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
									<span>Like a mouse in some places, not in others</span>
								</label>
								{#if steaminputdbInfo.steaminputapi_support.camera_support === 2}
									<textarea
										placeholder="Where not?"
										bind:value={steaminputdbInfo.steaminputapi_support.notes}></textarea>
								{/if}
								<label for="siapi-camera-support-none">
									<input
										type="radio"
										id="siapi-camera-support-none"
										name="siapi-camera-support"
										value={1}
										bind:group={steaminputdbInfo.steaminputapi_support.camera_support}
									/>
									<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
									<span>The camera doesn't follow</span>
								</label>
							</fieldset>
							{#if steaminputdbInfo.steaminputapi_support.camera_support === 3 || steaminputdbInfo.steaminputapi_support.camera_support === 2}
								<div>
									<span>
										<IcoDotsPer360 style="width: 1.6em; height: 1.6em;" />Pixels Per 360°
									</span>
									<input
										type="text"
										placeholder="Enter &quot;Native&quot; or value... (leave empty if unsure)"
										bind:value={steaminputdbInfo.steaminputapi_support.pixels_per_360}
									/>
								</div>
							{/if}
						</div>
					{/if}
					<label for="siapi-game-actions-false">
						<input
							type="radio"
							id="siapi-game-actions-false"
							name="siapi-game-actions"
							value={false}
							bind:group={siapiGameActions}
						/>
						<span>No, only "A Button", "Left Trigger"</span>
					</label>
					{#if siapiGameActions === false}
						<div>
							{@render steamInputAPISupportTags(SteamInputAPISupportType.Discontinued)}
						</div>
						<div>
							<span>
								Right click the game Properties Controller. Under "Steam Input status", does
								any line say "set by developer"?
							</span>
							<fieldset
								id="siapi-set-by-developer"
								onclickcapture={(e) => {
									const target = e.target;
									if (!(target instanceof HTMLInputElement)) {
										return;
									}
									if (target.type !== 'radio') {
										return;
									}
									if (`${siapiSetByDeveloper}` === target.value) {
										siapiSetByDeveloper = undefined;
									}
								}}
							>
								<label for="siapi-set-by-developer-true">
									<input
										type="radio"
										id="siapi-set-by-developer-true"
										name="siapi-set-by-developer"
										value={true}
										bind:group={siapiSetByDeveloper}
									/>
									<span>Yes</span>
								</label>
								<label for="siapi-set-by-developer-false">
									<input
										type="radio"
										id="siapi-set-by-developer-false"
										name="siapi-set-by-developer"
										value={false}
										bind:group={siapiSetByDeveloper}
									/>
									<span>No</span>
								</label>
							</fieldset>
						</div>
					{/if}
				</fieldset>
			</div>
			{#if !(siapiGameActions === false && siapiSetByDeveloper === false) && !(siapiGameActions === undefined && siapiSetByDeveloper === undefined)}
				<div id="siapi-glyphs">
					<span>Change a button in Steam. What happens to the glyph in the game?</span>
					<div>
						{#each Object.values(AppGlyphTagType).filter((t) => {
							return t !== AppGlyphTagType.Unknown;
						}) as tag (tag)}
							{@render steamInputAPIGlyphTag(tag)}
						{/each}
					</div>
				</div>
			{/if}
			{#if steaminputdbInfo.steaminputapi_support.camera_support !== 2}
				<div>
					<h4>Notes</h4>
					<textarea
						placeholder="Extra information related to Steam Input..."
						bind:value={steaminputdbInfo.steaminputapi_support.notes}></textarea>
				</div>
			{/if}
		</section>
	{/if}

	{#if currentStep === 'extra'}
		<section id="extra">
			<h3>Extra</h3>
			{@render modLinkList('Mixed Input / Controller support Mods')}
			<div>
				<h4>Additional Information</h4>
				<textarea
					placeholder="Any additional info here..."
					bind:value={steaminputdbInfo.controller_support_notes}></textarea>
			</div>
		</section>
	{/if}

	{#if currentStep === 'preview'}
		<section id="preview">
			<h3>Preview</h3>
			<div>
				<p>The report, as it will appear on the game page.</p>
			</div>
		</section>
	{/if}

	<div>
		{#if currentStep !== steps[0]}
			<button
				type="button"
				onclick={() => (currentStep = steps[steps.indexOf(currentStep) - 1] ?? currentStep)}
			>
				Back
			</button>
		{/if}
		{#if currentStep !== steps[steps.length - 1]}
			<button
				type="button"
				onclick={() => (currentStep = steps[steps.indexOf(currentStep) + 1] ?? currentStep)}
			>
				Next
			</button>
		{:else}
			<button type="submit">Send</button>
		{/if}
	</div>
</form>

{#snippet controllerGlyphSelect(type: string | undefined, niceName: string)}
	{#each CONTROLLER_LIST.filter((c) => {
		return c.type === type;
	}) as controller (controller.type)}
		{@const entry = steaminputdbInfo.glyphs.controllers?.find((t) => t.controller_type === type)}
		<div>
			<span>
				{#if type?.includes('xbox')}
					<IcoXbone style="width: 2.4em; height: 2.4em;" />
				{:else}
					<controller.icon style="width: 2.4em; height: 2.4em;" />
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
			</span>
			<fieldset
				id={`glyph-controller-${type}`}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (target.value === 'true' && entry) {
						steaminputdbInfo.glyphs.controllers?.splice(
							steaminputdbInfo.glyphs.controllers.indexOf(entry),
							1
						);
					}
					if (target.value === 'false' && noGlyphControllers.includes(type ?? '')) {
						noGlyphControllers.splice(noGlyphControllers.indexOf(type ?? ''), 1);
					}
				}}
			>
				<label for={`glyph-controller-${type}-true`}>
					<input
						type="radio"
						id={`glyph-controller-${type}-true`}
						name={`glyph-controller-${type}`}
						value={true}
						checked={!!entry}
						onchange={() => {
							steaminputdbInfo.glyphs.controllers = steaminputdbInfo.glyphs.controllers ?? [];
							steaminputdbInfo.glyphs.controllers.push({
								controller_type: type as 'controller_generic'
							});
							noGlyphControllers = noGlyphControllers.filter((t) => t !== type);
						}}
					/>
					<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
					<span>Yes</span>
				</label>
				<label for={`glyph-controller-${type}-false`}>
					<input
						type="radio"
						id={`glyph-controller-${type}-false`}
						name={`glyph-controller-${type}`}
						value={false}
						checked={noGlyphControllers.includes(type ?? '')}
						onchange={() => {
							if (entry) {
								steaminputdbInfo.glyphs.controllers?.splice(
									steaminputdbInfo.glyphs.controllers.indexOf(entry),
									1
								);
							}
							noGlyphControllers.push(type ?? '');
						}}
					/>
					<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
					<span>No</span>
				</label>
			</fieldset>
			{#if entry}
				<input
					type="text"
					placeholder="Tooltip notes..."
					value={entry.notes ?? ''}
					onchange={(e) => {
						entry.notes = e.currentTarget.value;
					}}
				/>
			{/if}
		</div>
	{/each}
{/snippet}

{#snippet hwFeature(
	feature: components['schemas']['HWFeature']['feature'],
	family: components['schemas']['HWFeature']['controller_family']
)}
	{@const entry = steaminputdbInfo.hw_features?.find(
		(f) => f.feature === feature && f.controller_family === family
	)}
	{@const key = `${family}-${feature}`}
	<div>
		<span>
			{#if feature === HWFeature.MotionInputs}
				<IcoGyro style="width: 1.4em; height: 1.4em;" /> Motion Inputs
				<span
					{@attach tooltip({
						content:
							'The game itself uses tilting for things other than the camera, e.g. steering, throwing, puzzles',
						outDelay: 100,
						arrow: true,
						autoPlacement: true,
						arrowFollowCursor: false
					})}
				>
					<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
				</span>
			{:else if feature === HWFeature.NativeGyroCamera}
				<IcoDotsPer360 style="width: 1.2em; height: 1.2em;" /> Native gyro camera
				<span
					{@attach tooltip({
						content: 'The game itself aims or looks around by tilting',
						outDelay: 100,
						arrow: true,
						autoPlacement: true,
						arrowFollowCursor: false
					})}
				>
					<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
				</span>
			{:else if feature === HWFeature.Rumble}
				<IcoRumble style="width: 1.2em; height: 1.2em;" /> Rumble
			{:else if feature === HWFeature.HDHaptics}
				<IcoHaptics style="width: 1.2em; height: 1.2em;" />
				{#if family == HWFeatureControllerType.Steam}
					Steam Haptics
				{:else}
					HD Haptics
				{/if}
				<span
					{@attach tooltip({
						content: 'Taps and textures, not just buzzing',
						outDelay: 100,
						arrow: true,
						autoPlacement: true,
						arrowFollowCursor: false
					})}
				>
					<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
				</span>
			{:else if feature === HWFeature.Lightbar}
				<IcoLightbar style="width: 1.2em; height: 1.2em;" /> Lightbar
			{:else if feature === HWFeature.AdaptiveTriggersWired}
				<IcoTrigger style="width: 1.2em; height: 1.2em;" /> Adaptive Triggers (Wired)
			{:else if feature === HWFeature.AdaptiveTriggersWireless}
				<IcoTrigger style="width: 1.2em; height: 1.2em;" /> Adaptive Triggers (Wireless)
			{:else if feature === HWFeature.ImpulseTriggers}
				<IcoTrigger style="width: 1.2em; height: 1.2em;" /> Impulse Triggers
				<span
					{@attach tooltip({
						content: 'The triggers vibrate',
						outDelay: 100,
						arrow: true,
						autoPlacement: true,
						arrowFollowCursor: false
					})}
				>
					<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
				</span>
			{:else if feature === HWFeature.Touchpads}
				<IcoTouchpads style="width: 1.2em; height: 1.2em;" /> Touchpads
				<span
					{@attach tooltip({
						content: 'The game itself uses the touchpads',
						outDelay: 100,
						arrow: true,
						autoPlacement: true,
						arrowFollowCursor: false
					})}
				>
					<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
				</span>
			{:else if feature === HWFeature.AudioHaptics}
				<IcoAudioHaptics style="width: 1.2em; height: 1.2em;" /> Audio-based Haptics
				<span
					{@attach tooltip({
						content: "Vibration follows the game's sound",
						outDelay: 100,
						arrow: true,
						autoPlacement: true,
						arrowFollowCursor: false
					})}
				>
					<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
				</span>
			{:else if feature === HWFeature.Speaker}
				<IcoSpeaker style="width: 1.2em; height: 1.2em;" /> Speaker / Audio Output
				<span
					{@attach tooltip({
						content: 'Sound from the controller',
						outDelay: 100,
						arrow: true,
						autoPlacement: true,
						arrowFollowCursor: false
					})}
				>
					<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
				</span>
			{/if}
		</span>
		<fieldset
			id={`hw-feature-${family}-${feature}`}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				if (target.value === 'true' && entry) {
					steaminputdbInfo.hw_features?.splice(steaminputdbInfo.hw_features.indexOf(entry), 1);
				}
				if (target.value === 'false' && noHWFeatures.includes(key)) {
					noHWFeatures.splice(noHWFeatures.indexOf(key), 1);
				}
			}}
		>
			<label for={`hw-feature-${family}-${feature}-true`}>
				<input
					type="radio"
					id={`hw-feature-${family}-${feature}-true`}
					name={`hw-feature-${family}-${feature}`}
					value={true}
					checked={!!entry}
					onchange={() => {
						steaminputdbInfo.hw_features = steaminputdbInfo.hw_features ?? [];
						steaminputdbInfo.hw_features.push({ feature, controller_family: family });
						noHWFeatures = noHWFeatures.filter((k) => k !== key);
					}}
				/>
				<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
				<span>Yes</span>
			</label>
			<label for={`hw-feature-${family}-${feature}-false`}>
				<input
					type="radio"
					id={`hw-feature-${family}-${feature}-false`}
					name={`hw-feature-${family}-${feature}`}
					value={false}
					checked={noHWFeatures.includes(key)}
					onchange={() => {
						if (entry) {
							steaminputdbInfo.hw_features?.splice(
								steaminputdbInfo.hw_features.indexOf(entry),
								1
							);
						}
						noHWFeatures.push(key);
					}}
				/>
				<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
				<span>No</span>
			</label>
		</fieldset>
		{#if entry}
			<input
				type="text"
				placeholder="Tooltip Notes..."
				value={entry.notes ?? ''}
				onchange={(e) => {
					entry.notes = e.currentTarget.value;
				}}
			/>
		{/if}
	</div>
{/snippet}

{#snippet steamInputAPISupportTags(
	tag: NonNullable<components['schemas']['SteamInputAPISupport']['support_tags']>[number]
)}
	{@const checked = steaminputdbInfo.steaminputapi_support?.support_tags?.includes(tag) ?? false}
	{#if tag !== SteamInputAPISupportType.Unknown && tag !== SteamInputAPISupportType.None}
		<div>
			<span
				{@attach tooltip({
					content:
						tag === SteamInputAPISupportType.InGameActions
							? "The actions have game names: 'Jump', 'Attack'"
							: tag === SteamInputAPISupportType.ActionSets
								? "Steam shows several Action Sets, e.g. 'On Foot', 'In Ship', 'Menu', and the game switches between them"
								: tag === SteamInputAPISupportType.XInputActions
									? 'The actions are just gamepad buttons with other names'
									: 'Steam Input support was removed in an update',
					outDelay: 100,
					arrow: true,
					autoPlacement: true,
					arrowFollowCursor: false
				})}
			>
				{#if tag === SteamInputAPISupportType.InGameActions}
					<IcoMdiSetRight style="width: 1.2em; height: 1.2em;" /> In-Game Actions
				{:else if tag === SteamInputAPISupportType.ActionSets}
					<IcoActionSets style="width: 1.2em; height: 1.2em;" /> Action Sets
				{:else if tag === SteamInputAPISupportType.XInputActions}
					<IcoXbone style="width: 1.2em; height: 1.2em;" /> XInput Style Actions
				{:else if tag === SteamInputAPISupportType.Discontinued}
					<IcoMdiCross style="width: 1.2em; height: 1.2em;" /> Discontinued
				{/if}
				<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
			</span>
			<fieldset
				id={`siapi-support-${tag}`}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (target.value === 'true' && checked) {
						steaminputdbInfo.steaminputapi_support.support_tags?.splice(
							steaminputdbInfo.steaminputapi_support.support_tags.indexOf(tag),
							1
						);
					}
					if (target.value === 'false' && noSupportTags.includes(tag)) {
						noSupportTags.splice(noSupportTags.indexOf(tag), 1);
					}
				}}
			>
				<label for={`siapi-support-${tag}-true`}>
					<input
						type="radio"
						id={`siapi-support-${tag}-true`}
						name={`siapi-support-${tag}`}
						value={true}
						checked={checked}
						onchange={() => {
							steaminputdbInfo.steaminputapi_support =
								steaminputdbInfo.steaminputapi_support ?? {};
							steaminputdbInfo.steaminputapi_support.support_tags =
								steaminputdbInfo.steaminputapi_support.support_tags ?? [];
							steaminputdbInfo.steaminputapi_support.support_tags.push(tag);
							noSupportTags = noSupportTags.filter((t) => t !== tag);
						}}
					/>
					<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
					<span>Yes</span>
				</label>
				<label for={`siapi-support-${tag}-false`}>
					<input
						type="radio"
						id={`siapi-support-${tag}-false`}
						name={`siapi-support-${tag}`}
						value={false}
						checked={noSupportTags.includes(tag)}
						onchange={() => {
							if (checked) {
								steaminputdbInfo.steaminputapi_support.support_tags?.splice(
									steaminputdbInfo.steaminputapi_support.support_tags.indexOf(tag),
									1
								);
							}
							noSupportTags.push(tag);
						}}
					/>
					<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
					<span>No</span>
				</label>
			</fieldset>
		</div>
	{/if}
{/snippet}

{#snippet steamInputAPIGlyphTag(
	tag: NonNullable<components['schemas']['SteamInputAPISupport']['glyphs']>[number]
)}
	{@const checked = steaminputdbInfo.steaminputapi_support?.glyphs?.includes(tag) ?? false}
	<div>
		<span
			{@attach tooltip({
				content:
					tag === AppGlyphTagType.SteamInputAPIButtons
						? 'It changes'
						: tag === AppGlyphTagType.InGameButtons
							? 'Nothing changes'
							: "The game shows Steam's button name as text, and it changes",
				outDelay: 100,
				arrow: true,
				autoPlacement: true,
				arrowFollowCursor: false
			})}
		>
			{#if tag === AppGlyphTagType.SteamInputAPIButtons}
				<IcoSIAPI style="width: 1.4em; height: 1.4em;" /> Steam Input API Glyphs
			{:else if tag === AppGlyphTagType.InGameButtons}
				<IconMdiGamepad style="width: 1.2em; height: 1.2em;" /> In-Game Glyphs
			{:else if tag === AppGlyphTagType.SteamInputAPITexts}
				<IcoMdiDash style="width: 1.2em; height: 1.2em;" /> Steam Input API Button Text
			{/if}
			<IcoHelp style="width: 1em; height: 1em; opacity: 0.7;" />
		</span>
		<fieldset
			id={`siapi-glyph-${tag}`}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				if (target.value === 'true' && checked) {
					steaminputdbInfo.steaminputapi_support.glyphs?.splice(
						steaminputdbInfo.steaminputapi_support.glyphs.indexOf(tag),
						1
					);
				}
				if (target.value === 'false' && noGlyphTags.includes(tag)) {
					noGlyphTags.splice(noGlyphTags.indexOf(tag), 1);
				}
			}}
		>
			<label for={`siapi-glyph-${tag}-true`}>
				<input
					type="radio"
					id={`siapi-glyph-${tag}-true`}
					name={`siapi-glyph-${tag}`}
					value={true}
					checked={checked}
					onchange={() => {
						steaminputdbInfo.steaminputapi_support = steaminputdbInfo.steaminputapi_support ?? {};
						steaminputdbInfo.steaminputapi_support.glyphs =
							steaminputdbInfo.steaminputapi_support.glyphs ?? [];
						steaminputdbInfo.steaminputapi_support.glyphs.push(tag);
						noGlyphTags = noGlyphTags.filter((t) => t !== tag);
					}}
				/>
				<IconMDIChecked style="width: 1.2em; height: 1.2em; color: green" />
				<span>Yes</span>
			</label>
			<label for={`siapi-glyph-${tag}-false`}>
				<input
					type="radio"
					id={`siapi-glyph-${tag}-false`}
					name={`siapi-glyph-${tag}`}
					value={false}
					checked={noGlyphTags.includes(tag)}
					onchange={() => {
						if (checked) {
							steaminputdbInfo.steaminputapi_support.glyphs?.splice(
								steaminputdbInfo.steaminputapi_support.glyphs.indexOf(tag),
								1
							);
						}
						noGlyphTags.push(tag);
					}}
				/>
				<IcoMdiCross style="width: 1.2em; height: 1.2em; color: firebrick" />
				<span>No</span>
			</label>
		</fieldset>
	</div>
{/snippet}

{#snippet modLinkList(title: string)}
	<div>
		<strong>{title}</strong>
		{#each steaminputdbInfo.mixed_input.mixed_input_mods ?? [] as mod, idx (idx)}
			<div>
				<!-- eslint-disable-next-line -->
				<a href={mod.url} target="_blank" rel="noopener noreferrer">
					{mod.name ? `${mod.name} (${getModHostNameNice(mod.url)})` : getModUrlName(mod.url)}
				</a>
				<button
					type="button"
					onclick={() => {
						steaminputdbInfo.mixed_input.mixed_input_mods?.splice(idx, 1);
					}}
				>
					<IcoTrash style="width: 1.2em; height: 1.2em;" />
				</button>
			</div>
		{/each}
		<div>
			<div>
				<input type="url" placeholder="https://..." />
				<input type="text" placeholder="Name (Optional)" />
			</div>
			<button
				type="button"
				onclick={(e) => {
					const urlInput = e.currentTarget.previousElementSibling?.firstChild as HTMLInputElement;
					const nameInput = e.currentTarget.previousElementSibling?.lastChild as HTMLInputElement;
					let url = urlInput.value.trim();
					try {
						const parsed = new URL(url);
						const hasHost = !!parsed.host;
						const hasTLD = !!parsed.hostname.split('.').pop();
						if (!hasHost || !hasTLD) {
							throw new Error('Invalid URL');
						}
					} catch (_) {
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
{/snippet}
