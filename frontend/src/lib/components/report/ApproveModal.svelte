<script lang="ts">
import type { components } from '#lib/api/openapi';
import { ControllerSupportRating, type ControllerSupportRatingValue } from '#lib/api/steaminputdbEnums';
import { suggestRatings } from '#lib/rating';
import { cubicOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import AppInfoHeader from '../../../routes/app/[appid]/AppInfoHeader.svelte';
import ControllerSupport from '../../../routes/app/[appid]/ControllerSupport.svelte';
import ControllerSupportEditor from '../../../routes/app/[appid]/ControllerSupportEditor.svelte';
import Modal from '../Modal.svelte';
import UserReport from './UserReport.svelte';
import { mergeReport } from './mergeReport';

import IcoChevronDown from '~icons/mdi/chevron-down';
import IcoChevronUp from '~icons/mdi/chevron-up';
import IcoClose from '~icons/mdi/close';
import IcoPencil from '~icons/mdi/pencil';

import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import RatingUnknown from '#lib/assets/ratings/RatingUnknown.svg?component';
import { tooltip } from '#lib/attachments/tooltip.svelte';
import { log } from '#lib/log';
import { toast } from '#lib/toaster/toaster.svelte';
import { deserialize, enhance } from '$app/forms';
import { refreshAll } from '$app/navigation';
import { resolve } from '$app/paths';

import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IcoXbox from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';

let {
	reportId = $bindable(),
	userReport,
	infoAppIdMap = $bindable({}),
	playerInfoMap = $bindable({})
}: {
	reportId: string | undefined;
	userReport: components['schemas']['UserReport'];
	infoAppIdMap: Record<number, components['schemas']['AppItem']>;
	playerInfoMap: Record<string, components['schemas']['UserInfoResponse']>;
} = $props();

let dialog = $state<HTMLDialogElement>()!;
let rejectPopover = $state<HTMLDialogElement>()!;
let approveOnlyButton = $state<HTMLButtonElement>()!;
let open = $derived(!!reportId);

const appInfo = $derived(infoAppIdMap[userReport.app_id!]!);

let ratingMedians = $state<components['schemas']['RatingMedians']>();

const loadRatingMedians = () => {
	const fields = new FormData();
	fields.set('app_id', `${userReport.app_id}`);
	fetch(`${resolve('/pending-reports')}?/ratingMedians`, {
		method: 'POST',
		body: fields
	})
		.then(async (response) => {
			const result = deserialize(await response.text());
			if (result.type !== 'success') {
				throw result;
			}
			ratingMedians = result.data as components['schemas']['RatingMedians'];
		})
		.catch((e) => {
			log.error('Failed to get rating medians', 'app_id', userReport.app_id, 'error', e);
			toast({
				message: 'Failed to load rating medians',
				color: 'firebrick'
			});
		});
};

let mergedSIDBInfo: components['schemas']['SIDBControllerSupport'] = $derived({
	...mergeReport(appInfo?.steaminputdb_info, userReport, ratingMedians)
});

let mergedAppInfo: components['schemas']['AppItem'] = $derived.by(() => {
	return {
		...appInfo,
		steaminputdb_info: mergedSIDBInfo
	};
});

let displayReport = $state(true);
let editingInfo = $state(false);
let showUnmerged = $state(false);

let previewAppInfo = $derived(showUnmerged ? infoAppIdMap[userReport.app_id!]! : mergedAppInfo);

let updateInfoBlocker = $derived(
	ratingMedians === undefined
		? 'Rating medians are still loading'
		: showUnmerged
			? 'Merged game info must be displayed'
			: JSON.stringify(mergedSIDBInfo).includes('EDIT USER NOTES')
				? 'All "EDIT USER NOTES" headings must be removed from the notes'
				: undefined
);
</script>

<Modal
	open={open}
	--backdrop-filter="blur(4px)"
	bind:dialog={dialog}
	onOpen={loadRatingMedians}
	onClose={() => {
		reportId = undefined;
		displayReport = true;
		editingInfo = false;
		ratingMedians = undefined;
	}}
>
	<div class="wrapper">
		<div class="card glass">
			<section id="head">
				<AppInfoHeader
					appInfo={appInfo}
					showLinks={false}
					showRating={false}
					fallbackName={`${userReport.app_id}`}
					isAllowedEditInfo={false}
				/>
				<button class="plain" type="button" onclick={() => (reportId = undefined)}>
					<IcoClose style="width: 2.2em; height: 2.2em" />
				</button>
			</section>
			{#if !editingInfo}
				<section id="report">
					<div>
						<h3>User Report</h3>
						<button type="button" onclick={() => (displayReport = !displayReport)}>
							{!displayReport ? 'Display' : 'Hide'} Report
							{#if displayReport}
								<IcoChevronUp style="width: 1.4em; height: 1.4em;" />
							{:else}
								<IcoChevronDown style="width: 1.4em; height: 1.4em;" />
							{/if}
						</button>
					</div>
					{#if displayReport}
						<div transition:slide={{ duration: 196, easing: cubicOut }}>
							<UserReport
								userReport={userReport}
								forceDetails
								displayUser
								playerInfoMap={playerInfoMap}
							/>
						</div>
					{/if}
				</section>
				<section id="merged">
					<h3>
						{#if showUnmerged}Currently stored
						{:else}Merged{/if} Info
					</h3>
					<span>(What will be displayed on the games page)</span>
					<div>
						<ControllerSupport appInfo={previewAppInfo}></ControllerSupport>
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
						{#snippet ratingHelp()}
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
													previewAppInfo?.steaminputdb_info
														?.controller_support_rating || 0
												)}
											</div>
										</span>
									</li>
									{#if previewAppInfo?.steaminputdb_info?.mixed_input && Object.values(previewAppInfo?.steaminputdb_info?.mixed_input).filter((v) => v !== undefined).length}
										<li>
											<span style="display: inline-flex; gap: 1ch">
												Mixed Input:
												<div
													style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;"
												>
													{@render ratingText(
														previewAppInfo?.steaminputdb_info?.mixed_input
															?.rating || 0
													)}
												</div>
											</span>
										</li>
									{/if}
									{#if previewAppInfo?.steaminputdb_info?.steaminputapi_support && Object.values(previewAppInfo?.steaminputdb_info?.steaminputapi_support).filter((v) => v !== undefined).length}
										<li>
											<span style="display: inline-flex; gap: 1ch">
												Steam Input API:
												<div
													style="filter: drop-shadow(1px 2px 0px rgb(0 0 0 / 0.67)); font-weight: bold;"
												>
													{@render ratingText(
														previewAppInfo?.steaminputdb_info
															?.steaminputapi_support?.rating || 0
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
							class="rating-container card glass"
							{@attach tooltip({
								snippet: ratingHelp,
								snippetInDefaultBackground: true,
								autoPlacement: true,
								outDelay: 200,
								arrow: true,
								arrowFollowCursor: false
							})}
						>
							<div>
								<div>
									{#if previewAppInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Platinum}
										<RatingPlatinum />
										<div>
											<span style="color: #afd5e0;">Platinum</span>
										</div>
									{:else if previewAppInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Gold}
										<RatingGold />
										<div>
											<span style="color: #d4a74f;">Gold</span>
										</div>
									{:else if previewAppInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Silver}
										<RatingSilver />
										<div>
											<span style="color: silver;">Silver</span>
										</div>
									{:else if previewAppInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Bronze}
										<RatingBronze />
										<div>
											<span style="color: #b1865b;">Bronze</span>
										</div>
									{:else if previewAppInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Stone}
										<RatingCoal />
										<div>
											<span>Coal</span>
										</div>
									{:else if previewAppInfo?.steaminputdb_info?.steaminputdb_rating_total === ControllerSupportRating.Wood}
										<RatingNoSupport style="color: firebrick;" />
										<div>
											<span>No controller support</span>
										</div>
									{:else}
										<RatingUnknown />
										<div>
											<span>Not yet rated</span>
										</div>
									{/if}
								</div>
								<div>
									{#if previewAppInfo?.steaminputdb_info?.controller_support_rating}
										<div>
											{#if previewAppInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Platinum}
												<RatingPlatinum />
												<IcoXbox
													style="width: 1.4em; height: 1.4em; color: #afd5e0;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Gold}
												<RatingGold />
												<IcoXbox
													style="width: 1.4em; height: 1.4em; color: #d4a74f;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Silver}
												<RatingSilver />
												<IcoXbox
													style="width: 1.4em; height: 1.4em; color: silver;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Bronze}
												<RatingBronze />
												<IcoXbox
													style="width: 1.4em; height: 1.4em; color: #b1865b;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Stone}
												<RatingCoal />
												<IcoXbox style="width: 1.4em; height: 1.4em;" />
											{:else if previewAppInfo?.steaminputdb_info?.controller_support_rating === ControllerSupportRating.Wood}
												<RatingNoSupport style="color: firebrick;" />
												<IcoXbox style="width: 1.4em; height: 1.4em;" />
											{:else}
												<RatingUnknown />
												<IcoXbox style="width: 1.4em; height: 1.4em;" />
											{/if}
										</div>
									{/if}
									{#if previewAppInfo?.steaminputdb_info?.mixed_input?.rating}
										<div>
											{#if previewAppInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Platinum}
												<RatingPlatinum />
												<IcoMixedInput
													style="width: 1.4em; height: 1.4em; color: #afd5e0;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Gold}
												<RatingGold />
												<IcoMixedInput
													style="width: 1.4em; height: 1.4em; color: #d4a74f;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Silver}
												<RatingSilver />
												<IcoMixedInput
													style="width: 1.4em; height: 1.4em; color: silver;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Bronze}
												<RatingBronze />
												<IcoMixedInput
													style="width: 1.4em; height: 1.4em; color: #b1865b;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Stone}
												<RatingCoal />
												<IcoMixedInput style="width: 1.4em; height: 1.4em;" />
											{:else if previewAppInfo?.steaminputdb_info?.mixed_input?.rating === ControllerSupportRating.Wood}
												<RatingNoSupport style="color: firebrick;" />
												<IcoMixedInput style="width: 1.4em; height: 1.4em;" />
											{/if}
										</div>
									{/if}
									{#if previewAppInfo?.steaminputdb_info?.steaminputapi_support?.rating}
										<div>
											{#if previewAppInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Platinum}
												<RatingPlatinum />
												<IcoSIAPI
													style="width: 1.4em; height: 1.4em; color: #afd5e0;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Gold}
												<RatingGold />
												<IcoSIAPI
													style="width: 1.4em; height: 1.4em; color: #d4a74f;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Silver}
												<RatingSilver />
												<IcoSIAPI
													style="width: 1.4em; height: 1.4em; color: silver;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Bronze}
												<RatingBronze />
												<IcoSIAPI
													style="width: 1.4em; height: 1.4em; color: #b1865b;"
												/>
											{:else if previewAppInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Stone}
												<RatingCoal />
												<IcoSIAPI style="width: 1.4em; height: 1.4em;" />
											{:else if previewAppInfo?.steaminputdb_info?.steaminputapi_support?.rating === ControllerSupportRating.Wood}
												<RatingNoSupport style="color: firebrick;" />
												<IcoSIAPI style="width: 1.4em; height: 1.4em;" />
											{/if}
										</div>
									{/if}
								</div>
							</div>
						</div>
					</div>
					<div>
						<button type="button" onclick={() => (showUnmerged = !showUnmerged)}>
							{showUnmerged ? 'Show Merged' : 'Show Unmerged'}
						</button>
						<button
							type="button"
							onclick={() => {
								showUnmerged = false;
								editingInfo = true;
							}}
						>
							<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit Merged Info
						</button>
					</div>
				</section>
				<hr style="opacity: 0.25; width: 100%;" />
				<section id="actions">
					<button type="button" popovertarget={`reject-${userReport.id}`}>Reject</button>
					<dialog
						id={`reject-${userReport.id}`}
						popover="auto"
						role="menu"
						bind:this={rejectPopover}
					>
						<div class="card">
							<div style="display: grid;">
								<strong>Are you sure you want to reject this report?</strong>
								<span>
									You should only reject a report if it contains malicous or troll content
								</span>
							</div>
							<form
								method="POST"
								action={`${resolve('/pending-reports')}?/rejectReport`}
								use:enhance={({ formData }) => {
									formData.set('id', userReport.id);
									return async ({ result }) => {
										rejectPopover.hidePopover();
										if (result.type === 'failure' || result.type === 'error') {
											log.error(
												'Failed to reject report',
												'id',
												userReport.id,
												'error',
												result
											);
											toast({
												message: `Failed to reject report${
													result.type === 'failure' && result.data?.message
														? '\n\n' + result.data.message
														: ''
												}`,
												color: 'firebrick'
											});
											return;
										}
										toast({
											message: 'Report rejected',
											color: 'green'
										});
										reportId = undefined;
										await refreshAll();
									};
								}}
							>
								<button type="submit" class="danger" role="menuitem">Yes</button>
							</form>
							<button
								type="button"
								role="menuitem"
								popovertarget={`reject-${userReport.id}`}
								popovertargetaction="hide"
							>
								Cancel
							</button>
						</div>
					</dialog>
					<form
						method="POST"
						action={`${resolve('/pending-reports')}?/approveReport`}
						use:enhance={({ formData, submitter }) => {
							const updatesInfo = submitter !== approveOnlyButton;
							formData.set('id', userReport.id);
							if (updatesInfo) {
								const { approved_user_report_count: _, ...info } =
									mergedAppInfo.steaminputdb_info!;
								formData.set('info', JSON.stringify(info));
							}
							return async ({ result }) => {
								if (result.type === 'failure' || result.type === 'error') {
									log.error(
										'Failed to approve report',
										'id',
										userReport.id,
										'error',
										result
									);
									toast({
										message:
											result.type === 'failure' &&
											typeof result.data?.message === 'string'
												? result.data.message
												: 'Failed to approve report',
										color: 'firebrick'
									});
									return;
								}
								toast({
									message: updatesInfo
										? 'Report approved and controller support info updated'
										: 'Report approved',
									color: 'green'
								});
								reportId = undefined;
								if (updatesInfo) {
									delete infoAppIdMap[userReport.app_id!];
								}
								delete playerInfoMap[userReport.steam_user_id!];
								await refreshAll();
							};
						}}
					>
						<button type="submit" bind:this={approveOnlyButton}> Approve report only </button>
						<button type="submit" disabled={!!updateInfoBlocker}>
							Approve & Update Game Info
						</button>
					</form>
				</section>
				{#if updateInfoBlocker}
					<span id="update-info-blocker" transition:slide={{ duration: 196, easing: cubicOut }}>
						{updateInfoBlocker}
					</span>
				{/if}
			{:else}
				<ControllerSupportEditor
					appInfo={mergedAppInfo}
					showPreviewButton={false}
					suggestedRatings={suggestRatings(ratingMedians, userReport)}
					bind:editControllerSupport={editingInfo}
					onApply={(info) => {
						mergedSIDBInfo = info;
						editingInfo = false;
					}}
				/>
			{/if}
		</div>
	</div>
</Modal>

<style lang="postcss">
.wrapper {
	position: fixed;
	top: 50%;
	left: 50%;
	translate: -50% -50%;
	min-width: 50%;
	max-height: 90%;
	width: 75%;
	overflow: auto;
	@media (orientation: portrait) {
		width: auto;
	}
	& > :first-child {
		display: grid;
		place-items: center;
		gap: 1em;
	}
	& #report {
		width: 100%;
		padding: 1em;
	}
}

button {
	justify-self: end;
	gap: 1ch;
	&:disabled {
		opacity: 0.5;
	}
}

section {
	display: grid;
	place-items: center;
	gap: 1em;
}

#report {
	& > :first-child {
		position: relative;
		display: grid;
		width: 100%;
		place-items: center;
		button {
			position: absolute;
			right: 0;
			top: 0;
		}
	}
}

#merged {
	width: 100%;
	:global(.ctrl-support-help) {
		display: none;
	}
	& > div:first-of-type {
		display: flex;
		flex-flow: row wrap-reverse;
		gap: 1em;
		width: 100%;
		& :global(> :first-child) {
			width: auto;
			flex: 9999999999999;
			min-width: 80%;
			height: stretch;
		}
	}
	& > div:last-child {
		justify-self: end;
		display: flex;
		gap: 1em;
	}
}

.rating-container {
	display: grid;
	place-items: center;
	flex: 1 1 auto;
	& > :first-child {
		height: fit-content;
		display: grid;
		place-items: center;
		& > :first-child {
			display: grid;
			place-items: center;
			min-width: 222px;
			& > :global(svg) {
				color: var(--text-color-dark);
				max-height: 6.66em;
				filter: drop-shadow(1px 2px 2px rgb(0 0 0 / 0.5));
			}
			& span {
				color: var(--text-color-dark);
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
		& > :last-child {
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
}

#head {
	position: relative;
	display: grid;
	width: 100%;
	& button {
		position: absolute;
		right: 0;
		top: 0;
		padding: 0.5em;
		filter: drop-shadow(2px 2px 8px black) drop-shadow(0px 0px 4px black);
		&:hover,
		&:focus {
			color: red;
		}
	}
}

#actions {
	display: flex;
	gap: 1em;
	justify-self: end;
	padding: 1em;
	& > form {
		display: flex;
		gap: 1em;
	}
}

#update-info-blocker {
	justify-self: end;
	padding: 0 1em 1em;
	color: var(--text-muted);
}

dialog {
	position: fixed;
	left: 50%;
	top: 50%;
	transform: translate(-50%, -50%);
	padding: 0;

	outline: 1px solid transparent;
	border: none;
	background: transparent;
	isolation: isolate;
	overflow: visible;

	opacity: 0;
	transition: opacity var(--transition-duration) var(--default-ease) allow-discrete;
	animation: fade-in var(--transition-duration) var(--default-ease) forwards;

	&:popover-open {
		opacity: 1;
	}

	&::backdrop {
		opacity: 0;
		transition: opacity var(--transition-duration) var(--default-ease) allow-discrete;
		animation: fade-in var(--transition-duration) var(--default-ease) forwards;
		background: var(
			--background,
			linear-gradient(
				color-mix(in srgb, transparent, rgb(32, 25, 47) var(--background-opacity, 40%)),
				color-mix(in srgb, transparent, rgb(7, 4, 11) var(--background-opacity, 55%))
			)
		);
	}

	& > :first-child {
		display: grid;
		grid-template-columns: auto min-content;
		row-gap: 1.5em;
		column-gap: 0.5em;
		padding: 1em;
		& > :first-child {
			grid-column: 1 / -1;
		}
	}

	& .danger {
		background-color: firebrick;

		&:hover,
		&:focus-visible {
			background-color: firebrick;
		}
	}
}
</style>
