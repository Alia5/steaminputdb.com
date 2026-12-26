<script lang="ts">
import type { components } from '#lib/api/openapi';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import Tabs from '#lib/components/Tabs.svelte';
import { log } from '#lib/log.js';
import { deserialize } from '$app/forms';
import { cubicIn, cubicOut } from 'svelte/easing';
import { fade, fly } from 'svelte/transition';
import IcoArrowUp from '~icons/mdi/arrow-up';
import type { PageProps } from './$types';
import ApprovedReportSearch from './ApprovedReportSearch.svelte';
import PendingReportSearch from './PendingReportSearch.svelte';

let { data }: PageProps = $props();

let showBackToTop = $state(false);

// svelte-ignore state_referenced_locally
// eslint-disable-next-line svelte/prefer-writable-derived
let pendingResults = $state(data?.reports);
$effect(() => {
	pendingResults = data?.reports;
});

// svelte-ignore state_referenced_locally
// eslint-disable-next-line svelte/prefer-writable-derived
let approvedResults = $state(data?.approvedReports);
$effect(() => {
	approvedResults = data?.approvedReports;
});

let playerInfoMap = $state<Record<string, components['schemas']['UserInfoResponse']>>({});
let infoAppIdMap = $state<Record<number, components['schemas']['AppItem']>>({});

$effect(() => {
	const combinedResults = [...(pendingResults?.items ?? []), ...(approvedResults?.items ?? [])];
	combinedResults.forEach((report) => {
		if (!report.steam_user_id) {
			return;
		}
		if (playerInfoMap[report.steam_user_id]) {
			return;
		}
		const idCopy = report.steam_user_id;
		playerInfoMap[idCopy] = {
			steamid: idCopy
		} as components['schemas']['UserInfoResponse'];
		const fields = new FormData();
		fields.set('user_id', idCopy);
		fetch('?/userinfo', {
			method: 'POST',
			body: fields
		})
			.then(async (response) => {
				const resp = deserialize(await response.text());
				if (resp.type !== 'success') {
					log.error('Error fetching user info', 'user_id', idCopy, 'error', resp);
					return;
				}
				if (!resp.data) {
					log.error('No data in response when fetching user info', 'user_id', idCopy);
					return;
				}
				playerInfoMap[idCopy] = resp.data as components['schemas']['UserInfoResponse'];
			})
			.catch((err) => {
				log.error('Error fetching user info', 'user_id', idCopy, 'error', err);
				delete playerInfoMap[idCopy];
			});
	});
});

$effect(() => {
	const combinedResults = [...(pendingResults?.items ?? []), ...(approvedResults?.items ?? [])];
	combinedResults.forEach((report) => {
		if (!report.app_id) {
			return;
		}
		if (infoAppIdMap[report.app_id]) {
			return;
		}
		const idCopy = report.app_id;
		infoAppIdMap[idCopy] = {
			app_id: idCopy
		} as components['schemas']['AppItem'];
		const fields = new FormData();
		fields.set('app_id', `${idCopy}`);
		fetch('?/appinfo', {
			method: 'POST',
			body: fields
		})
			.then(async (response) => {
				const resp = deserialize(await response.text());
				if (resp.type !== 'success') {
					log.error('Error fetching store info', 'appid', idCopy, 'error', resp);
					return;
				}
				if (!resp.data) {
					log.error('No data in response when fetching store info', 'appid', idCopy);
					return;
				}
				infoAppIdMap[idCopy] = resp.data as components['schemas']['AppItem'];
			})
			.catch((err) => {
				log.error('Error fetching store info', 'appid', idCopy, 'error', err);
				delete infoAppIdMap[idCopy];
			});
	});
});
</script>

<svelte:head>
	<title>SteamInputDB | User reports</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<main>
	<div>
		<h1>User reports</h1>

		{#snippet pendingReportSearch()}
			<PendingReportSearch
				data={data}
				bind:showBackToTop={showBackToTop}
				bind:playerInfoMap={playerInfoMap}
				bind:infoAppIdMap={infoAppIdMap}
				bind:results={pendingResults}
			/>
		{/snippet}
		{#snippet approvedReportSearch()}
			<ApprovedReportSearch
				data={data}
				bind:showBackToTop={showBackToTop}
				bind:playerInfoMap={playerInfoMap}
				bind:infoAppIdMap={infoAppIdMap}
				bind:results={approvedResults}
			/>
		{/snippet}
		<Tabs
			tabs={[
				{ title: 'Pending', content: pendingReportSearch },
				{ title: 'Approved', content: approvedReportSearch }
			]}
		/>

		{#if showBackToTop}
			<button
				out:fade={{ duration: 196, easing: cubicIn }}
				in:fly={{ y: '2dvh', duration: 196, easing: cubicOut }}
				id="back-to-top"
				{@attach tooltip({ content: 'Back to top' })}
				onclick={() => window.scrollTo({ top: 0, behavior: 'smooth' })}
			>
				<IcoArrowUp style="width: 1.5em;" />
			</button>
		{/if}
	</div>
</main>

<style lang="postcss">
main {
	position: relative;
	isolation: isolate;
	display: grid;
	padding: 1em;
	width: 100%;
	overflow: clip;
	& > :first-child {
		display: grid;
		place-self: baseline center;
		gap: 1em;
		place-items: center;
		min-width: 50%;
		--max-width: 1440px;
		max-width: min(100%, var(--max-width));
		width: 100%;
		isolation: isolate;
	}
	:global(#back-to-top) {
		position: fixed;
		bottom: 2dvh;
		right: 2dvw;
		border-radius: 100dvh;
		aspect-ratio: 1/1;
		padding: 1em;
		background:
			linear-gradient(
				215deg,
				color-mix(in srgb, var(--card-color), transparent 75%) 0%,
				color-mix(in srgb, var(--card-color), transparent 90%) 70%
			),
			var(--bg-noise-transparent);
		background-color: color-mix(in srgb, var(--color-primary), transparent 20%);
	}
}
</style>
