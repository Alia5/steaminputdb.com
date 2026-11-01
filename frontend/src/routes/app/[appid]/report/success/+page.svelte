<script lang="ts">
import SC2 from '#lib/assets/SC2_Googley.svg.svelte';
import { assetUrlBase, storePageBackgroundBase } from '#lib/steamapi/const';
import { resolve } from '$app/paths';
import { page } from '$app/state';
import { onMount } from 'svelte';
import type { PageProps } from './$types';

let { data }: PageProps = $props();

let appInfo = $derived(data.appInfo);

const pageBGURL = $derived.by(() => {
	if (!appInfo?.assets) {
		return;
	}
	if (appInfo.assets.page_background) {
		return `${assetUrlBase}${appInfo.assets.asset_url_format?.replace(
			'${FILENAME}',
			appInfo.assets.page_background
		)}`;
	}
	if (appInfo.assets.raw_page_background) {
		return `${storePageBackgroundBase}${appInfo.assets.asset_url_format?.replace(
			'${FILENAME}',
			appInfo.assets.raw_page_background
		)}`;
	}
	if (appInfo.assets.page_background_path) {
		return `${storePageBackgroundBase}${appInfo.assets.page_background_path}`;
	}
});

let eyes = $state<{
	left: HTMLElement;
	right: HTMLElement;
}>({
	left: undefined!,
	right: undefined!
})!;

onMount(() => {
	const group = document.querySelector('#sc2>*>svg>g>:last-child')!;
	eyes.left = group.children[0] as HTMLElement;
	eyes.right = group.children[1] as HTMLElement;
});
</script>

<svelte:window
	onmousemove={(e) => {
		if (!eyes || !eyes.left || !eyes.right) {
			return;
		}
		Object.values(eyes).forEach((eye) => {
			const rect = eye.getBoundingClientRect();
			const eyeX = rect.left + rect.width / 2;
			const eyeY = rect.top + rect.height / 2;
			const deltaX = e.clientX - eyeX;
			const deltaY = e.clientY - eyeY;
			const angle = Math.atan2(deltaY, deltaX);
			const distance = Math.min(16, Math.hypot(deltaX, deltaY) / 2);
			const translateX = Math.cos(angle) * distance;
			const translateY = Math.sin(angle) * distance;
			eye.style.transform = `translate(${translateX}px, ${translateY}px)`;
		});
	}}
/>

<svelte:head>
	<title>SteamInputDB - Report submitted</title>
	<meta name="robots" content="noindex" />
	<meta property="og:site_name" content="SteamInputDB" />
	<meta property="og:type" content="website" />
	<meta property="og:url" content={page.url.href} />
	<meta property="og:title" content="SteamInputDB - Report submitted" />
	<meta
		name="description"
		content="Thank you for submitting a controller support report. A moderator must approve it before it is published."
	/>
	<meta
		property="og:description"
		content="Thank you for submitting a controller support report. A moderator must approve it before it is published."
	/>
	<meta name="twitter:card" content="summary" />
	<meta name="twitter:title" content="SteamInputDB - Report submitted" />
	<meta
		name="twitter:description"
		content="Thank you for submitting a controller support report. A moderator must approve it before it is published."
	/>
</svelte:head>

<main style={pageBGURL ? `--bg: url('${pageBGURL}')` : ''}>
	<div>
		<section>
			<h1>Thank you for your report!</h1>
			<p>A moderator must approve your report before it is published.</p>
			<div class="button-row">
				<a href={resolve('/app/[appid]', { appid: page.params.appid! })} class="button"
					>Go back to the games page</a
				>
				{#if page.data.steamId}
					<a href={resolve(`user/${page.data.steamId}`)} class="button">Go to your profile</a>
				{/if}
			</div>
		</section>
		<section id="sc2">
			<SC2
				height="100%"
				--eyes-color="black"
				--eyes-white-color="var(--text-color-dark)"
				--eyes-border-color="light-dark(var(--text-color-light), transparent)"
			/>
		</section>
	</div>
</main>

<style lang="postcss">
main {
	padding: 2em;
	display: grid;
	place-items: center;
	position: relative;
	isolation: isolate;

	&::before {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		top: 0;
		height: min(100%, 100dvh);
		background: var(--bg, transparent) top/cover no-repeat;
		mask: linear-gradient(0deg, transparent, white 100%);
		mask-type: alpha;
		z-index: -2;
		transition: all 0.75s ease-in-out;
	}

	& > div {
		display: grid;
		place-items: center;
		gap: 4em;
		width: 100%;
		height: 100%;
	}
}

section {
	display: grid;
	place-items: center;
	gap: 1em;
	text-align: center;
}

h1 {
	color: var(--color-primary);
}

p {
	font-size: 1.2em;
	font-weight: bold;
	& strong {
		color: var(--highlight-color);
	}
}

.button-row {
	display: flex;
	flex-flow: row wrap;
	justify-content: center;
	gap: 1em;
	margin-top: 1em;
}

#sc2 {
	filter: drop-shadow(0px 0.25em 0.2em var(--shadow-color));
	max-height: 16em;
	height: 100%;
	width: 100%;
	display: grid;
	place-items: center;
	padding: 0.5em;
	@media (any-pointer: coarse) {
		:global(ellipse) {
			transition: transform calc(var(--transition-duration) * 2) var(--default-ease);
		}
	}
}
</style>
