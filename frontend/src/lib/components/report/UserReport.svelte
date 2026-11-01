<script lang="ts">
import type { components } from '#lib/api/openapi';
import {
	AppGlyphTagType,
	ControllerSupportRating,
	HWFeature,
	HWFeatureControllerType,
	isHWFeatureForFamily,
	MixedInputSupportType,
	SteamInputAPISupportType,
	SteamInputCameraSupport,
	SteamInputType,
	type ControllerSupportRatingValue
} from '#lib/api/steaminputdbEnums.js';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import { resolve } from '$app/paths';
import { getModHostNameNice, getModUrlName } from '../../../routes/app/[appid]/modsUrlNames';
import { CONTROLLER_LIST } from '../search/controllerlist.svelte';

import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import RatingUnknown from '#lib/assets/ratings/RatingUnknown.svg?component';

import IcoHaptics from '#lib/assets/icohaptics.svg?component';
import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import IcoCtrlGeneric from '#lib/assets/steam_controller_type_svgs/controller_generic.svg?component';
import IcoDs5 from '#lib/assets/steam_controller_type_svgs/ps5.svg?component';
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IcoSwitch from '#lib/assets/steam_controller_type_svgs/switchpro.svg?component';
import IcoXbox from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IcoDotsPer360 from '#lib/components/layout_preview/glyphs/cmnd_dots_per_360_calibration_spin.svg?component';
import IcoTrigger from '#lib/components/layout_preview/glyphs/shared_trigger.svg?component';
import MarkdownSSR from '#lib/components/markdown/markdownSSR.svelte';

import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IcoTouchpads from '~icons/fluent/cursor-hover-16-filled';
import IcoRumble from '~icons/fluent/haptic-strong-16-filled';
import IcoGyro from '~icons/game-icons/gyroscope';
import IconHelp from '~icons/material-symbols/help-outline';
import IcoActionSets from '~icons/material-symbols/layers-rounded';
import IcoAlert from '~icons/mdi/alert-circle-outline';
import IcoCancel from '~icons/mdi/cancel';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoChevronDown from '~icons/mdi/chevron-down';
import IcoChevronUp from '~icons/mdi/chevron-up';
import IcoCross from '~icons/mdi/close-circle-outline';
import IconMdiGamepad from '~icons/mdi/controller';
import IconMdiGamepadCircle from '~icons/mdi/gamepad-circle';
import IcoHelp from '~icons/mdi/help-circle-outline';
import IcoLightbar from '~icons/mdi/lightbulb-on';
import IcoLinux from '~icons/mdi/linux';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';
import IcoMdiSetRight from '~icons/mdi/set-right';
import IcoSteam from '~icons/mdi/steam';
import IcoSpeaker from '~icons/mdi/volume';
import IcoAudioHaptics from '~icons/mdi/volume-vibrate';
import IcoWindows from '~icons/mdi/windows';

let {
	userReport,
	showApprovedStatus = false
}: {
	userReport: components['schemas']['UserReport'];
	showApprovedStatus?: boolean;
} = $props();

let showDetails = $state(false);
</script>

{#snippet ratingIcon(rating: ControllerSupportRatingValue)}
	{#if rating === ControllerSupportRating.Platinum}
		<RatingPlatinum />
	{:else if rating === ControllerSupportRating.Gold}
		<RatingGold />
	{:else if rating === ControllerSupportRating.Silver}
		<RatingSilver />
	{:else if rating === ControllerSupportRating.Bronze}
		<RatingBronze />
	{:else if rating === ControllerSupportRating.Stone}
		<RatingCoal />
	{:else if rating === ControllerSupportRating.Wood}
		<RatingNoSupport style="color: firebrick;" />
	{:else}
		<RatingUnknown />
	{/if}
{/snippet}
{#snippet ratingText(rating: ControllerSupportRatingValue)}
	{#if rating === ControllerSupportRating.Platinum}
		<div>
			<span style="color: #afd5e0;">Platinum</span>
		</div>
	{:else if rating === ControllerSupportRating.Gold}
		<div>
			<span style="color: #d4a74f;">Gold</span>
		</div>
	{:else if rating === ControllerSupportRating.Silver}
		<div>
			<span style="color: silver;">Silver</span>
		</div>
	{:else if rating === ControllerSupportRating.Bronze}
		<div>
			<span style="color: #b1865b;">Bronze</span>
		</div>
	{:else if rating === ControllerSupportRating.Stone}
		<div>
			<span>Coal</span>
		</div>
	{:else if rating === ControllerSupportRating.Wood}
		<div>
			<span>No support</span>
		</div>
	{:else}
		<div>
			<span>Not yet rated</span>
		</div>
	{/if}
{/snippet}

{#snippet ratingHelp()}
	<div>
		<strong style="padding-bottom: 0.5em">Rating info</strong>
		<ul>
			<li>
				<span style="display: inline-flex; gap: 1ch">
					General controller support:
					<div style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;">
						{@render ratingText(userReport.rating.controller_support_rating || 0)}
					</div>
				</span>
			</li>
			{#if userReport.mixed_input && Object.values(userReport.mixed_input).filter((v) => v !== undefined).length}
				<li>
					<span style="display: inline-flex; gap: 1ch">
						Mixed Input:
						<div style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;">
							{@render ratingText(userReport.mixed_input?.rating || 0)}
						</div>
					</span>
				</li>
			{/if}
			{#if userReport.steaminputapi_support && Object.values(userReport.steaminputapi_support).filter((v) => v !== undefined).length}
				<li>
					<span style="display: inline-flex; gap: 1ch">
						Steam Input API:
						<div style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;">
							{@render ratingText(userReport.steaminputapi_support?.rating || 0)}
						</div>
					</span>
				</li>
			{/if}
			<li>Total Rating is a weighted average</li>
		</ul>
		<span style="margin-top: 0.5em;"
			>Learn more how <a href={resolve('/faq#ratings')} rel="noopener" target="_blank">rating tiers</a
			>work</span
		>
	</div>
{/snippet}

<div id="report">
	{#if showApprovedStatus}
		{#if !userReport.approved}
			<span
				><IcoCross
					style="width: 1.2em; height: 1.2em; color: red; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
				/>Not yet Approved</span
			>
		{/if}
	{/if}
	<section id="general">
		<div>
			<div
				id="ratings"
				{@attach tooltip({
					snippet: ratingHelp,
					snippetInDefaultBackground: true,
					autoPlacement: true,
					outDelay: 200,
					arrow: true,
					arrowFollowCursor: false
				})}
			>
				<div style="width: 6em; display: grid; place-items: center;">
					{@render ratingIcon(userReport.rating.steaminputdb_rating_total)}
					{#if userReport.rating.steaminputdb_rating_total > 0}
						<div>{@render ratingText(userReport.rating.steaminputdb_rating_total || 0)}</div>
					{/if}
				</div>
				<div class="rating-help">
					<IconHelp style="width: 1.6em; height: 1.6em; color: var(--text-muted);" />
				</div>
				<div class="sub-rating-container">
					<div>
						<span>General controller support:</span>
						{@render ratingIcon(userReport.rating.controller_support_rating || 0)}
					</div>
					{#if userReport.mixed_input && Object.values(userReport.mixed_input).filter((v) => v !== undefined).length}
						<div>
							<span>Mixed Input:</span>
							{@render ratingIcon(userReport.mixed_input?.rating || 0)}
						</div>
					{/if}
					{#if userReport.steaminputapi_support && (userReport.steaminputapi_support?.rating || 0) > 0}
						<div>
							<span>Steam Input API:</span>
							{@render ratingIcon(userReport.steaminputapi_support?.rating || 0)}
						</div>
					{/if}
				</div>
			</div>
			<div style="place-items: center;">
				<strong>Controllers used</strong>
				<div style="display: flex; align-items: baseline; gap: 0.5em;">
					{#each CONTROLLER_LIST.filter( (c) => userReport.general.used_controllers?.includes(c.type) ) as controller (controller)}
						<span class="grid" style="align-items: start; gap: 0;">
							<controller.icon style="width: 2.4em; height: 2.4em" />
							{#if controller.type == 'controller_generic' && !!userReport.general.unlisted_controller_name}
								{userReport.general.unlisted_controller_name}
							{/if}
						</span>
					{/each}
				</div>
			</div>
			<div>
				{#if userReport.general.operating_system}
					<span>
						{#if userReport.general.operating_system == 'linux'}
							<IcoLinux
								style="width: 1.2em; height: 1.2em; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
							/>
							Linux
						{:else}
							<IcoWindows
								style="width: 1.2em; height: 1.2em; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
							/>
							Windows
						{/if}
					</span>
				{/if}
				{#if userReport.general.remapper_used}
					<span
						><IcoAlert
							style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
						/>Remapper used {#if userReport.general.remapper_name}
							({userReport.general.remapper_name})
						{/if}</span
					>
				{/if}
				{#if userReport.general.custom_firmware_dongle_used}
					<span
						><IcoAlert
							style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
						/>Custom hardware used {#if userReport.general.custom_firmware_dongle_name}
							({userReport.general.custom_firmware_dongle_name})
						{/if}</span
					>
				{/if}
			</div>
		</div>
	</section>

	<button style="justify-self: center;" type="button" onclick={() => (showDetails = !showDetails)}
		>{!showDetails ? 'Show' : 'Hide'} Details {#if showDetails}
			<IcoChevronUp style="width: 1.6em; height: 1.6em;" />
		{:else}
			<IcoChevronDown style="width: 1.6em; height: 1.6em;" />
		{/if}</button
	>
	{#if showDetails}
		<div id="controller-support" transition:slide={{ duration: 196, easing: cubicInOut }}>
			<div>
				{#if userReport.glyphs}
					<section id="glyphs" class="info-group">
						<h3><IconMdiGamepadCircle style="width: 1.4em; height: 1.4em;" /> Glyphs</h3>
						{#if userReport.glyphs}
							{@const glyphsInfo = userReport.glyphs}
							<div>
								<div class="ctrl-glyphs">
									{#each CONTROLLER_LIST.filter( (c) => glyphsInfo.controllers?.find((gc) => gc.controller_type == c.type) ) as controller (controller)}
										{@const glyphNotes = glyphsInfo.controllers?.find(
											(gc) => gc.controller_type == controller.type
										)?.notes}
										{@const selected = glyphsInfo.controllers?.find(
											(gc) => gc.controller_type == controller.type
										)?.selected}
										{@const providesText = selected
											? 'Provides glyphs for '
											: 'Does not provide glyphs for '}
										<div
											style="display: grid; justify-items: center; align-items: end;"
											{@attach tooltip({
												content: glyphNotes
													? providesText + controller.niceName + '\n\n' + glyphNotes
													: providesText + controller.niceName,
												outDelay: 100,
												arrow: true,
												autoPlacement: false,
												placement: 'top',
												arrowFollowCursor: false
											})}
										>
											{#if glyphNotes}
												<IcoHelp style="width: 1.3em; height: 1.3em; opacity: 0.7;" />
											{/if}
											<div class="icon">
												{#if controller.type.includes('xbox')}
													<IcoXbox style="width: 2.4em; height: 2.4em;" />
												{:else}
													<controller.icon style="width: 2.4em; height: 2.4em;" />
												{/if}
												{#if !selected}
													<IcoCancel
														style="width: 2.6em; height: 2.6em; color: red; filter: drop-shadow(1px 1px 1px black); opacity: 0.8"
													/>
												{/if}
											</div>
										</div>
									{/each}
								</div>

								<div>
									{#if glyphsInfo.autodetect == true}
										<IconMDIChecked style="width: 1.6em; height: 1.6em; color: green" />
										<span>Autodetect</span>
									{/if}
									{#if glyphsInfo.autodetect == false}
										<IcoCross style="width: 1.6em; height: 1.6em; color: firebrick" />
										<span>No Autodetect</span>
									{/if}
									{#if glyphsInfo.manual_select == true}
										<IconMDIChecked style="width: 1.6em; height: 1.6em; color: green" />
										<span>Manual Override / Lock</span>
									{/if}
									{#if glyphsInfo.manual_select == false}
										<IcoCross style="width: 1.6em; height: 1.6em; color: firebrick" />
										<span>No Manual Override / Lock</span>
									{/if}
								</div>
								{#if userReport.steaminputapi_support?.glyphs && (userReport.steaminputapi_support?.type ?? 0) > 1}
									{@const siapiGlphTags = userReport.steaminputapi_support?.glyphs}
									<div>
										{#each siapiGlphTags.filter((gt) => gt.selected) as glyph (glyph.type)}
											{#if glyph.type === AppGlyphTagType.SteamInputAPIButtons}
												<span class="feature" style="background-color: #00dfff;">
													<IcoSIAPI style="width: 1.4em; height: 1.4em;" /> Steam Input
													API Glyphs
												</span>
											{:else if glyph.type === AppGlyphTagType.InGameButtons}
												<span class="feature" style="background-color: #12ff12;">
													<IconMdiGamepad style="width: 1.2em; height: 1.2em;" /> Steam
													Input API In-Game Glyphs
												</span>
											{:else if glyph.type === AppGlyphTagType.SteamInputAPITexts}
												<span class="feature" style="background-color: red;">
													<IcoMdiDash style="width: 1.2em; height: 1.2em;" /> Steam Input
													API Button Text
												</span>
											{/if}
										{/each}
									</div>
								{/if}
							</div>
						{:else}
							<div>
								<IcoMdiDash style="width: 1.6em; height: 1.6em; color: gray" />
								<span>Unknown</span>
							</div>
						{/if}
					</section>
				{/if}
				{#if userReport.mixed_input && Object.values(userReport.mixed_input).filter((v) => v !== undefined).length}
					{@const mixedinputInfo = userReport.mixed_input}
					{@const mixedInputType = mixedinputInfo?.type}
					<section id="mixed-input" class="info-group">
						<h3><IcoMixedInput style="width: 2em; height: 2em;" />Mixed Input</h3>
						<div>
							<div>
								{#if mixedInputType === MixedInputSupportType.Unsupported}
									<IcoCross style="width: 1.6em; height: 1.6em; color: firebrick" />
									<span>Unsupported</span>
								{/if}
								{#if mixedInputType === MixedInputSupportType.Supported}
									<IconMDIChecked style="width: 1.6em; height: 1.6em; color: green" />
									<span>Supported</span>
								{/if}
								{#if mixedInputType === MixedInputSupportType.WithMod}
									<IconMDIChecked style="width: 1.6em; height: 1.6em; color: yellowgreen" />
									<span>Requires Mod</span>
								{/if}
								{#if mixedInputType === MixedInputSupportType.Partial}
									<IcoMdiDash style="width: 1.6em; height: 1.6em; color: orange" />
									<span>Partial</span>
								{/if}
								{#if mixedInputType === MixedInputSupportType.Unknown}
									<IcoMdiDash style="width: 1.6em; height: 1.6em; color: gray" />
									<span>Unknown</span>
								{/if}
							</div>
							<div>
								<!-- eslint-disable-next-line prettier/prettier -->
                                    {#if mixedInputType !== MixedInputSupportType.Unsupported
                                        && mixedInputType !== MixedInputSupportType.Unknown
                                    }
									{#if mixedinputInfo?.glyph_flicker === false}
										<IconMDIChecked style="width: 1.6em; height: 1.6em; color: green" />
										<span>Without Glyph Flicker</span>
									{:else if mixedinputInfo?.glyph_flicker === true}
										<IcoCross style="width: 1.6em; height: 1.6em; color: firebrick" />
										<span>Glyph Flicker</span>
									{/if}
								{/if}
							</div>
						</div>
					</section>
				{/if}

				{#if (userReport.steaminputapi_support && Object.values(userReport.steaminputapi_support).filter((v) => v !== undefined).length) || (userReport.hw_features?.features || []).length}
					<!-- eslint-disable prettier-prettier -->
					{#if (userReport.steaminputapi_support?.tags || []).length || userReport.steaminputapi_support?.type || userReport.steaminputapi_support?.camera_support_type || userReport.steaminputapi_support?.notes}
						<!-- eslint-enable prettier-prettier -->
						{@const steaminputapi = userReport.steaminputapi_support}
						<section id="steaminputapi" class="info-group">
							<h3><IcoSIAPI style="width: 2em; height: 2em;" /> Steam Input Support</h3>
							{#if !!steaminputapi?.type}
								<div>
									<div>
										{#if steaminputapi?.type === SteamInputType.None}
											<IcoCross style="width: 1.6em; height: 1.6em;" />
											<span>Steam Input unaware</span>
										{:else if steaminputapi?.type === SteamInputType.VirtualGamepad}
											<IcoMdiDash style="width: 1.6em; height: 1.6em;" />
											<span>Steam Virtual Gamepad</span>
										{:else if steaminputapi?.type === SteamInputType.NativeAPI}
											<IconMDIChecked
												style="width: 1.6em; height: 1.6em; color: green"
											/>
											<span>Native Steam Input API</span>
										{:else if steaminputapi?.type === SteamInputType.Required}
											<IconMDIChecked
												style="width: 1.6em; height: 1.6em; color: orange"
											/>
											<span>Steam Input Required</span>
										{/if}
									</div>
								</div>
							{/if}
							{#if (steaminputapi?.tags?.filter((t) => t.selected) || []).length}
								{@const siapiSuppTags = steaminputapi?.tags}
								<div>
									<div>
										{#each siapiSuppTags!.filter((t) => t.selected) as tag (tag.tag)}
											{#if tag.tag === SteamInputAPISupportType.InGameActions}
												<span class="feature" style="background-color: turquoise;">
													<IcoMdiSetRight style="width: 1.2em; height: 1.2em;" /> In-Game
													Actions
												</span>
											{:else if tag.tag === SteamInputAPISupportType.ActionSets}
												<span class="feature" style="background-color: yellowgreen">
													<IcoActionSets style="width: 1.2em; height: 1.2em;" /> Action
													Sets
												</span>
											{:else if tag.tag === SteamInputAPISupportType.XInputActions}
												<span class="feature" style="background-color: lightgreen;">
													<IcoXbox style="width: 1.2em; height: 1.2em;" /> XInput Style
													Actions
												</span>
											{:else if tag.tag === SteamInputAPISupportType.Discontinued}
												<span class="feature" style="background-color: red;">
													<IcoCross style="width: 1.2em; height: 1.2em;" /> Discontinued
												</span>
											{/if}
										{/each}
									</div>
								</div>
							{/if}
							<div>
								{#if steaminputapi?.camera_support_type ?? 0 > 0}
									<div>
										{#if steaminputapi?.camera_support_type === SteamInputCameraSupport.None}
											<IcoCross style="width: 1.6em; height: 1.6em; color: red" />
											<strong>No</strong>
										{:else if steaminputapi?.camera_support_type === SteamInputCameraSupport.Partial}
											<IcoMdiDash style="width: 1.6em; height: 1.6em; color: orange" />
											<strong>Partial</strong>
										{:else if steaminputapi?.camera_support_type === SteamInputCameraSupport.Full}
											<IconMDIChecked
												style="width: 1.6em; height: 1.6em; color: green"
											/>
											<strong>Full</strong>
										{/if}
										<span>SIAPI Camera Support</span>
									</div>
									{#if (steaminputapi?.pixels_per_360 ?? '') !== '' && (steaminputapi?.camera_support_type ?? 0 > 0)}
										<div>
											<IcoDotsPer360 style="width: 1.6em; height: 1.6em;" />
											<span>Pixels Per 360°</span>
											<code>{steaminputapi?.pixels_per_360 ?? ''}</code>
										</div>
									{/if}
								{/if}
							</div>
						</section>
					{/if}
					{#if (userReport.hw_features?.features || []).length}
						{@const hwFeatures = (userReport.hw_features?.features || []).filter((f) =>
							isHWFeatureForFamily(f.controller_family, f.feature)
						)}
						{#if hwFeatures.length}
							<section id="hw-features" class="info-group">
								<h3>
									<IconMdiGamepad style="width: 1.6em; height: 1.6em;" /> Hardware Features
								</h3>
								<div>
									{#each [HWFeatureControllerType.Common, HWFeatureControllerType.Steam, HWFeatureControllerType.PlayStation, HWFeatureControllerType.Xbox, HWFeatureControllerType.Nintendo] as family (family)}
										{@const features = hwFeatures.filter(
											(f) => f.controller_family == family
										)}
										{#if features.length}
											<div>
												{#if family == HWFeatureControllerType.Common}
													<IcoCtrlGeneric style="width: 1.4em;" />
													<span>Common</span>
												{:else if family == HWFeatureControllerType.Steam}
													<IcoSteam style="width: 1.4em;" />
													<span>Steam</span>
												{:else if family == HWFeatureControllerType.PlayStation}
													<IcoDs5 style="width: 1.2em" />
													<span>PlayStation</span>
												{:else if family == HWFeatureControllerType.Xbox}
													<IcoXbox style="width: 1.2em;" />
													<span>Xbox</span>
												{:else if family == HWFeatureControllerType.Nintendo}
													<IcoSwitch style="width:1.2em;" />
													<span>Nintendo</span>
												{/if}
												{#each features as f (f.feature)}
													<span
														class={'feature' + (!f.selected ? ' unselected' : '')}
														{@attach tooltip({
															content: f.notes ?? '',
															outDelay: 100,
															arrow: true,
															autoPlacement: true,
															arrowFollowCursor: false
														})}
													>
														{#if f.feature === HWFeature.MotionInputs}
															<div class="icon">
																<IcoGyro
																	style="width: 1.4em; height: 1.4em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red; filter: drop-shadow(1px 1px 1px black); opacity: 0.8"
																	/>
																{/if}
															</div>
															Motion Inputs
														{:else if f.feature === HWFeature.NativeGyroCamera}
															<div class="icon">
																<IcoDotsPer360
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red; filter: drop-shadow(1px 1px 1px black); opacity: 0.8"
																	/>
																{/if}
															</div>
															Native gyro camera
														{:else if f.feature === HWFeature.Rumble}
															<div class="icon">
																<IcoRumble
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Rumble
														{:else if f.feature === HWFeature.HDHaptics}
															<div class="icon">
																<IcoHaptics
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															{#if family == HWFeatureControllerType.Steam}
																Steam Haptics
															{:else}
																HD Haptics
															{/if}
														{:else if f.feature === HWFeature.Lightbar}
															<div class="icon">
																<IcoLightbar
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Lightbar
														{:else if f.feature === HWFeature.AdaptiveTriggersWired}
															<div class="icon">
																<IcoTrigger
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Adaptive Triggers (Wired)
														{:else if f.feature === HWFeature.AdaptiveTriggersWireless}
															<div class="icon">
																<IcoTrigger
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Adaptive Triggers (Wireless)
														{:else if f.feature === HWFeature.ImpulseTriggers}
															<div class="icon">
																<IcoTrigger
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Impulse Triggers
														{:else if f.feature === HWFeature.Touchpads}
															<div class="icon">
																<IcoTouchpads
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Touchpads
														{:else if f.feature === HWFeature.AudioHaptics}
															<div class="icon">
																<IcoAudioHaptics
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Audio-based Haptics
														{:else if f.feature === HWFeature.Speaker}
															<div class="icon">
																<IcoSpeaker
																	style="width: 1.2em; height: 1.2em;"
																/>
																{#if !f.selected}
																	<IcoCancel
																		style="width: 1.4em; height: 1.4em; color: red;"
																	/>
																{/if}
															</div>
															Speaker / Audio Output
														{/if}
														{#if f.notes}
															<IcoHelp
																style="width: 1.2em; height: 1.2em; opacity: 0.7; margin-left: 0.5em;"
															/>
														{/if}
													</span>
												{/each}
											</div>
										{/if}
									{/each}
								</div>
							</section>
						{/if}
					{/if}
				{/if}
			</div>
			{#if userReport.general_notes || userReport.mixed_input?.notes || userReport.glyphs?.notes || userReport.hw_features?.notes || userReport.steaminputapi_support?.notes || (userReport.controller_support_mods || []).length}
				{@const generalNotes = userReport.general_notes}
				{@const mixedInputNotes = userReport.mixed_input?.notes}
				{@const glyphNotes = userReport.glyphs?.notes}
				{@const hwFeatureNotes = userReport.hw_features?.notes}
				{@const steamInputNotes = userReport.steaminputapi_support?.notes}
				{@const mixedInputMods = userReport.controller_support_mods ?? []}
				<aside id="controller-support-notes">
					<div class="notes-container scrollable">
						<div>
							{#if mixedInputNotes}
								<h3>
									<IcoMixedInput style="width: 1.4em; height: 1.4em;" /> Mixed Input
								</h3>
								<div class="notes mdcontainer">
									<MarkdownSSR content={mixedInputNotes} />
								</div>
							{/if}
							{#if glyphNotes}
								<h3>
									<IconMdiGamepadCircle style="width: 1.2em; height: 1.2em;" /> Glyphs
								</h3>
								<div class="notes mdcontainer">
									<MarkdownSSR content={glyphNotes} />
								</div>
							{/if}
							{#if steamInputNotes}
								<h3><IcoSIAPI style="width: 1.4em; height: 1.4em;" /> Steam Input</h3>
								<div class="notes mdcontainer">
									<MarkdownSSR content={steamInputNotes} />
								</div>
							{/if}
							{#if hwFeatureNotes}
								<h3>
									<IconMdiGamepad style="width: 1.2em; height: 1.2em;" /> Hardware Features
								</h3>
								<div class="notes mdcontainer">
									<MarkdownSSR content={hwFeatureNotes} />
								</div>
							{/if}
							{#if generalNotes}
								<h3>Additional Information</h3>
								<div class="notes mdcontainer">
									<MarkdownSSR content={generalNotes} />
								</div>
							{/if}
						</div>
					</div>

					{#if mixedInputMods.length}
						<div class="mod-link-list">
							<h3 style="font-weight: bold; opacity: 0.9;">
								Mixed Input / Controller support Mod{#if mixedInputMods.length > 1}s{/if}
							</h3>
							<div>
								{#each mixedInputMods as mod, idx (idx)}
									<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
									<a href={mod.url} target="_blank" rel="noopener noreferrer">
										{mod.name
											? `${mod.name} (${getModHostNameNice(mod.url)})`
											: getModUrlName(mod.url)}
									</a>
								{/each}
							</div>
						</div>
					{/if}
				</aside>
			{/if}
		</div>
	{/if}
</div>

<style lang="postcss">
#report {
	display: grid;
	gap: 0.5em;
	& section {
		display: grid;
		gap: 0.5em;
		justify-items: start;
	}

	.grid {
		display: grid;
		place-items: center;
	}

	#general {
		padding: 0 !important;
		& > :first-child {
			display: flex;
			flex-flow: row wrap;
			gap: 1em;
			width: 100%;
			align-items: center;
			justify-content: space-evenly;

			& > div {
				display: grid;
				gap: 0.5em;
				height: fit-content;
			}
			.row {
				display: flex;
				flex-flow: row wrap;
				gap: 1em;
				align-items: center;
			}
		}
	}
}

#ratings {
	display: flex !important;
	flex-flow: row nowrap;
	align-items: center;
	gap: 1.5em !important;
	position: relative;
	& > :first-child {
		width: 10em !important;
		display: grid;
		place-items: center;
		& span {
			font-size: 1.6em;
			font-weight: bold;
		}
	}
}

.sub-rating-container {
	display: grid;
	gap: 0.5em;
	width: 100%;
	overflow: hidden;
	align-items: center;
	& div {
		display: flex;
		align-items: center;
		gap: 0.5em;
		justify-content: space-between;
		font-weight: bold;
	}
	& :global(svg) {
		width: 1.6em;
	}
}

.rating-help {
	position: absolute;
	display: none;
	top: 0em;
	left: -1em;
}

span {
	display: inline-flex;
	align-items: center;
	gap: 0.5ch;
}

.icon {
	display: grid;
	grid-template-columns: auto;
	grid-template-rows: auto;
	place-items: center;
	& :global(> *) {
		grid-row: 1 / span 1;
		grid-column: 1 / span 1;
	}
}

#controller-support-notes {
	height: fit-content;
}

#controller-support {
	display: flex;
	flex-flow: row wrap;
	margin-top: 0.5em;

	--info-min-width: 42ch;
	width: 100%;
	align-items: stretch;
	height: 100%;

	& section {
		padding: 0;
		margin: 0;
		width: auto;
		& > div {
			width: auto;
		}
	}

	gap: 1em;
	& > :first-child {
		flex: 3 1 var(--info-min-width);
		min-width: 0;
		display: flex;
		flex-flow: row wrap;
		gap: 1em;
		justify-content: space-evenly;
		align-items: center;
		& > section {
			margin: 0 2.5em;
		}
	}
	& > aside {
		flex: 1 1 24ch;
		min-width: 0;
		display: flex;
		flex-flow: column nowrap;
		align-items: stretch;
		gap: 1em;
		& .mod-link-list {
			display: grid;
			gap: 0.5em;
			& > div {
				display: grid;
				gap: 0.5em;
				margin-left: 1.5em;
			}
			& a {
				width: fit-content;
				font-weight: bold;
			}
		}

		& .scrollable {
			flex: 1 1 auto;
			min-height: 0;
			overflow: auto;
			& > :first-child {
				max-height: 100%;
			}
		}
		max-height: 52em;
	}

	.notes-container {
		height: fit-content;
		overflow-x: hidden;
		word-wrap: anywhere;

		& > :first-child {
			height: fit-content;

			& > h3 {
				position: relative;
				font-weight: bold;
				opacity: 0.9;
				padding-top: 1em;
				filter: drop-shadow(2px 2px 2px rgba(0, 0, 0, 0.226))
					drop-shadow(0px 0px 0.5em rgba(0, 0, 0, 0.342));

				&::before {
					content: '';
					position: absolute;
					top: -0.42em;
					left: 0;
					width: 100%;
					height: 1px;
					background: var(--text-color);
					opacity: 0.2;
				}
			}
			& > h3:first-child {
				padding-top: 0;
				&::before {
					display: none;
				}
			}

			display: grid;
			gap: 1em;
		}
		& .mdcontainer {
			padding: 0 1em;
		}
	}

	section > :first-child:is(h3) {
		font-weight: bold;
		font-size: 1.3em;
		filter: drop-shadow(2px 2px 2px rgba(0, 0, 0, 0.329)) drop-shadow(0px 0px 0.5em rgba(0, 0, 0, 0.432));
	}

	h3 {
		align-items: center;
		display: flex;
		gap: 0.5ch;
		height: fit-content;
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
				gap: 0.5ch;
				align-items: center;
				justify-content: center;
			}
		}

		.ctrl-glyphs {
			display: flex;
			flex-flow: row wrap;
			gap: 1em;
			align-items: end;
		}
	}

	#hw-features {
		& > div {
			gap: 1em;
			& > div {
				position: relative;
				display: flex;
				flex-flow: row wrap;
				align-items: center;
				gap: 0.5em;
				width: 100%;
				justify-content: center;
			}
			& > div:not(:first-child)::after {
				content: '';
				position: absolute;
				height: 1px;
				top: -0.41em;
				left: 0;
				width: 100%;
				background: var(--text-color);
				opacity: 0.2;
			}
			& > div > :global(:first-child),
			& > div > :nth-child(2) {
				font-size: 1.2em;
				filter: drop-shadow(2px 2px 2px rgba(0, 0, 0, 0.329))
					drop-shadow(0px 0px 0.5em rgba(0, 0, 0, 0.322));
			}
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
				gap: 0.5ch;
				align-items: center;
			}
		}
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
		&.unselected {
			position: relative;
			isolation: isolate;
			overflow: hidden;
			&::after {
				content: '';
				position: absolute;
				inset: 0;
				background: firebrick;
				z-index: -1;
				opacity: 0.16;
			}
		}
		& > :global(:first-child) {
			margin-right: 0.5ch;
		}
	}
}
</style>
