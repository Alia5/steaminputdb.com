<script lang="ts">
import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import IcoKeyboard from '#lib/components/layout_preview/glyphs/cmnd_keyboard.svg?component';
import IcoButtonA from '#lib/components/layout_preview/glyphs/shared_button_a.svg?component';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';
import IcoPlus from '~icons/mdi/plus';
import IcoTrash from '~icons/mdi/trash-can-outline';

import type { ResponseData, ResponseVariantByKey } from '#lib/api/client';
import type { components } from '#lib/api/openapi.js';
import { MixedInputSupportType } from '#lib/api/steaminputdbEnums.js';
import Markdown from '#lib/components/markdown/markdown.svelte';
import { toast } from '#lib/toaster/toaster.svelte';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IcoEye from '~icons/mdi/eye';
import IcoPencil from '~icons/mdi/pencil';
import { getModHostNameNice, getModUrlName } from '../../modsUrlNames';

let {
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	appInfo,
	userReportMixedInput = $bindable(),
	controllerSupportMods = $bindable(),
	// eslint-disable-next-line no-useless-assignment
	canContinue = $bindable()
}: {
	appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
	userReportMixedInput: NonNullable<components['schemas']['UserReport']['mixed_input']>;
	controllerSupportMods: NonNullable<components['schemas']['UserReport']['controller_support_mods']>;
	canContinue: boolean;
} = $props();

let notesPreview = $state(false);

let currentStep = $state('playable');

$effect(() => {
	if (userReportMixedInput.type === MixedInputSupportType.WithMod) {
		canContinue = controllerSupportMods.length > 0;
		return;
	}
	canContinue = true;
});
</script>

<section id="mixed-input" class="card glass" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
	<h3>
		<IcoMixedInput style="width: 2em; height: 2em;" /> Mixed Input
	</h3>
	<div class="description">
		<p style="justify-self: center">
			<!-- eslint-disable -->
			<strong>Skip this</strong> if Mixed-Input has no benefit for this game
            <!-- eslint-enable -->
		</p>
		<h4 id="playable" class={currentStep === 'playable' ? 'active-header' : ''}>
			Is the game playable using controller and mouse at the same time?
		</h4>
		<ul class="muted">
			<li>
				<p>
					<!-- eslint-disable -->
                            <em>Mixed Input</em> means controller and mouse at the same time.
                            Steam Input needs this for "Gyro to Mouse", "Trackpad as Mouse" or "Flickstick"
                            <!-- eslint-enable -->
				</p>
			</li>
			<li>
				<strong>Flickering glyphs</strong> <em>don't count here</em>, that is a follow up question.
			</li>
			<li>
				<p>
					<!-- eslint-disable -->
					<strong>Select none</strong> if you don't know or haven't tested
                    You can deselect by clicking on the selected option again
                    <!-- eslint-enable -->
				</p>
			</li>
			<li>
				<strong>How to test:</strong>
				<ul style="margin-top: 0.5em">
					<li>
						<p>
							<!-- eslint-disable -->
                            <strong>With Steam Input:</strong> set gyro or a trackpad to "Mouse" in Steam.
                            Walk with the stick, look around with gyro / trackpad.
                            <!-- eslint-enable -->
						</p>
					</li>
					<li>
						<p>
							<!-- eslint-disable -->
                    <strong>Without Steam Input:</strong> walk with the stick, look around with a real mouse.
                    <!-- eslint-enable -->
						</p>
					</li>
				</ul>
			</li>
			<li>
				<span style="margin-bottom: 0.5em"
					>Examples of what counts as <strong>not</strong> playable:</span
				>
				<ul>
					<li>Character movement stutters</li>
					<li>Input is laggy</li>
				</ul>
				<span>Examples of what still counts as playable:</span>
				<ul>
					<li>
						<p>
							<!-- eslint-disable -->
							In game Map / menus only accept Gamepad <strong>or</strong> Keyboard/Mouse inputs
                            <br />
							<strong>while</strong> Character movement, camera movement, and in-game actions continue to work fine
						    <!-- eslint-enable -->
						</p>
					</li>
				</ul>
			</li>
		</ul>
	</div>
	<fieldset
		id="mixed-input-type"
		onfocusin={() => (currentStep = 'playable')}
		onclickcapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio') {
				return;
			}
			if (`${userReportMixedInput.type}` === target.value) {
				userReportMixedInput.type = undefined;
			}
			currentStep = 'playable';
		}}
		onkeydowncapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio' || e.key !== ' ') {
				return;
			}
			if (`${userReportMixedInput.type}` === target.value) {
				userReportMixedInput.type = undefined;
				e.preventDefault();
			}
		}}
	>
		<label for="mixed-input-type-supported">
			<input
				type="radio"
				id="mixed-input-type-supported"
				name="mixed-input-type-supported"
				value={MixedInputSupportType.Supported}
				bind:group={userReportMixedInput.type}
			/>
			<IconMDIChecked
				style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Yes, no issues at all</span>
		</label>
		<label for="mixed-input-type-requires-mod">
			<input
				type="radio"
				id="mixed-input-type-requires-mod"
				name="mixed-input-type-requires-mod"
				value={MixedInputSupportType.WithMod}
				bind:group={userReportMixedInput.type}
			/>
			<IconMDIChecked
				style="width: 1.2em; height: 1.2em; color: yellowgreen; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Only with a mod</span>
		</label>
		{#if userReportMixedInput.type === MixedInputSupportType.WithMod}
			<div class="follow-up mod-link-list" transition:slide={{ duration: 196, easing: cubicInOut }}>
				<p class="muted">Which mod(s)?</p>
				<ul>
					{#each controllerSupportMods as mod, idx (idx)}
						<li class="row">
							<!-- eslint-disable-next-line -->
						<a href={mod.url} target="_blank" rel="noopener noreferrer">
								{mod.name
									? `${mod.name} (${getModHostNameNice(mod.url)})`
									: getModUrlName(mod.url)}
							</a>
							<button
								type="button"
								style="padding: 0.75em;"
								onclick={() => {
									controllerSupportMods.splice(idx, 1);
								}}
							>
								<IcoTrash style="width: 1.2em; height: 1.2em;" />
							</button>
						</li>
					{/each}
				</ul>
				<div class="row">
					<div>
						<input
							type="url"
							placeholder="https://..."
							onkeydown={(e) => {
								if (e.key !== 'Enter') {
									return;
								}
								e.preventDefault();
								(
									e.currentTarget.parentElement!.nextElementSibling as HTMLButtonElement
								).click();
							}}
						/>
						<input
							type="text"
							placeholder="Name (Optional)"
							onkeydown={(e) => {
								if (e.key !== 'Enter') {
									return;
								}
								e.preventDefault();
								(
									e.currentTarget.parentElement!.nextElementSibling as HTMLButtonElement
								).click();
							}}
						/>
					</div>
					<button
						type="button"
						style="padding: 0.75em;"
						onclick={(e) => {
							const urlInput = e.currentTarget.previousElementSibling
								?.firstChild as HTMLInputElement;
							const nameInput = e.currentTarget.previousElementSibling
								?.lastChild as HTMLInputElement;
							const url = urlInput.value.trim();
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
							controllerSupportMods.push({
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
		{/if}
		<label for="mixed-input-type-partial">
			<input
				type="radio"
				id="mixed-input-type-partial"
				name="mixed-input-type-partial"
				value={MixedInputSupportType.Partial}
				bind:group={userReportMixedInput.type}
			/>
			<IcoMdiDash
				style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Playable, but some things break or require workarounds</span>
		</label>
		<label for="mixed-input-type-unsupported">
			<input
				type="radio"
				id="mixed-input-type-unsupported"
				name="mixed-input-type-unsupported"
				value={MixedInputSupportType.Unsupported}
				bind:group={userReportMixedInput.type}
			/>
			<IcoMdiCross
				style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>No, not playable without major problems</span>
		</label>
	</fieldset>
	{#if userReportMixedInput.type !== undefined && userReportMixedInput.type !== MixedInputSupportType.Unsupported}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4 id="glyph-flicker" class={currentStep === 'glyph-flicker' ? 'active-header' : ''}>
				Do the glyphs flicker between controller and keyboard / mouse while doing that?
			</h4>
			<p class="row muted">
				<IcoButtonA style="width: 1.2em; height: 1.2em;" /> then
				<IcoKeyboard style="width: 1.2em; height: 1.2em;" /> then
				<IcoButtonA style="width: 1.2em; height: 1.2em;" /> again.
			</p>
			<fieldset
				id="mixed-input-glyph-flicker"
				onfocusin={() => (currentStep = 'glyph-flicker')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${userReportMixedInput.glyph_flicker}` === target.value) {
						userReportMixedInput.glyph_flicker = undefined;
					}
					currentStep = 'glyph-flicker';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${userReportMixedInput.glyph_flicker}` === target.value) {
						userReportMixedInput.glyph_flicker = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="mixed-input-glyph-flicker-no">
					<input
						type="radio"
						id="mixed-input-glyph-flicker-no"
						name="mixed-input-glyph-flicker-no"
						value={false}
						bind:group={userReportMixedInput.glyph_flicker}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No, they stay</span>
				</label>
				<label for="mixed-input-glyph-flicker-yes">
					<input
						type="radio"
						id="mixed-input-glyph-flicker-yes"
						name="mixed-input-glyph-flicker-yes"
						value={true}
						bind:group={userReportMixedInput.glyph_flicker}
					/>
					<IcoMdiCross
						style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes, they flicker</span>
				</label>
			</fieldset>
		</div>
	{/if}
	<div class="notes-container" onfocusin={() => (currentStep = 'notes')}>
		<h4 id="notes" class={currentStep === 'notes' ? 'active-header' : ''}>Additional Info</h4>
		<span class="muted"
			>(Optional) Any extra regarding Mixed Input that cannot be expressed with the above</span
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
					placeholder="Extra information related to Mixed Input..."
					style="width: 0; min-width: 100%; resize: vertical;"
					onfocus={() => (currentStep = 'notes')}
					bind:value={userReportMixedInput.notes}></textarea>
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
					{#if !userReportMixedInput.notes}
						<span class="muted"> Nothing entered...</span>
					{:else}
						<Markdown content={userReportMixedInput.notes ?? ''} />
					{/if}
				</div>
				<button class="edit-info-button" type="button" onclick={() => (notesPreview = false)}>
					<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit
				</button>
			{/if}
		</div>
	</div>
</section>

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

.follow-up {
	display: grid;
	gap: 0.5em;
	padding-left: calc(1.2em + 0.5ch);
}

.mod-link-list {
	& a {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	& li {
		justify-content: space-between;
	}

	& .row > div {
		display: grid;
		gap: 0.5em;
		flex: 1;
		min-width: 0;
	}
}

.notes {
	button {
		margin-top: 0.5em;
	}
}
</style>
