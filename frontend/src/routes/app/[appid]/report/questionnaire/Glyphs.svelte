<script lang="ts">
import IcoXbone from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IcoButtonA from '#lib/components/layout_preview/glyphs/shared_button_a.svg?component';
import { CONTROLLER_LIST } from '#lib/components/search/controllerlist.svelte';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IcoMdiCross from '~icons/mdi/close-circle-outline';
import IconMdiGamepadCircle from '~icons/mdi/gamepad-circle';

import type { ResponseData, ResponseVariantByKey } from '#lib/api/client';
import type { components } from '#lib/api/openapi.js';
import Markdown from '#lib/components/markdown/markdown.svelte';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IcoEye from '~icons/mdi/eye';
import IcoGenericButtonPrompt from '~icons/mdi/gamepad-circle-down';
import IcoPencil from '~icons/mdi/pencil';
import IcoGenericGlpyh from '~icons/mynaui/one-circle';

let {
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	appInfo,
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	userReportGeneral,
	userReportGlyphs = $bindable(),
	// eslint-disable-next-line no-useless-assignment
	canContinue = $bindable()
}: {
	appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
	userReportGeneral: components['schemas']['UserReport']['general'];
	userReportGlyphs: NonNullable<components['schemas']['UserReport']['glyphs']>;
	canContinue: boolean;
} = $props();

type GlyphData = {
	controllers: GlyphSupportControllers & GlyphNotes;
};

type GlyphSupportControllers = {
	controller_xboxone?: boolean | undefined;
	controller_triton?: boolean | undefined;
	controller_steamcontroller_gordon?: boolean | undefined;
	controller_neptune?: boolean | undefined;
	controller_steamframe_pair?: boolean | undefined;
	controller_ps5?: boolean | undefined;
	controller_ps4?: boolean | undefined;
	controller_switch_pro?: boolean | undefined;
	controller_generic?: boolean | undefined;
};

type GlyphNotes = {
	controller_xboxone_notes?: string;
	controller_triton_notes?: string;
	controller_steamcontroller_gordon_notes?: string;
	controller_neptune_notes?: string;
	controller_steamframe_pair_notes?: string;
	controller_ps5_notes?: string;
	controller_ps4_notes?: string;
	controller_switch_pro_notes?: string;
	controller_generic_notes?: string;
};

let glyphData = $state<GlyphData>({
	controllers: Object.fromEntries(
		(userReportGlyphs.controllers ?? []).flatMap((c) => [
			[c.controller_type, c.selected],
			[`${c.controller_type}_notes`, c.notes]
		])
	)
});

let notesPreview = $state(false);
// let showOtherControllers = $state(false);

let anySpecificGlyphSelected = $derived(
	Object.entries(glyphData.controllers).filter(([k, v]) => {
		if (!v) {
			return false;
		}
		return !k.includes('_notes') && !k.includes('generic') && !k.includes('xbox');
	}).length > 0
);

let currentStep = $state('what-controllers');

$effect(() => {
	userReportGlyphs.controllers = Object.entries(glyphData.controllers)
		.filter(([k, v]) => !k.endsWith('_notes') && v !== undefined)
		.map(([k, v]) => ({
			controller_type: k as keyof GlyphSupportControllers,
			selected: v as boolean,
			notes: glyphData.controllers[`${k}_notes` as keyof GlyphNotes]
		}));
});
// eslint-disable-next-line no-useless-assignment
canContinue = true;
</script>

<section id="glyphs" class="card glass" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
	<h3>
		<IconMdiGamepadCircle style="width: 1.6em; height: 1.6em;" /> <span>Glyphs</span>
	</h3>
	<div class="row" style="justify-content: center;">
		<p><em>Glpyhs</em> are the button symbols the game shows, like</p>
		<pre><code>Press <IcoButtonA style="width: 1.2em; height: 1.2em;" /></code></pre>
	</div>
	<div class="description">
		<h4 id="what-controllers" class={currentStep === 'what-controllers' ? 'active-header' : ''}>
			For what controllers does the game have dedicated glyphs?
		</h4>
		<ul class="muted">
			<li>
				Select "Yes" if the game <strong>does</strong> provides dedicated glyphs for that controller
			</li>
			<li>
				Select "No" if the game <strong>does not</strong> provide dedicated glyphs for that controller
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
				<p>
					<!-- eslint-disable -->
                    Saw Xbox symbols on your PlayStation / Non-Xbox controller?
                    Mark Yes under Xbox, No under your pad
                    <!-- eslint-enable -->
				</p>
			</li>
		</ul>
	</div>
	<div id="glyph-controllers">
		<svelte:boundary>
			{@const glyphControllers = CONTROLLER_LIST.filter((c) =>
				[
					'controller_xboxone',
					'controller_triton',
					'controller_steamcontroller_gordon',
					'controller_neptune',
					'controller_steamframe_pair',
					'controller_ps5',
					'controller_ps4',
					'controller_switch_pro',
					'controller_generic'
				].includes(c.type)
			)}
			<!-- {@const filteredControllers = glyphControllers.filter((c) => {
				const used = userReportGeneral.used_controllers ?? [];
				switch (c.type) {
					case 'controller_generic':
						return true;
					case 'controller_xboxone':
						return used.some((u) =>
							['controller_xbox360', 'controller_xboxone', 'controller_xboxelite'].includes(u)
						);
					case 'controller_triton':
						return used.some((u) =>
							['controller_triton', 'controller_steamcontroller_headcrab'].includes(u)
						);
					case 'controller_ps5':
						return used.some((u) => ['controller_ps5', 'controller_ps5_edge'].includes(u));
					case 'controller_switch_pro':
						return used.some((u) =>
							[
								'controller_switch_pro',
								'controller_switch2_pro',
								'controller_switch_joycon_left',
								'controller_switch_joycon_right',
								'controller_switch_joycon_pair'
							].includes(u)
						);
				}
				return used.includes(c.type);
			})} -->

			{#each glyphControllers as controller (controller.type)}
				{@render controllerGlyphSelect(
					controller.type as keyof GlyphSupportControllers,
					controller.niceName
				)}
			{/each}
			<!-- {#each filteredControllers as controller (controller.type)}
				{@render controllerGlyphSelect(
					controller.type as keyof GlyphSupportControllers,
					controller.niceName
				)}
			{/each} -->
			<!-- <details bind:open={showOtherControllers}>
				<summary class="button">
					Show all
					{#if showOtherControllers}
						<IcoChevronUp style="width: 1.6em; height: 1.6em;" />
					{:else}
						<IcoChevronDown style="width: 1.6em; height: 1.6em;" />
					{/if}
				</summary>
				{#if showOtherControllers}
					<div transition:slide={{ duration: 196, easing: cubicInOut }}>
						{#each glyphControllers.filter((c) => !filteredControllers.includes(c)) as controller (controller.type)}
							{@render controllerGlyphSelect(
								controller.type as keyof GlyphSupportControllers,
								controller.niceName
							)}
						{/each}
					</div>
				{/if}
			</details> -->
		</svelte:boundary>
	</div>
	{#if anySpecificGlyphSelected}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4 id="autodetect" class={currentStep === 'autodetect' ? 'active-header' : ''}>
				Does the game switch to those glyphs by itself?
			</h4>
			<fieldset
				id="glyph-autodetect"
				onfocusin={() => (currentStep = 'autodetect')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${userReportGlyphs.autodetect}` === target.value) {
						userReportGlyphs.autodetect = undefined;
					}
					currentStep = 'autodetect';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${userReportGlyphs.autodetect}` === target.value) {
						userReportGlyphs.autodetect = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="glyph-autodetect-yes">
					<input
						type="radio"
						id="glyph-autodetect-yes"
						name="glyph-autodetect-yes"
						value={true}
						bind:group={userReportGlyphs.autodetect}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes</span>
				</label>
				<label for="glyph-autodetect-no">
					<input
						type="radio"
						id="glyph-autodetect-no"
						name="glyph-autodetect-no"
						value={false}
						bind:group={userReportGlyphs.autodetect}
					/>
					<IcoMdiCross
						style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No</span>
				</label>
			</fieldset>
		</div>
	{/if}
	{#if anySpecificGlyphSelected}
		<div transition:slide={{ duration: 196, easing: cubicInOut }}>
			<h4 id="manualselect" class={currentStep === 'manualselect' ? 'active-header' : ''}>
				Can you manually choose the glyphs in the game's settings, regardless of what controller is
				used?
			</h4>
			<fieldset
				id="glyph-manualselect"
				onfocusin={() => (currentStep = 'manualselect')}
				onclickcapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio') {
						return;
					}
					if (`${userReportGlyphs.manual_select}` === target.value) {
						userReportGlyphs.manual_select = undefined;
					}
					currentStep = 'manualselect';
				}}
				onkeydowncapture={(e) => {
					const target = e.target;
					if (!(target instanceof HTMLInputElement)) {
						return;
					}
					if (target.type !== 'radio' || e.key !== ' ') {
						return;
					}
					if (`${userReportGlyphs.manual_select}` === target.value) {
						userReportGlyphs.manual_select = undefined;
						e.preventDefault();
					}
				}}
			>
				<label for="glyph-manual-yes">
					<input
						type="radio"
						id="glyph-manual-yes"
						name="glyph-manual-yes"
						value={true}
						bind:group={userReportGlyphs.manual_select}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes</span>
				</label>
				<label for="glyph-manual-no">
					<input
						type="radio"
						id="glyph-manual-no"
						name="glyph-manual-no"
						value={false}
						bind:group={userReportGlyphs.manual_select}
					/>
					<IcoMdiCross
						style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No</span>
				</label>
			</fieldset>
		</div>
	{/if}
	<div class="notes-container" onfocusin={() => (currentStep = 'notes')}>
		<h4 id="notes" class={currentStep === 'notes' ? 'active-header' : ''}>Additional Info</h4>
		<span class="muted"
			>(Optional) Any extra regarding Glyphs that cannot be expressed with the above</span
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
					placeholder="Extra information related to Glyphs..."
					style="width: 0; min-width: 100%; resize: vertical;"
					onfocus={() => (currentStep = 'notes')}
					bind:value={userReportGlyphs.notes}></textarea>
				<button
					type="button"
					onclick={() => {
						notesPreview = true;
					}}
				>
					<IcoEye style="width: 1.2em; height: 1.2em; " />Preview
				</button>
			{:else}
				<div class="mdcontainer" style="padding: 0 1em;">
					{#if !userReportGlyphs.notes}
						<span class="muted"> Nothing entered...</span>
					{:else}
						<Markdown content={userReportGlyphs.notes ?? ''} />
					{/if}
				</div>
				<button type="button" onclick={() => (notesPreview = false)}>
					<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit
				</button>
			{/if}
		</div>
	</div>
</section>

{#snippet controllerGlyphSelect(type: keyof GlyphSupportControllers, niceName: string)}
	{#each CONTROLLER_LIST.filter((c) => {
		return c.type === type;
	}) as controller (controller.type)}
		<fieldset
			id={`glyph-controller-${type}`}
			onfocusin={() => (currentStep = 'what-controllers')}
			onclickcapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio') {
					return;
				}
				const deselect = `${glyphData.controllers[type]}` === target.value;
				if (deselect) {
					glyphData.controllers[type] = undefined;
				}
				if (deselect || target.value !== 'true') {
					glyphData.controllers[`${type}_notes`] = undefined;
				}
				currentStep = 'what-controllers';
			}}
			onkeydowncapture={(e) => {
				const target = e.target;
				if (!(target instanceof HTMLInputElement)) {
					return;
				}
				if (target.type !== 'radio' || e.key !== ' ') {
					return;
				}
				if (`${glyphData.controllers[type]}` === target.value) {
					glyphData.controllers[type] = undefined;
					glyphData.controllers[`${type}_notes`] = undefined;
					e.preventDefault();
				}
			}}
		>
			<div>
				{#if type?.includes('xbox')}
					<IcoXbone style="width: 2.4em; height: 2.4em;" />
				{:else}
					<controller.icon style="width: 2.4em; height: 2.4em;" />
				{/if}
				<strong>
					{#if type?.includes?.('xbox')}
						Xbox
					{:else if type?.includes?.('switch')}
						Switch
					{:else}
						{niceName}
					{/if}
				</strong>
			</div>
			{#if type.includes('generic')}
				<span class="muted" style="display: flex; align-items: center; gap: 0.5ch"
					>Non device specific or universal Glyphs like <IcoGenericGlpyh
						style="width: 1.4em; height: 1.4em"
					/> or <IcoGenericButtonPrompt style="width: 1.4em; height: 1.4em" /></span
				>
			{/if}

			<div>
				<label for={`glyph-controller-${type}-yes`}>
					<input
						type="radio"
						id={`glyph-controller-${type}-yes`}
						name={`glyph-controller-${type}-yes`}
						value={true}
						bind:group={glyphData.controllers[type]}
					/>
					<IconMDIChecked
						style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>Yes</span>
				</label>
				<label for={`glyph-controller-${type}-no`}>
					<input
						type="radio"
						id={`glyph-controller-${type}-no`}
						name={`glyph-controller-${type}-no`}
						value={false}
						bind:group={glyphData.controllers[type]}
					/>
					<IcoMdiCross
						style="width: 1.2em; height: 1.2em; color: firebrick; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
					/>
					<span>No</span>
				</label>
			</div>

			{#if glyphData.controllers[type]}
				<p class="muted" transition:slide={{ duration: 196, easing: cubicInOut }}>
					<!-- eslint-disable -->
                        <em>Optional</em> Any notes regarding those specific controllers Glyphs
                        They will be shown in a tooltip
                        <!-- eslint-enable -->
				</p>
				<input
					transition:slide={{ duration: 196, easing: cubicInOut }}
					type="text"
					placeholder="(Optional) Notes"
					maxlength="69"
					bind:value={glyphData.controllers[`${type}_notes`]}
				/>
			{/if}
		</fieldset>
	{/each}
{/snippet}

<style lang="postcss">
.row {
	display: inline-flex;
	align-items: center;
	width: 100%;
	flex-flow: row wrap;
	gap: 1ch;
	& pre {
		& code {
			font-size: 1rem;
			display: flex;
			align-items: center;
			padding: 0.5em;
		}
		width: auto;
	}
}

#glyph-controllers {
	display: grid;
	gap: 1em;
	width: 100%;
}

fieldset {
	display: grid;
	align-items: center;
	gap: 1em;
	padding: 1em 2.5em;
	/* justify-content: center; */

	transition: all var(--transition-duration);

	& > div {
		display: flex;
		gap: 1em;
		align-items: center;
		/* justify-content: center; */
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
