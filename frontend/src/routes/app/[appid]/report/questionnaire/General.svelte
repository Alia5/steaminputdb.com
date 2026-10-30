<script lang="ts">
import type { components } from '#lib/api/openapi.js';
import { CONTROLLER_LIST } from '#lib/components/search/controllerlist.svelte';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IconMDIChecked from '~icons/mdi/check-circle-outline';
import IconMdiClipboard from '~icons/mdi/clipboard-list-outline';
import IcoLinux from '~icons/mdi/linux';
import IcoWindows from '~icons/mdi/microsoft-windows';
import IcoMdiDash from '~icons/mdi/minus-circle-outline';

let {
	questionnaireData = $bindable()
}: {
	questionnaireData: Exclude<Required<components['schemas']['AppItem']['steaminputdb_info']>, undefined>; // TODO: type
} = $props();

// TODO: types, but whatever

type ReportControllers = {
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

type GeneralData = {
	controllers: ReportControllers;
	generic_controller_name?: string;
	os?: 'linux' | 'windows' | undefined;
	remapper?: boolean | undefined;
	remapper_name?: string;
	custom_firmware_dongle?: boolean | undefined;
	custom_firmware_dongle_name?: string;
};

let generalData = $state<GeneralData>({
	controllers: {}
});

let currentState = $state('controllers');
</script>

<section id="general" class="card glass" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
	<h3>
		<IconMdiClipboard style="width: 1.6em; height: 1.6em;" /> <span>General</span>
	</h3>
	<div class="description">
		<h4 id="controllers" class={currentState === 'controllers' ? 'active-header' : ''}>
			Which controller(s) did you play this game with, or try to?
		</h4>
		<ul class="muted">
			<li>Tick every controller you used for this report, even if it did not work</li>
			<li>Not listed: tick Generic / Unlisted and name it in the text box</li>
		</ul>
	</div>
	<fieldset
		id="general-controllers"
		onfocusin={() => (currentState = 'controllers')}
		onclickcapture={() => {
			currentState = 'controllers';
		}}
	>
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
			{@render controllerSelect(controller.type, controller.niceName)}
		{/each}
		<!-- eslint-enable prettier/prettier -->
		{#if generalData.controllers.controller_generic}
			<input
				transition:slide={{ duration: 196, easing: cubicInOut }}
				type="text"
				placeholder="Which controller(s)?"
				bind:value={generalData.generic_controller_name}
			/>
		{/if}
	</fieldset>
	<div class="description">
		<h4 id="os" class={currentState === 'os' ? 'active-header' : ''}>
			Which operating system did you play on?
		</h4>
		<ul class="muted">
			<li>(Optional) Select none if you don't want to tell</li>
			<li>You can deselect by clicking on the selected option again</li>
		</ul>
	</div>
	<fieldset
		id="general-os"
		onfocusin={() => (currentState = 'os')}
		onclickcapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio') {
				return;
			}
			if (generalData.os === target.value) {
				generalData.os = undefined;
			}
			currentState = 'os';
		}}
		onkeydowncapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio' || e.key !== ' ') {
				return;
			}
			if (generalData.os === target.value) {
				generalData.os = undefined;
				e.preventDefault();
			}
		}}
	>
		<label for="general-os-windows">
			<input
				type="radio"
				id="general-os-windows"
				name="general-os-windows"
				value="windows"
				bind:group={generalData.os}
			/>
			<IcoWindows
				style="width: 1.2em; height: 1.2em; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Windows</span>
		</label>
		<label for="general-os-linux">
			<input
				type="radio"
				id="general-os-linux"
				name="general-os-linux"
				value="linux"
				bind:group={generalData.os}
			/>
			<IcoLinux
				style="width: 1.2em; height: 1.2em; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Linux (incl. SteamOS)</span>
		</label>
	</fieldset>
	<div class="description">
		<h4 id="remapper" class={currentState === 'remapper' ? 'active-header' : ''}>
			Did you use a remapper besides Steam Input?
		</h4>
		<ul class="muted">
			<li>DS4Windows, reWASD, JoyShockMapper, Xpadder, driver side remapping and the like</li>
			<li>Steam Input itself does not count</li>
		</ul>
	</div>
	<fieldset
		id="general-remapper"
		onfocusin={() => (currentState = 'remapper')}
		onclickcapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio') {
				return;
			}
			const deselect = `${generalData.remapper}` === target.value;
			if (deselect) {
				generalData.remapper = undefined;
			}
			if (deselect || target.value !== 'true') {
				generalData.remapper_name = undefined;
			}
			currentState = 'remapper';
		}}
		onkeydowncapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio' || e.key !== ' ') {
				return;
			}
			if (`${generalData.remapper}` === target.value) {
				generalData.remapper = undefined;
				generalData.remapper_name = undefined;
				e.preventDefault();
			}
		}}
	>
		<label for="general-remapper-no">
			<input
				type="radio"
				id="general-remapper-no"
				name="general-remapper-no"
				value={false}
				bind:group={generalData.remapper}
			/>
			<IconMDIChecked
				style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>No, only Steam Input or nothing</span>
		</label>
		<label for="general-remapper-yes">
			<input
				type="radio"
				id="general-remapper-yes"
				name="general-remapper-yes"
				value={true}
				bind:group={generalData.remapper}
			/>
			<IcoMdiDash
				style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Yes</span>
		</label>
		{#if generalData.remapper}
			<input
				transition:slide={{ duration: 196, easing: cubicInOut }}
				type="text"
				placeholder="Which remapper(s)?"
				bind:value={generalData.remapper_name}
			/>
		{/if}
	</fieldset>
	<div class="description">
		<h4
			id="custom-firmware-dongle"
			class={currentState === 'custom-firmware-dongle' ? 'active-header' : ''}
		>
			Do you use custom firmware or an alternative dongle for your controller?
		</h4>
		<ul class="muted">
			<li>
				Custom firmware on the controller, or a third party adapter / dongle instead of the stock
				connection. Examples: openpuck, DS5Dongle, 8BitDo adapter, Mayflash adapter
			</li>
		</ul>
	</div>
	<fieldset
		id="general-custom-firmware-dongle"
		onfocusin={() => (currentState = 'custom-firmware-dongle')}
		onclickcapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio') {
				return;
			}
			const deselect = `${generalData.custom_firmware_dongle}` === target.value;
			if (deselect) {
				generalData.custom_firmware_dongle = undefined;
			}
			if (deselect || target.value !== 'true') {
				generalData.custom_firmware_dongle_name = undefined;
			}
			currentState = 'custom-firmware-dongle';
		}}
		onkeydowncapture={(e) => {
			const target = e.target;
			if (!(target instanceof HTMLInputElement)) {
				return;
			}
			if (target.type !== 'radio' || e.key !== ' ') {
				return;
			}
			if (`${generalData.custom_firmware_dongle}` === target.value) {
				generalData.custom_firmware_dongle = undefined;
				generalData.custom_firmware_dongle_name = undefined;
				e.preventDefault();
			}
		}}
	>
		<label for="general-custom-firmware-dongle-no">
			<input
				type="radio"
				id="general-custom-firmware-dongle-no"
				name="general-custom-firmware-dongle-no"
				value={false}
				bind:group={generalData.custom_firmware_dongle}
			/>
			<IconMDIChecked
				style="width: 1.2em; height: 1.2em; color: green; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>No, stock firmware and stock connection</span>
		</label>
		<label for="general-custom-firmware-dongle-yes">
			<input
				type="radio"
				id="general-custom-firmware-dongle-yes"
				name="general-custom-firmware-dongle-yes"
				value={true}
				bind:group={generalData.custom_firmware_dongle}
			/>
			<IcoMdiDash
				style="width: 1.2em; height: 1.2em; color: orange; filter: drop-shadow(1px 1px 1px rgb(0 0 0 / 0.67))"
			/>
			<span>Yes</span>
		</label>
		{#if generalData.custom_firmware_dongle}
			<input
				transition:slide={{ duration: 196, easing: cubicInOut }}
				type="text"
				placeholder="Which firmware / dongle?"
				bind:value={generalData.custom_firmware_dongle_name}
			/>
		{/if}
	</fieldset>
</section>

{#snippet controllerSelect(type: keyof ReportControllers, niceName: string)}
	{#each CONTROLLER_LIST.filter((c) => {
		return c.type === type;
	}) as controller (controller.type)}
		<label for={`general-controller-${type}`}>
			<input
				type="checkbox"
				id={`general-controller-${type}`}
				name={`general-controller-${type}`}
				bind:checked={generalData.controllers[type]}
			/>
			<controller.icon style="width: 1.6em; height: 1.6em;" />
			<span>
				{#if type.includes('generic')}
					Generic / Unlisted
				{:else}
					{niceName}
				{/if}
			</span>
		</label>
	{/each}
{/snippet}

<style lang="postcss">
fieldset {
	display: grid;
	align-items: center;
	gap: 1em;
	padding: 1em 2.5em;
	width: 100%;

	transition: all var(--transition-duration);
}

#general-controllers {
	display: flex;
	flex-flow: row wrap;
}
</style>
