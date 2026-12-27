<script lang="ts">
	import Logo from '$lib/assets/logo.svg?component';
	import { openSidbBPM } from '$lib/open_sidb_bpm';
	import SteamReactFocusable from './steam_react_focusable.svelte';

	const {
		steamClasses
	}: {
		steamClasses?: string;
	} = $props();
</script>

<SteamReactFocusable onClick={openSidbBPM} noFocusRing class={steamClasses}>
	<Logo role="img" aria-label="SteamInputDB" />
</SteamReactFocusable>
