<script lang="ts">
import Logo from '$lib/assets/logo.svg?component';
import { sidbURLForCurrentApp } from '$lib/open_sidb';
import SteamReactFocusable from './steam_react_focusable.svelte';

const {
	openUrl,
	steamClasses
}: {
	openUrl: (url: string) => void;
	steamClasses: string;
} = $props();
</script>

<SteamReactFocusable
	onClick={() => openUrl(sidbURLForCurrentApp())}
	noFocusRing
	class="{steamClasses} sidb_desktop_button"
>
	<Logo role="img" aria-label="SteamInputDB" />
</SteamReactFocusable>

<style lang="postcss">
:global {
	.sidb_desktop_button {
		& svg {
			opacity: 0.6;
		}
		&:hover,
		&:focus-visible {
			& svg {
				opacity: 1;
			}
		}
	}
}
</style>
