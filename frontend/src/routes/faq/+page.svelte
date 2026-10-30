<script lang="ts">
import ToC from '#lib/components/ToC.svelte';
import Content from './content.svx';

let content = $state<HTMLElement>();
</script>

<svelte:head>
	<title>SteamInputDB - FAQ</title>
	<meta property="og:title" content="SteamInputDB - FAQ" />
	<meta name="description" content="Frequently Asked Questions about SteamInputDB" />
	<meta property="og:description" content="Frequently Asked Questions about SteamInputDB" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content="SteamInputDB - FAQ" />
	<meta name="twitter:description" content="Frequently Asked Questions about SteamInputDB" />
</svelte:head>

<main>
	<div bind:this={content} class="mdcontainer">
		<Content />
	</div>
	<aside>
		<ToC container={content} />
	</aside>
</main>

<style lang="postcss">
:global(html) {
	scroll-behavior: smooth;
}

main {
	--header-offset: 7em;
	padding: 2em;
	display: grid;
	grid-template-columns: minmax(0, 1fr) 16em;
	gap: 2em;
	height: 100%;
	min-width: 50%;
	--max-width: 1440px;
	max-width: min(100%, var(--max-width));
	place-self: center;

	@media (max-width: 1000px) {
		grid-template-columns: 100%;
	}
}

aside {
	position: sticky;
	top: var(--header-offset);
	align-self: start;
	max-height: calc(100dvh - var(--header-offset) - 2em);
	overflow: auto;

	@media (max-width: 1000px) {
		display: none;
	}
}

div {
	display: grid;
	text-align: justify;
	gap: 0.5em;
	height: fit-content;

	font-size: 1.25em;

	:global(h1),
	:global(h2),
	:global(h3),
	:global(h4),
	:global(h5),
	:global(h6) {
		margin-top: 0.5em;
		margin-bottom: 0.2em;
		scroll-margin-top: var(--header-offset);
	}
	:global(li) {
		margin-bottom: 0.33em;
	}
	:global(ol),
	:global(ul) {
		overflow: hidden;
		padding-left: 1.5em;
		margin-left: 0;
		margin-bottom: 1em;
	}
	:global(p) {
		margin-bottom: 0.5em;
	}
}
</style>
