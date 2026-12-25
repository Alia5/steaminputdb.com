<script lang="ts">
import type { ControllerGroup } from './config.types';
import { glyphFor } from './glyphs/glyphFor.svelte';
import { getGyroButtons } from './helper';

const {
	group,
	selectedController
}: {
	group: ControllerGroup;
	selectedController: string;
} = $props();

const buttons = $derived(getGyroButtons(group.settings, selectedController));
const requireAll = $derived(
	buttons.length > 1 && group.settings?.gyro_ratchet_button_requireany_or_all == '1'
);
// despite the name: 0 = disables gyro, 1 = enables gyro (default), 2 = toggles gyro
const behavior = $derived(
	({ '0': 'Hold to disable Gyro', '2': 'Press to toggle Gyro' } as Record<string, string>)[
		String(group.settings?.gyro_button_invert)
	] ?? 'Hold to enable Gyro'
);
</script>

{#if buttons.length}
	<span>Choose Gyro Button(s)</span>
	{#each buttons as name (name)}
		<div class="gyro-glyph">
			{@render glyphFor(selectedController, name)}
		</div>
	{/each}
	{#if buttons.length > 1}
		<span>{requireAll ? 'All buttons required' : 'Any button'}</span>
	{/if}
	<span>{behavior}</span>
{:else}
	<span>Always On</span>
{/if}

<style lang="postcss">
.gyro-glyph {
	display: flex;
	flex-flow: row wrap;
	align-items: center;
	justify-content: center;
}
</style>
