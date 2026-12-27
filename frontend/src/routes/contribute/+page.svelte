<script lang="ts">
import Search from '#lib/components/header/Search.svelte';
import { resolve } from '$app/paths';
import type { PageProps } from './$types';
import Content from './content.svx';

const pageTitle = 'Contribute - Submit Controller Support Reports | SteamInputDB';
const pageDescription =
	'Played a Steam game with a controller? Submit a report and rate its controller, Mixed Input and Steam Input API support on SteamInputDB, the Steam Input DB.';

let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{pageTitle}</title>
	<meta property="og:type" content="website" />
	<meta property="og:title" content={pageTitle} />
	<meta name="description" content={pageDescription} />
	<meta property="og:description" content={pageDescription} />
	<meta property="og:image" content="https://www.steaminputdb.com/ogimage-new.png" />
	<meta property="og:image:alt" content="SteamInputDB preview image" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={pageTitle} />
	<meta name="twitter:description" content={pageDescription} />
	<meta name="twitter:image" content="https://www.steaminputdb.com/ogimage-new.png" />
	<meta name="twitter:image:alt" content="SteamInputDB preview image" />
</svelte:head>

<main>
	<div>
		<div class="search">
			{#if data.userInfo}
				<Search
					searchAction="?/search"
					previewAction="?/searchPreview"
					placeholder="Game..."
					gameLinkSuffix="/report"
				/>
				<span>You can also use Steam AppIDs or paste Steam store links</span>
			{:else}
				<strong><a href={resolve('/login')}>Log in</a> to submit a Report!</strong>
			{/if}
		</div>
		<div class="mdcontainer">
			<Content />
		</div>
	</div>
</main>

<style lang="postcss">
main {
	padding: 2em;
	display: grid;
	gap: 2em;
	justify-content: center;
	height: 100%;
	min-width: 50%;
	--max-width: 1440px;
	max-width: min(100%, var(--max-width));
	place-self: center;
	& > div {
		display: grid;
		gap: 2em;
		place-items: center;
		height: fit-content;
		padding-top: 10em;
	}
}

.search {
	isolation: isolate;
	z-index: 1;
	width: min(100%, 48em);
	& :global(search) {
		width: min(100%, 48em);
	}
	place-items: center;
	display: grid;
	gap: 0.5em;

	& span {
		z-index: -1;
	}

	& :global(dialog[open]) {
		border-radius: var(--corner-radius);
		z-index: 999;
	}
	& :global(dialog[open]::before),
	& :global(dialog[open]::after) {
		display: none;
	}
}

.mdcontainer {
	display: grid;
	text-align: justify;
	gap: 0.5em;
	height: fit-content;
	width: 100%;
	font-size: 1.1em;
	line-height: 1.2;
	:global(h1),
	:global(h2),
	:global(h3),
	:global(h4),
	:global(h5),
	:global(h6) {
		margin-top: 0.5em;
		margin-bottom: 0.2em;
	}
}
</style>
