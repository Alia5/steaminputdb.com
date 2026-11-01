<script lang="ts">
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';

import type { ResponseData, ResponseVariantByKey } from '#lib/api/client';
import type { components } from '#lib/api/openapi.js';
import {
	AppGlyphTagType,
	SteamInputAPISupportType,
	SteamInputCameraSupport,
	SteamInputType
} from '#lib/api/steaminputdbEnums.js';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import Markdown from '#lib/components/markdown/markdown.svelte';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IconHelp from '~icons/material-symbols/help-outline';
import IconMdiGamepad from '~icons/mdi/controller';
import IcoEye from '~icons/mdi/eye';
import IcoPencil from '~icons/mdi/pencil';

let {
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	appInfo,
	userReportSIAPI = $bindable(),
	// eslint-disable-next-line no-useless-assignment
	canContinue = $bindable()
}: {
	appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
	userReportSIAPI: NonNullable<components['schemas']['UserReport']['steaminputapi_support']>;
	canContinue: boolean;
} = $props();

// eslint-disable-next-line no-useless-assignment
canContinue = true;

type SteamInputAPIData = {
	game_actions?: boolean | undefined;
	xinput_style_actions?: boolean | undefined;
	set_by_developer?: boolean | undefined;
	requires_steam_input?: boolean | undefined;
	action_sets?: boolean | undefined;
	glyphs: Partial<Record<keyof typeof AppGlyphTagType, boolean | undefined>>;
};

let steamInputAPIData = $state<SteamInputAPIData>({
	game_actions:
		userReportSIAPI.type === undefined
			? undefined
			: userReportSIAPI.type === SteamInputType.NativeAPI ||
				userReportSIAPI.type === SteamInputType.Required,
	requires_steam_input: userReportSIAPI.type === SteamInputType.Required ? true : undefined,
	set_by_developer:
		userReportSIAPI.type === SteamInputType.VirtualGamepad
			? true
			: userReportSIAPI.type === SteamInputType.None
				? false
				: undefined,
	xinput_style_actions: userReportSIAPI.tags?.find((t) => t.tag === SteamInputAPISupportType.XInputActions)
		?.selected,
	action_sets: userReportSIAPI.tags?.find((t) => t.tag === SteamInputAPISupportType.ActionSets)?.selected,
	glyphs: {
		SteamInputAPIButtons: userReportSIAPI.glyphs?.find(
			(g) => g.type === AppGlyphTagType.SteamInputAPIButtons
		)?.selected,
		InGameButtons: userReportSIAPI.glyphs?.find((g) => g.type === AppGlyphTagType.InGameButtons)
			?.selected,
		SteamInputAPITexts: userReportSIAPI.glyphs?.find((g) => g.type === AppGlyphTagType.SteamInputAPITexts)
			?.selected
	}
});

let notesPreview = $state(false);

let currentStep = $state('game-actions');

$effect(() => {
	userReportSIAPI.type = undefined;
	if (steamInputAPIData.game_actions) {
		userReportSIAPI.type = SteamInputType.NativeAPI;
	}
	if (steamInputAPIData.game_actions && steamInputAPIData.requires_steam_input) {
		userReportSIAPI.type = SteamInputType.Required;
	}
	if (steamInputAPIData.game_actions === false && steamInputAPIData.set_by_developer === true) {
		userReportSIAPI.type = SteamInputType.VirtualGamepad;
	}
	if (steamInputAPIData.game_actions === false && steamInputAPIData.set_by_developer === false) {
		userReportSIAPI.type = SteamInputType.None;
	}

	const tags: NonNullable<typeof userReportSIAPI.tags> = [];
	if (steamInputAPIData.game_actions && steamInputAPIData.xinput_style_actions === true) {
		tags.push({
			tag: SteamInputAPISupportType.XInputActions,
			selected: true
		});
		tags.push({
			tag: SteamInputAPISupportType.InGameActions,
			selected: false
		});
	}
	if (steamInputAPIData.game_actions && steamInputAPIData.xinput_style_actions === false) {
		tags.push({
			tag: SteamInputAPISupportType.XInputActions,
			selected: false
		});
		tags.push({
			tag: SteamInputAPISupportType.InGameActions,
			selected: true
		});
	}
	if (steamInputAPIData.game_actions && steamInputAPIData.action_sets === true) {
		tags.push({
			tag: SteamInputAPISupportType.ActionSets,
			selected: true
		});
	}
	if (steamInputAPIData.game_actions && steamInputAPIData.action_sets === false) {
		tags.push({
			tag: SteamInputAPISupportType.ActionSets,
			selected: false
		});
	}
	userReportSIAPI.tags = tags;

	const glyphs: NonNullable<typeof userReportSIAPI.glyphs> = [];
	if (steamInputAPIData.glyphs.SteamInputAPIButtons !== undefined) {
		glyphs.push({
			type: AppGlyphTagType.SteamInputAPIButtons,
			selected: steamInputAPIData.glyphs.SteamInputAPIButtons
		});
	}
	if (steamInputAPIData.glyphs.InGameButtons !== undefined) {
		glyphs.push({
			type: AppGlyphTagType.InGameButtons,
			selected: steamInputAPIData.glyphs.InGameButtons
		});
	}
	if (steamInputAPIData.glyphs.SteamInputAPITexts !== undefined) {
		glyphs.push({
			type: AppGlyphTagType.SteamInputAPITexts,
			selected: steamInputAPIData.glyphs.SteamInputAPITexts
		});
	}
	userReportSIAPI.glyphs = glyphs;
});
</script>

<section
	id="steaminputapi"
	class="card glass"
	transition:slide|global={{ duration: 196, easing: cubicInOut }}
>
	<h3>
		<IcoSIAPI style="width: 2em; height: 2em;" /> Steam Input API Support
	</h3>
	<div class="description">
		<h4 id="game-actions" class={currentStep === 'game-actions' ? 'active-header' : ''}>
			In the games controller layout in Steam, when binding buttons, is there a "Game Actions" Tab?
		</h4>
		<ul class="muted">
			<li>
				<div style="display: grid;">
					<span>
						Games that use the <em>Steam Input API</em> tell Steam their actions
					</span>
					<span style="display: inline-flex; align-items: center; gap: 0.5ch;">
						The layout then lists the games actions and you bind buttons to them
						<div
							{@attach tooltip({
								snippet: steamInputGameActionsTab,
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
			</li>
			<li>
				<span style="display: inline-flex; align-items: center; gap: 0.5ch;">
					Games without it only ever list gamepad / mouse / keyboard tabs
					<div
						{@attach tooltip({
							snippet: steamInputGameNoActionsTab,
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
			</li>
			<li>
				<p>
					<!-- eslint-disable -->
					<strong>Select none</strong> if you don't know or haven't tested
					You can deselect by clicking on the selected option again
					<!-- eslint-enable -->
				</p>
			</li>
		</ul>
	</div>
	<fieldset
		id="siapi-game-actions"
		onfocusin={() => (currentStep = 'game-actions')}
		onclickcapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio') {
				return;
			}
			if (`${steamInputAPIData.game_actions}` === target.value) {
				steamInputAPIData.game_actions = undefined;
			}
			currentStep = 'game-actions';
		}}
		onkeydowncapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio' || e.key !== ' ') {
				return;
			}
			if (`${steamInputAPIData.game_actions}` === target.value) {
				steamInputAPIData.game_actions = undefined;
				e.preventDefault();
			}
		}}
	>
		<label for="siapi-game-actions-yes">
			<input
				type="radio"
				id="siapi-game-actions-yes"
				name="siapi-game-actions-yes"
				value={true}
				bind:group={steamInputAPIData.game_actions}
			/>
			<IconMDIChecked
				style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>In game actions ("Jump", "Open Map")</span>
		</label>
		<label for="siapi-game-actions-no">
			<input
				type="radio"
				id="siapi-game-actions-no"
				name="siapi-game-actions-no"
				value={false}
				bind:group={steamInputAPIData.game_actions}
			/>
			<IcoMdiDash
				style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Only Gamepad / Mouse / Keyboard</span>
		</label>
	</fieldset>
	{#if steamInputAPIData.game_actions}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4
				id="xinput-style-actions"
				class={currentStep === 'xinput-style-actions' ? 'active-header' : ''}
			>
				Are the actions named after gamepad buttons instead of what they do in game?
			</h4>
			<ul class="muted">
				<li>
					<p>
						<!-- eslint-disable -->
						Some games use the <em>Steam Input API</em> but just copy the gamepad:
						actions are called "A Button", "Left Stick" and so on
						<!-- eslint-enable -->
					</p>
				</li>
			</ul>
			<fieldset
				id="siapi-xinput-style-actions"
				onfocusin={() => (currentStep = 'xinput-style-actions')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steamInputAPIData.xinput_style_actions}` === target.value) {
						steamInputAPIData.xinput_style_actions = undefined;
					}
					currentStep = 'xinput-style-actions';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${steamInputAPIData.xinput_style_actions}` === target.value) {
						steamInputAPIData.xinput_style_actions = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="siapi-xinput-style-actions-no">
					<input
						type="radio"
						id="siapi-xinput-style-actions-no"
						name="siapi-xinput-style-actions-no"
						value={false}
						bind:group={steamInputAPIData.xinput_style_actions}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No, they are named after what they do ("Jump", "Open Map")</span>
				</label>
				<label for="siapi-xinput-style-actions-yes">
					<input
						type="radio"
						id="siapi-xinput-style-actions-yes"
						name="siapi-xinput-style-actions-yes"
						value={true}
						bind:group={steamInputAPIData.xinput_style_actions}
					/>
					<IcoMdiDash
						style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes, they are named after gamepad buttons ("A Button", "Left Stick")</span>
				</label>
			</fieldset>
		</div>
	{/if}
	{#if steamInputAPIData.game_actions}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4
				id="requires-steam-input"
				class={currentStep === 'requires-steam-input' ? 'active-header' : ''}
			>
				If you know: does the game require Steam Input? (Steam version only)
			</h4>
			<ul class="muted">
				<li>
					Required means the Steam version has no controller support of its own. With Steam Input
					disabled the controller does nothing
				</li>
				<li>Steam does not show this anywhere. Select none if you don't know</li>
			</ul>
			<fieldset
				id="siapi-requires-steam-input"
				onfocusin={() => (currentStep = 'requires-steam-input')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steamInputAPIData.requires_steam_input}` === target.value) {
						steamInputAPIData.requires_steam_input = undefined;
					}
					currentStep = 'requires-steam-input';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${steamInputAPIData.requires_steam_input}` === target.value) {
						steamInputAPIData.requires_steam_input = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="siapi-requires-steam-input-no">
					<input
						type="radio"
						id="siapi-requires-steam-input-no"
						name="siapi-requires-steam-input-no"
						value={false}
						bind:group={steamInputAPIData.requires_steam_input}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No, controllers also work without Steam Input</span>
				</label>
				<label for="siapi-requires-steam-input-yes">
					<input
						type="radio"
						id="siapi-requires-steam-input-yes"
						name="siapi-requires-steam-input-yes"
						value={true}
						bind:group={steamInputAPIData.requires_steam_input}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes, it requires Steam Input</span>
				</label>
			</fieldset>
		</div>
	{/if}
	{#if steamInputAPIData.game_actions === false}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4 id="set-by-developer" class={currentStep === 'set-by-developer' ? 'active-header' : ''}>
				In the games properties in Steam, Controller tab: is "Set by developer" shown for <em>any</em>
				controller type?
			</h4>
			<ul class="muted">
				<li>
					<span style="display: inline-flex; align-items: center; gap: 0.5ch;">
						Developers can turn Steam Input on for a controller type. Steam then shows "Set by
						developer" for it
						<div
							{@attach tooltip({
								snippet: siSetByDev,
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
				</li>
				<li>Without the Steam Input API the game then sees a virtual Xbox controller</li>
				<li>Steam Controller(s) are always "required"</li>
			</ul>
			<fieldset
				id="siapi-set-by-developer"
				onfocusin={() => (currentStep = 'set-by-developer')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steamInputAPIData.set_by_developer}` === target.value) {
						steamInputAPIData.set_by_developer = undefined;
					}
					currentStep = 'set-by-developer';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${steamInputAPIData.set_by_developer}` === target.value) {
						steamInputAPIData.set_by_developer = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="siapi-set-by-developer-yes">
					<input
						type="radio"
						id="siapi-set-by-developer-yes"
						name="siapi-set-by-developer-yes"
						value={true}
						bind:group={steamInputAPIData.set_by_developer}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes</span>
				</label>
				<label for="siapi-set-by-developer-no">
					<input
						type="radio"
						id="siapi-set-by-developer-no"
						name="siapi-set-by-developer-no"
						value={false}
						bind:group={steamInputAPIData.set_by_developer}
					/>
					<IcoMdiCross
						style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No</span>
				</label>
			</fieldset>
		</div>
	{/if}
	{#if steamInputAPIData.game_actions}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4 id="action-sets" class={currentStep === 'action-sets' ? 'active-header' : ''}>
				Does the game come with more than one action set?
			</h4>
			<ul class="muted">
				<li>
					Steam Input API games can define their own action sets, for example "On Foot", "In Ship",
					"Menu", and switch between them on their own
				</li>
				<li>
					The "Action Sets" tab exists for every game. Only sets that are already there in the games
					default layout count, not ones you added yourself
				</li>
			</ul>
			<fieldset
				id="siapi-action-sets"
				onfocusin={() => (currentStep = 'action-sets')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${steamInputAPIData.action_sets}` === target.value) {
						steamInputAPIData.action_sets = undefined;
					}
					currentStep = 'action-sets';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${steamInputAPIData.action_sets}` === target.value) {
						steamInputAPIData.action_sets = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="siapi-action-sets-yes">
					<input
						type="radio"
						id="siapi-action-sets-yes"
						name="siapi-action-sets-yes"
						value={true}
						bind:group={steamInputAPIData.action_sets}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes</span>
				</label>
				<label for="siapi-action-sets-no">
					<input
						type="radio"
						id="siapi-action-sets-no"
						name="siapi-action-sets-no"
						value={false}
						bind:group={steamInputAPIData.action_sets}
					/>
					<IcoMdiDash
						style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No</span>
				</label>
			</fieldset>
		</div>
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4 id="camera-support" class={currentStep === 'camera-support' ? 'active-header' : ''}>
				Bind gyro or a trackpad to the games camera action. How does the camera move?
			</h4>
			<ul class="muted">
				<li>
					Steam Input API games have a camera action. Bind gyro or a trackpad to that action, not to
					"Mouse"
				</li>
				<li>The game decides whether the camera action takes mouse like input or stick like input</li>
			</ul>
			<fieldset
				id="siapi-camera-support"
				onfocusin={() => (currentStep = 'camera-support')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${userReportSIAPI.camera_support_type}` === target.value) {
						userReportSIAPI.camera_support_type = undefined;
					}
					currentStep = 'camera-support';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${userReportSIAPI.camera_support_type}` === target.value) {
						userReportSIAPI.camera_support_type = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="siapi-camera-support-full">
					<input
						type="radio"
						id="siapi-camera-support-full"
						name="siapi-camera-support-full"
						value={SteamInputCameraSupport.Full}
						bind:group={userReportSIAPI.camera_support_type}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Like a mouse, 1:1</span>
				</label>
				<label for="siapi-camera-support-partial">
					<input
						type="radio"
						id="siapi-camera-support-partial"
						name="siapi-camera-support-partial"
						value={SteamInputCameraSupport.Partial}
						bind:group={userReportSIAPI.camera_support_type}
					/>
					<IcoMdiDash
						style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Like a mouse, but with deadzone, acceleration, smoothing or a speed cap</span>
				</label>
				<label for="siapi-camera-support-none">
					<input
						type="radio"
						id="siapi-camera-support-none"
						name="siapi-camera-support-none"
						value={SteamInputCameraSupport.None}
						bind:group={userReportSIAPI.camera_support_type}
					/>
					<IcoMdiCross
						style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Like a stick, keeps turning while tilted or held</span>
				</label>
			</fieldset>
			{#if userReportSIAPI.camera_support_type === SteamInputCameraSupport.Full || userReportSIAPI.camera_support_type === SteamInputCameraSupport.Partial}
				<div transition:slide={{ duration: 196, easing: cubicInOut }}>
					<h4 id="pixels-per-360" class={currentStep === 'pixels-per-360' ? 'active-header' : ''}>
						Pixels per 360
					</h4>
					<ul class="muted">
						<li>
							How far the mouse has to move, in pixels, to turn the camera exactly once at the
							games default sensitivity.
						</li>
						<li>Used to calibrate gyro so a real world turn matches the turn in game.</li>
						<li>Leave empty if you did not measure it.</li>
					</ul>
					<fieldset id="siapi-pixels-per-360">
						<input
							type="text"
							placeholder="Enter &quot;Native&quot; or value..."
							onfocus={() => (currentStep = 'pixels-per-360')}
							bind:value={userReportSIAPI.pixels_per_360}
						/>
					</fieldset>
				</div>
			{/if}
		</div>
	{/if}
	{#if steamInputAPIData.game_actions || (steamInputAPIData.game_actions === false && steamInputAPIData.set_by_developer)}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4 id="glyphs" class={currentStep === 'glyphs' ? 'active-header' : ''}>
				Rebind an action in Steam, for example swap A and B. What do the button prompts in the game
				do?
			</h4>
			<ul class="muted">
				<li>
					<div>
						<strong>Steam Input API Glyphs:</strong>
						shows
						<span
							>The game asks Steam for the glyph image and uses Steams artwork, <em
								>the same button icons as in Big Picture Mode.</em
							>
						</span>
						<span style="display: inline-flex; align-items: center; gap: 0.5ch;"
							>Prompts match your controller and follow your Steam bindings.
							<div
								{@attach tooltip({
									snippet: siapiPrompts,
									snippetInDefaultBackground: true,
									outDelay: 200,
									arrow: true,
									placement: 'bottom',
									autoPlacement: false,

									arrowFollowCursor: false
								})}
							>
								<IconHelp style="width: 1.2em; height: 1.2em; transform: translateY(3px);" />
							</div></span
						>
					</div>
				</li>
				<li>
					<div>
						<strong>In-Game Glyphs:</strong>
						<span>The game asks Steam which button is bound but draws its own artwork. </span>
						<span style="display: inline-flex; align-items: center; gap: 0.5ch;"
							>Prompts match your controller and follow your Steam bindings, in the games art
							style
							<div
								{@attach tooltip({
									snippet: siapiIngamePrompts,
									snippetInDefaultBackground: true,
									outDelay: 200,
									arrow: true,
									placement: 'bottom',
									autoPlacement: false,

									arrowFollowCursor: false
								})}
							>
								<IconHelp style="width: 1.2em; height: 1.2em; transform: translateY(3px);" />
							</div></span
						>
					</div>
				</li>
				<li>
					<div>
						<strong>Steam Input API Button Text:</strong>
						<span
							>The game asks Steam for the button name and shows it as text ("A Button", "Right
							Trigger") instead of an image.</span
						>
					</div>
				</li>
				<li>
					If nothing changes the game does not use Steam for prompts. Leave everything unticked.
				</li>
			</ul>
			<fieldset
				id="siapi-glyphs"
				onfocusin={() => (currentStep = 'glyphs')}
				onclickcapture={() => {
					currentStep = 'glyphs';
				}}
			>
				<label for="siapi-glyphs-steaminputapibuttons">
					<input
						type="checkbox"
						id="siapi-glyphs-steaminputapibuttons"
						name="siapi-glyphs-steaminputapibuttons"
						bind:checked={steamInputAPIData.glyphs.SteamInputAPIButtons}
					/>
					<IcoSIAPI style="width: 1.4em; height: 1.4em;" />
					<span>They change and show Steams glyph artwork</span>
				</label>
				<label for="siapi-glyphs-ingamebuttons">
					<input
						type="checkbox"
						id="siapi-glyphs-ingamebuttons"
						name="siapi-glyphs-ingamebuttons"
						bind:checked={steamInputAPIData.glyphs.InGameButtons}
					/>
					<IconMdiGamepad style="width: 1.2em; height: 1.2em;" />
					<span>They change and show the games own button artwork</span>
				</label>
				<label for="siapi-glyphs-steaminputapitexts">
					<input
						type="checkbox"
						id="siapi-glyphs-steaminputapitexts"
						name="siapi-glyphs-steaminputapitexts"
						bind:checked={steamInputAPIData.glyphs.SteamInputAPITexts}
					/>
					<IcoMdiDash style="width: 1.2em; height: 1.2em;" />
					<span>They change and are shown as text</span>
				</label>
			</fieldset>
		</div>
	{/if}
	<div class="notes-container" onfocusin={() => (currentStep = 'notes')}>
		<h4 id="notes" class={currentStep === 'notes' ? 'active-header' : ''}>Additional Info</h4>
		<span class="muted"
			>(Optional) Any extra regarding Steam Input Support that cannot be expressed with the above</span
		>
		<div class="row muted">
			<span>Markdown is supported!</span>
			<a href="https://www.markdownguide.org/cheat-sheet/" target="_blank" rel="noopener noreferrer"
				>Markdown Cheat Sheet</a
			>
		</div>
		<div class="notes">
			{#if !notesPreview}
				<textarea
					placeholder="Extra information related to Steam Input Support..."
					style="width: 0; min-width: 100%; resize: vertical;"
					onfocus={() => (currentStep = 'notes')}
					bind:value={userReportSIAPI.notes}></textarea>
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
					{#if !userReportSIAPI.notes}
						<span class="muted"> Nothing entered...</span>
					{:else}
						<Markdown content={userReportSIAPI.notes ?? ''} />
					{/if}
				</div>
				<button class="edit-info-button" type="button" onclick={() => (notesPreview = false)}>
					<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit
				</button>
			{/if}
		</div>
	</div>
</section>

{#snippet steamInputGameActionsTab()}
	<div class="tooltip-screenshot">
		<enhanced:img src="./siapi-actions.png" />
	</div>
{/snippet}
{#snippet steamInputGameNoActionsTab()}
	<div class="tooltip-screenshot">
		<enhanced:img src="./no-siapi-actions.png" />
	</div>
{/snippet}
{#snippet siapiPrompts()}
	<div class="tooltip-screenshot">
		<enhanced:img src="./Prey2017-SIAPI-SteamInputPrompts.png" />
	</div>
{/snippet}
{#snippet siapiIngamePrompts()}
	<div class="tooltip-screenshot">
		<enhanced:img src="./Prey2017-SIAPI-InGameButtonPrompts.png" />
	</div>
{/snippet}
{#snippet siSetByDev()}
	<div class="tooltip-screenshot">
		<enhanced:img src="./si-set-by-dev.png" />
	</div>
{/snippet}

<style lang="postcss">
.row {
	display: inline-flex;
	align-items: center;
	width: 100%;
	flex-flow: row wrap;
	gap: 1ch;
}

fieldset {
	display: grid;
	align-items: center;
	gap: 1em;
	padding: 1em 2.5em;
	width: 100%;

	transition: all var(--transition-duration);
}

.notes {
	button {
		margin-top: 0.5em;
	}
}

li > div {
	display: grid;
	padding-bottom: 0.5em;
}
</style>
