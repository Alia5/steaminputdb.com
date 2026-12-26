<script lang="ts">
import { deserialize } from '$app/forms';
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client.js';
import type { components } from '#lib/api/openapi';
import { log } from '#lib/log.js';
import { controllertype } from '#lib/snippets/controllertype.svelte';
import IconLink from '~icons/mdi/link-variant';
import IconSteam from '~icons/mdi/steam';
import CapsuleBar from './CapsuleBar.svelte';
import CapsuleCard from './CapsuleCard.svelte';

const {
	hotConfigs
}: {
	hotConfigs: Exclude<
		ResponseVariantByKey<ResponseData<'POST', '/v1/search/configs'>, 'items'>['items'],
		null | undefined
	>;
} = $props();

let infoAppIdMap = $state<Record<number, components['schemas']['AppItem']>>({});

$effect(() => {
	hotConfigs?.forEach((cfg) => {
		if (!cfg.app_id) {
			return;
		}
		if (infoAppIdMap[cfg.app_id]) {
			return;
		}
		const idCopy = cfg.app_id;
		infoAppIdMap[idCopy] = {
			app_id: idCopy
		} as components['schemas']['AppItem'];
		const fields = new FormData();
		fields.set('app_id', `${idCopy}`);
		fetch('/?/appinfo', {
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

<CapsuleBar>
	{#each hotConfigs as config (config.file_id)}
		{@const app = infoAppIdMap?.[config.app_id || 0]}
		{#if app?.name}
			<CapsuleCard path={`/config/${config.file_id}`} assets={app.assets}>
				<span>
					{@render controllertype({ item: config })}
				</span>
				<i>
					{#if config.app_id}
						<IconSteam style="width: 1.2em; height: 1.2em;" />
					{:else}
						<IconLink style="width: 1.2em; height: 1.2em;" />
					{/if}
					{app.name}
				</i>
				<div></div>
				<div>
					<strong>{config.title}</strong>
				</div>
			</CapsuleCard>
		{/if}
	{/each}
</CapsuleBar>
