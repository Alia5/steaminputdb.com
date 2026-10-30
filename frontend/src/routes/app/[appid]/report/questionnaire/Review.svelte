<script lang="ts">
import type { components } from '#lib/api/openapi.js';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IconMdiClipboardCheck from '~icons/mdi/clipboard-check-outline';

let {
	questionnaireData = $bindable()
}: {
	questionnaireData: Exclude<Required<components['schemas']['AppItem']['steaminputdb_info']>, undefined>; // TODO: type
} = $props();
</script>

<section id="review" class="card glass" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
	<h3>
		<IconMdiClipboardCheck style="width: 1.6em; height: 1.6em;" /> <span>Summary</span>
	</h3>
</section>

<style lang="postcss">
</style>
