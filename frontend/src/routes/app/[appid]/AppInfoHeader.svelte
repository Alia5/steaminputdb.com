<script lang="ts" module>
const CONTROLLER_SUPPORT_LEVEL_FULL = 2;
const CONTROLLER_SUPPORT_LEVEL_PARTIAL = 1;
</script>

<script lang="ts">
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client.js';
import { ControllerSupportRating, type ControllerSupportRatingValue } from '#lib/api/steaminputdbEnums.js';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import { assetUrlBase, communityUrlBase, steamStoreUrlBase } from '#lib/steamapi/const.js';
import { resolve } from '$app/paths';
import Icon from '@iconify/svelte';
import { cubicOut } from 'svelte/easing';
import { fade } from 'svelte/transition';
import IcoDesktop from '~icons/mdi/monitor';

import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import RatingUnknown from '#lib/assets/ratings/RatingUnknown.svg?component';
import IcoFullController from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IcoPartialController from '#lib/assets/steam_controller_type_svgs/xbox_partial.svg?component';
import IconHelp from '~icons/material-symbols/help-outline';

import IcoDs4Full from '#lib/assets/steam_controller_type_svgs/ps4.svg?component';
import IcoDs4Partial from '#lib/assets/steam_controller_type_svgs/ps4_partial.svg?component';
import IcoDs5Full from '#lib/assets/steam_controller_type_svgs/ps5.svg?component';
import IcoDs5Partial from '#lib/assets/steam_controller_type_svgs/ps5_partial.svg?component';
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';

import IcoSteam from '~icons/mdi/steam';
import IcoPCGW from '~icons/simple-icons/pcgamingwiki';
import IcoProtonDB from '~icons/simple-icons/protondb';
import IcoSteamDB from '~icons/simple-icons/steamdb';

let {
	appInfo,
	fallbackName,
	steamVersion,
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	isAllowedEditInfo,

	editControllerSupport = $bindable<boolean>(false),
	showLinks = $bindable<boolean>(true),
	showRating = $bindable<boolean>(true)
}: {
	appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
	fallbackName?: string;
	steamVersion?: { app_id: number; name: string };
	isAllowedEditInfo?: boolean;
	editControllerSupport?: boolean;
	showLinks?: boolean;
	showRating?: boolean;
} = $props();
</script>

<section class="app-header">
	<div class="app-lead">
		<div class="app-banner">
			{#if appInfo?.assets?.library_hero || appInfo?.assets?.package_header || appInfo?.assets?.main_capsule || appInfo?.assets?.header}
				{@const srcChosen = appInfo?.assets?.asset_url_format
					? `${assetUrlBase}${appInfo.assets?.asset_url_format?.replace(
							'${FILENAME}',
							appInfo?.assets?.library_hero ??
								appInfo.assets.package_header ??
								appInfo.assets.main_capsule ??
								appInfo.assets.header ??
								'undefined'
						)}`
					: undefined}
				{#if srcChosen}
					<picture class="capsule" transition:fade={{ duration: 196, easing: cubicOut }}>
						<enhanced:img src={srcChosen} alt="Thumbnail" height="100%"></enhanced:img>
					</picture>
				{/if}
			{/if}
			<div class="info">
				{#if appInfo?.assets?.community_icon}
					<picture transition:fade={{ duration: 196, easing: cubicOut }}>
						<enhanced:img
							src={`${communityUrlBase}${appInfo.app_id}/${appInfo.assets?.community_icon}.jpg`}
							alt="Icon"
						></enhanced:img>
					</picture>
				{:else}
					<!-- KEEP! -->
					{#if appInfo?.app_id == 413080}
						<IcoDesktop />
					{:else if appInfo}
						<IcoSteam style="width: 2.5em; height: 2.5em;" />
					{:else}
						<Icon icon="mdi:link-variant" width="2.5em" height="2.5em" />
					{/if}
				{/if}
				{#if !appInfo && fallbackName}
					<i>(Non Steam Shortcut)</i>
				{/if}
				<h1>{appInfo?.name ?? fallbackName}</h1>
				<div class="official-controller-support">
					{#if appInfo?.controller_support?.support_level === CONTROLLER_SUPPORT_LEVEL_FULL}
						<div
							{@attach tooltip({
								content: 'Full controller support',
								outDelay: 200,
								arrow: true,
								placement: 'bottom',
								autoPlacement: false
							})}
						>
							<IcoFullController width="2em" />
						</div>
					{:else if appInfo?.controller_support?.support_level === CONTROLLER_SUPPORT_LEVEL_PARTIAL}
						<div
							{@attach tooltip({
								content: 'Partial controller support',
								outDelay: 200,
								arrow: true,
								placement: 'bottom',
								autoPlacement: false
							})}
						>
							<IcoPartialController width="2em" />
						</div>
					{:else if !appInfo?.store_url_path}
						<!-- <div
								{@attach tooltip({
									content: 'Unknown controller support',
									outDelay: 200,
									arrow: true,
									placement: 'bottom',
									autoPlacement: false
								})}
								class="stacked"
							>
								<IcoFullController width="2em" opacity="0.5" />
								<IcoUnknown width="2em" height="2em" style="z-index: 1;" />
							</div> -->
					{/if}
					{#if appInfo?.controller_support?.steaminputapi_support}
						<div
							{@attach tooltip({
								content: 'Steam Input API support',
								outDelay: 200,
								arrow: true,
								placement: 'bottom',
								autoPlacement: false
							})}
						>
							<IcoSIAPI width="2em" />
						</div>
					{/if}
					{#if appInfo?.controller_support?.ds4_wired_support}
						<div
							{@attach tooltip({
								content: 'Native DualShock Controller support (USB only)',
								outDelay: 200,
								arrow: true,
								placement: 'bottom',
								autoPlacement: false
							})}
						>
							<IcoDs4Partial width="2em" />
						</div>
					{/if}
					{#if appInfo?.controller_support?.ds4_wireless_support}
						<div
							{@attach tooltip({
								content: 'Native DualShock Controller support',
								outDelay: 200,
								arrow: true,
								placement: 'bottom',
								autoPlacement: false
							})}
						>
							<IcoDs4Full width="2em" />
						</div>
					{/if}
					{#if appInfo?.controller_support?.ds5_wired_support}
						<div
							{@attach tooltip({
								content: 'Native DualSense Controller support (USB only)',
								outDelay: 200,
								arrow: true,
								placement: 'bottom',
								autoPlacement: false
							})}
						>
							<IcoDs5Partial width="2em" />
						</div>
					{/if}
					{#if appInfo?.controller_support?.ds5_wireless_support}
						<div
							{@attach tooltip({
								content: 'Native DualSense Controller support',
								outDelay: 200,
								arrow: true,
								placement: 'bottom',
								autoPlacement: false
							})}
						>
							<IcoDs5Full width="2em" />
						</div>
					{/if}
				</div>
			</div>
		</div>

		{#if showRating}
			<div class="rating-container card glass">
				{#snippet ratingText(rating: ControllerSupportRatingValue)}
					{#if rating === ControllerSupportRating.Platinum}
						<div>
							<span style="color: #afd5e0;">Platinum</span>
						</div>
					{:else if rating === ControllerSupportRating.Gold}
						<div>
							<span style="color: #d4a74f;">Gold</span>
						</div>
					{:else if rating === ControllerSupportRating.Silver}
						<div>
							<span style="color: silver;">Silver</span>
						</div>
					{:else if rating === ControllerSupportRating.Bronze}
						<div>
							<span style="color: #b1865b;">Bronze</span>
						</div>
					{:else if rating === ControllerSupportRating.Stone}
						<div>
							<span>Coal</span>
						</div>
					{:else if rating === ControllerSupportRating.Wood}
						<div>
							<span>No support</span>
						</div>
					{:else}
						<div>
							<span>Not yet rated</span>
						</div>
					{/if}
				{/snippet}
				{#snippet controllerSupportRatingHelp()}
					<div>
						<strong style="padding-bottom: 0.5em">Rating info</strong>
						<ul>
							<li>
								<span style="display: inline-flex; gap: 1ch">
									General controller support:
									<div
										style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;"
									>
										{@render ratingText(
											appInfo?.steaminputdb_info?.controller_support_rating || 0
										)}
									</div>
								</span>
							</li>
							{#if appInfo?.steaminputdb_info?.mixed_input && Object.values(appInfo?.steaminputdb_info?.mixed_input).filter((v) => v !== undefined).length}
								<li>
									<span style="display: inline-flex; gap: 1ch">
										Mixed Input:
										<div
											style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;"
										>
											{@render ratingText(
												appInfo?.steaminputdb_info?.mixed_input?.rating || 0
											)}
										</div>
									</span>
								</li>
							{/if}
							{#if appInfo?.steaminputdb_info?.steaminputapi_support && Object.values(appInfo?.steaminputdb_info?.steaminputapi_support).filter((v) => v !== undefined).length}
								<li>
									<span style="display: inline-flex; gap: 1ch">
										Steam Input API:
										<div
											style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;"
										>
											{@render ratingText(
												appInfo?.steaminputdb_info?.steaminputapi_support?.rating || 0
											)}
										</div>
									</span>
								</li>
							{/if}
							<li>Total Rating is a weighted average</li>
						</ul>
						<span style="margin-top: 0.5em;">
							Learn more how <a
								href={resolve('/faq#how-we-rate-controller-support')}
								rel="noopener"
								target="_blank"
							>
								rating tiers
							</a> work
						</span>
					</div>
				{/snippet}
				<div
					class="rating-help"
					{@attach tooltip({
						snippet: controllerSupportRatingHelp,
						snippetInDefaultBackground: true,
						autoPlacement: true,
						outDelay: 200,
						arrow: true,
						arrowFollowCursor: true
					})}
				>
					<IconHelp style="width: 1.6em; height: 1.6em; color: var(--text-muted);" />
				</div>
				<div>
					{#if !appInfo?.steaminputdb_info}
						<div>
							<RatingUnknown />
							<span>Not yet rated</span>
						</div>
					{:else}
						{#if appInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Platinum}
							<div>
								<RatingPlatinum />
								<span style="color: #afd5e0;">Platinum</span>
							</div>
						{:else if appInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Gold}
							<div>
								<RatingGold />
								<span style="color: #d4a74f;">Gold</span>
							</div>
						{:else if appInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Silver}
							<div>
								<RatingSilver />
								<span style="color: silver;">Silver</span>
							</div>
						{:else if appInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Bronze}
							<div>
								<RatingBronze />
								<span style="color: #b1865b;">Bronze</span>
							</div>
						{:else if appInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Stone}
							<div>
								<RatingCoal />
								<span>Coal</span>
							</div>
						{:else if appInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Wood}
							<div>
								<RatingNoSupport style="color: firebrick;" />
								<span>No controller support</span>
							</div>
						{:else}
							<div>
								<RatingUnknown />
								<span>Not yet rated</span>
							</div>
						{/if}
						<div>
							{#if appInfo?.steaminputdb_info?.controller_support_rating}
								<div>
									{#if appInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Platinum}
										<RatingPlatinum />
										<IcoFullController
											style="width: 1.4em; height: 1.4em; color: #afd5e0;"
										/>
									{:else if appInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Gold}
										<RatingGold />
										<IcoFullController
											style="width: 1.4em; height: 1.4em; color: #d4a74f;"
										/>
									{:else if appInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Silver}
										<RatingSilver />
										<IcoFullController
											style="width: 1.4em; height: 1.4em; color: silver;"
										/>
									{:else if appInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Bronze}
										<RatingBronze />
										<IcoFullController
											style="width: 1.4em; height: 1.4em; color: #b1865b;"
										/>
									{:else if appInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Stone}
										<RatingCoal />
										<IcoFullController style="width: 1.4em; height: 1.4em;" />
									{:else if appInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Wood}
										<RatingNoSupport style="color: firebrick;" />
										<IcoFullController style="width: 1.4em; height: 1.4em;" />
									{:else}
										<RatingUnknown />
										<IcoFullController style="width: 1.4em; height: 1.4em;" />
									{/if}
								</div>
							{/if}
							{#if appInfo?.steaminputdb_info?.mixed_input?.rating}
								<div>
									{#if appInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Platinum}
										<RatingPlatinum />
										<IcoMixedInput style="width: 1.4em; height: 1.4em; color: #afd5e0;" />
									{:else if appInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Gold}
										<RatingGold />
										<IcoMixedInput style="width: 1.4em; height: 1.4em; color: #d4a74f;" />
									{:else if appInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Silver}
										<RatingSilver />
										<IcoMixedInput style="width: 1.4em; height: 1.4em; color: silver;" />
									{:else if appInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Bronze}
										<RatingBronze />
										<IcoMixedInput style="width: 1.4em; height: 1.4em; color: #b1865b;" />
									{:else if appInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Stone}
										<RatingCoal />
										<IcoMixedInput style="width: 1.4em; height: 1.4em;" />
									{:else if appInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Wood}
										<RatingNoSupport style="color: firebrick;" />
										<IcoMixedInput style="width: 1.4em; height: 1.4em;" />
									{/if}
								</div>
							{/if}
							{#if appInfo?.steaminputdb_info?.steaminputapi_support?.rating}
								<div>
									{#if appInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Platinum}
										<RatingPlatinum />
										<IcoSIAPI style="width: 1.4em; height: 1.4em; color: #afd5e0;" />
									{:else if appInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Gold}
										<RatingGold />
										<IcoSIAPI style="width: 1.4em; height: 1.4em; color: #d4a74f;" />
									{:else if appInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Silver}
										<RatingSilver />
										<IcoSIAPI style="width: 1.4em; height: 1.4em; color: silver;" />
									{:else if appInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Bronze}
										<RatingBronze />
										<IcoSIAPI style="width: 1.4em; height: 1.4em; color: #b1865b;" />
									{:else if appInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Stone}
										<RatingCoal />
										<IcoSIAPI style="width: 1.4em; height: 1.4em;" />
									{:else if appInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Wood}
										<RatingNoSupport style="color: firebrick;" />
										<IcoSIAPI style="width: 1.4em; height: 1.4em;" />
									{/if}
								</div>
							{/if}
						</div>
					{/if}
				</div>
			</div>
		{/if}
	</div>

	{#if showLinks}
		<div class="link-container">
			{#if steamVersion}
				<a
					href={resolve('/app/[appid]', { appid: `${steamVersion.app_id}` })}
					class="button"
					style="grid-auto-flow: column;"
				>
					<IcoSteam style="width: 1.4em; height: 1.4em;" />
					<span>Steam version: {steamVersion.name}</span>
				</a>
			{/if}
			{#if appInfo?.store_url_path}
				<a
					href={steamStoreUrlBase + appInfo?.store_url_path}
					class="button"
					target="_blank"
					rel="external"
					{@attach tooltip({
						content: 'View Steam store page',
						outDelay: 200,
						arrow: true,
						placement: 'bottom',
						autoPlacement: false,

						arrowFollowCursor: true
					})}
				>
					<IcoSteam style="width: 1.4em; height: 1.4em;" />
					<!-- <Icon icon="mdi:local-grocery-store" width="1.4em" height="1.4em" /> -->
				</a>
			{/if}
			{#if appInfo?.app_id && typeof appInfo?.app_id === 'number'}
				<a
					href={`https://steamdb.info/app/${appInfo.app_id}/`}
					class="button"
					target="_blank"
					rel="external"
					{@attach tooltip({
						content: 'View on SteamDB',
						outDelay: 200,
						arrow: true,
						placement: 'bottom',
						autoPlacement: false,
						arrowFollowCursor: true
					})}
				>
					<IcoSteamDB style="width: 1.4em; height: 1.4em;" />
				</a>
				<a
					href={`https://www.protondb.com/app/${appInfo.app_id}`}
					class="button"
					target="_blank"
					rel="external"
					{@attach tooltip({
						content: 'View on ProtonDB',
						outDelay: 200,
						arrow: true,
						placement: 'bottom',
						autoPlacement: false,

						arrowFollowCursor: true
					})}
				>
					<IcoProtonDB style="width: 1.4em; height: 1.4em;" />
				</a>
				<a
					href={`https://www.pcgamingwiki.com/api/appid.php?appid=${appInfo.app_id}`}
					class="button"
					target="_blank"
					rel="external"
					{@attach tooltip({
						content: 'View on PCGaming Wiki',
						outDelay: 200,
						arrow: true,
						placement: 'bottom',
						autoPlacement: false,

						arrowFollowCursor: true
					})}
				>
					<IcoPCGW style="width: 1.4em; height: 1.4em;" />
				</a>
			{/if}
		</div>
	{/if}
</section>

<style lang="postcss">
section.app-header {
	display: flex;
	flex-flow: row wrap;
	width: 100%;
	gap: 1em;
	max-width: calc(100svw - 2em);
	container-type: inline-size;
	justify-self: center;
	justify-content: center;

	.app-lead {
		display: flex;
		flex-flow: row wrap;
		gap: 1em;
		margin-right: auto;
		flex-grow: 1;
		width: 100%;
	}

	.stacked {
		display: grid;
		grid-template-areas: 'stack';
		grid-template-columns: 1fr;
		grid-template-rows: 1fr;
		place-items: center;
		& > :global(*) {
			grid-area: stack;
		}
	}

	.rating-container {
		position: relative;
		display: grid;
		place-items: center;
		color: var(--text-color);
		min-height: 192px;
		min-width: 222px;
		height: fit-content;
		& > :last-child {
			height: fit-content;
			display: grid;
			place-items: center;
			& > :first-child {
				display: grid;
				place-items: center;

				& > :global(svg) {
					max-height: 6.66em;
					width: 6.66em;
					filter: drop-shadow(1px 2px 2px rgb(0 0 0 / 0.5));
				}
				& span {
					color: var(--text-color-dark);
					white-space: nowrap;
					font-size: 1.6em;
					font-weight: bold;
					text-align: center;
					filter: drop-shadow(2px 2px 0px black) drop-shadow(-1px -1px 0px black)
						drop-shadow(2px 0 1px black) drop-shadow(0 2px 1px black);
				}
				& :global(> *) {
					grid-row: 1 / span 1;
					grid-column: 1 / span 1;
				}
			}
			& > :nth-child(2) {
				display: flex;
				flex-flow: row nowrap;
				gap: 1ch;
				align-items: center;
				justify-content: center;

				& > div {
					display: grid;
					place-items: center;
					color: var(--text-color-dark);

					& :global(> *) {
						grid-row: 1;
						grid-column: 1;
					}
					& :global(> :last-child) {
						z-index: 10;
					}
				}
				& :global(svg:first-of-type) {
					margin-top: 1em;
					height: 2.4em;
					width: 2.4em;
					filter: drop-shadow(1px 2px 2px rgb(0 0 0 / 0.5));
				}
				& :global(svg:last-of-type) {
					margin-top: 1em;
					filter: drop-shadow(2px 2px 0px rgb(0 0 0 / 0.5)) drop-shadow(-1px -1px 0px black)
						drop-shadow(1px 0 1px black) drop-shadow(0 1px 1px black);
				}
			}
		}
		.rating-help {
			position: absolute;
			top: 1em;
			right: 1em;
		}

		flex-grow: 1;
	}

	.app-banner {
		position: relative;
		display: grid;
		align-items: center;
		min-height: 12em;
		padding: 1em 1.6em;
		flex-grow: 9999999;
		min-width: min(100cqi, 32em);
		color: var(--text-color-dark);

		& .capsule {
			position: absolute;
			inset: 0;
			height: 100%;
			width: 100%;
			object-fit: cover;
			object-position: center;
			z-index: -1;
			border-radius: 1em;
			box-shadow: 0 0.25em 0.5em black;

			object-fit: cover;
			object-position: center;
			box-shadow: 0 0.2em 0.7em 0em var(--shadow-color);

			& img {
				width: 100%;
				height: 100%;
			}
		}

		& picture,
		& img {
			object-fit: cover;
			object-position: center;
			overflow: hidden;
		}

		& > .info {
			display: grid;
			grid-template-columns: minmax(min-content, 2em) auto;
			width: 100%;
			margin-right: auto;
			align-items: center;
			grid-column-gap: 1em;
			grid-row-gap: 0.25em;

			filter: drop-shadow(2px 2px 2px black) drop-shadow(0px 0px 8px black);

			& > i {
				grid-row: 2 / span 1;
				grid-column: 1 / span 2;
			}

			& h1 {
				text-overflow: ellipsis;
				width: 100%;
				overflow: hidden;
				margin-right: auto;
			}

			& .official-controller-support {
				grid-column: 1 / -1;
				display: flex;
				flex-direction: row wrap;
				gap: 1ch;
				align-items: center;
				/* background: rebeccapurple; */
			}
		}
	}

	& .link-container {
		display: flex;
		flex-flow: row wrap-reverse;
		align-items: start;
		justify-content: center;
		gap: 1em;
		& > a {
			white-space: nowrap;
			display: grid;
			align-items: center;
			justify-content: center;
			gap: 0.5ch;
			font-weight: bold;
			background: linear-gradient(
				215deg,
				color-mix(in srgb, var(--card-color), transparent 35%) 0%,
				color-mix(in srgb, var(--card-color), transparent 60%) 70%
			);
		}
		& .button {
			padding: 1em;
			&:hover,
			&:focus-visible {
				color: var(--text-color-dark);
				background-color: var(--color-primary);
			}
		}
	}
}
</style>
