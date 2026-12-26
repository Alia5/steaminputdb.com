<script lang="ts">
import type { Snippet } from 'svelte';

const { children }: { children: Snippet } = $props();
</script>

<div class="capsules">
	<div>
		{@render children()}
	</div>
</div>

<style lang="postcss">
.capsules {
	display: grid;
	place-items: center;
	padding: 0.5em;
	& > div {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: min(70dvw, 240px);
		gap: 1em;
		justify-content: center;
	}

	overflow-x: auto;
	width: 100%;
	height: fit-content;
}
</style>
