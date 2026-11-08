<script lang="ts">
import type { ResponseData, ResponseVariantByKey } from '#lib/api/client';
import type { components } from '#lib/api/openapi.js';
import {
	ControllerSupportRating,
	MixedInputSupportType,
	SteamInputAPISupportType,
	SteamInputCameraSupport,
	SteamInputType,
	type ControllerSupportRatingValue
} from '#lib/api/steaminputdbEnums';
import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import Markdown from '#lib/components/markdown/markdown.svelte';
import { toast } from '#lib/toaster/toaster.svelte';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IconMdiClipboardCheck from '~icons/mdi/clipboard-check-outline';
import IcoEye from '~icons/mdi/eye';
import IcoPencil from '~icons/mdi/pencil';
import IcoPlus from '~icons/mdi/plus';
import IcoTrash from '~icons/mdi/trash-can-outline';
import { getModHostNameNice, getModUrlName } from '../../modsUrlNames';

import ControllerSupportBronze from '#lib/components/ratings/controller_support/Bronze.svx';
import ControllerSupportGold from '#lib/components/ratings/controller_support/Gold.svx';
import ControllerSupportPlatinum from '#lib/components/ratings/controller_support/Platinum.svx';
import ControllerSupportSilver from '#lib/components/ratings/controller_support/Silver.svx';
import ControllerSupportStone from '#lib/components/ratings/controller_support/Stone.svx';
import MixedInputBronze from '#lib/components/ratings/mixed_input/Bronze.svx';
import MixedInputGold from '#lib/components/ratings/mixed_input/Gold.svx';
import MixedInputPlatinum from '#lib/components/ratings/mixed_input/Platinum.svx';
import MixedInputSilver from '#lib/components/ratings/mixed_input/Silver.svx';
import MixedInputStone from '#lib/components/ratings/mixed_input/Stone.svx';
import SIAPIBronze from '#lib/components/ratings/steaminputapi/Bronze.svx';
import SIAPIGold from '#lib/components/ratings/steaminputapi/Gold.svx';
import SIAPIPlatinum from '#lib/components/ratings/steaminputapi/Platinum.svx';
import SIAPISilver from '#lib/components/ratings/steaminputapi/Silver.svx';
import SIAPIStone from '#lib/components/ratings/steaminputapi/Stone.svx';
import UserReport from '#lib/components/report/UserReport.svelte';
import IcoRating from '~icons/mdi/star-half-full';

let {
	// eslint-disable-next-line @typescript-eslint/no-unused-vars
	appInfo,

	userReport = $bindable(),

	canContinue = $bindable()
}: {
	appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
	userReport: components['schemas']['CreateUserReport'];
	canContinue: boolean;
} = $props();

let currentStep = $state('mods');
let notesPreview = $state(false);

userReport.rating.controller_support_rating = undefined;
userReport.rating.steaminputdb_rating_total = 0;
if (userReport.mixed_input) {
	userReport.mixed_input.rating = undefined;
}
if (userReport.steaminputapi_support) {
	userReport.steaminputapi_support.rating = undefined;
}

// const allowedTotalRatings = $derived.by((): ControllerSupportRatingValue[] => {
// 	return [
// 		ControllerSupportRating.Platinum,
// 		ControllerSupportRating.Gold,
// 		ControllerSupportRating.Silver,
// 		ControllerSupportRating.Bronze,
// 		ControllerSupportRating.Stone,
// 		ControllerSupportRating.Wood
// 	];
// });

const controllerSupportCurve = [6.44, 6.44, 4.65, 2.98, 2, 1.61, 1.28];
const mixedInputCurve = [0.48, 0.48, 4.33, 7.62, 7.45, 4.12, /*0.37*/ 4.12];
const siapiCurve = [3.19, 3.19, 6.16, 8.64, 8.5, 6.46, 4.2];

let combinedRating: ControllerSupportRatingValue = $derived.by(() => {
	let controllerSupportWeight = 2;
	let mixedInputWeight = 1;
	let siapiWeight = 1;

	controllerSupportWeight *= controllerSupportCurve[userReport.rating.controller_support_rating || 0] ?? 1;
	mixedInputWeight *= mixedInputCurve[userReport.mixed_input?.rating || 0] ?? 1;
	siapiWeight *= siapiCurve[userReport.steaminputapi_support?.rating || 0] ?? 1;

	if (userReport.mixed_input?.type === undefined) {
		mixedInputWeight = 0;
	}

	if (
		userReport.steaminputapi_support?.type === undefined ||
		userReport.steaminputapi_support?.type === SteamInputType.None ||
		userReport.steaminputapi_support?.rating == 1
	) {
		siapiWeight = 0;
	}
	// FUCK PRETTIER!
	/* eslint-disable prettier/prettier */
	return Math.round(
		(
            (userReport.rating.controller_support_rating || 0) * controllerSupportWeight +
			(userReport.mixed_input?.rating || 0) * mixedInputWeight +
			(userReport.steaminputapi_support?.rating || 0) * siapiWeight
        ) / (
            controllerSupportWeight + mixedInputWeight + siapiWeight
        )
	) as ControllerSupportRatingValue;
    /* eslint-enable prettier/prettier  */
});

$effect(() => {
	if (userReport.rating.steaminputdb_rating_total === combinedRating) {
		return;
	}
	userReport.rating.steaminputdb_rating_total = combinedRating;
});

$effect(() => {
	const meh = combinedRating > 0;
	if (canContinue !== meh) {
		canContinue = meh;
	}
});

const allowedControllerSupportRatings = $derived.by((): ControllerSupportRatingValue[] => {
	return [
		ControllerSupportRating.Platinum,
		ControllerSupportRating.Gold,
		ControllerSupportRating.Silver,
		ControllerSupportRating.Bronze,
		ControllerSupportRating.Stone,
		ControllerSupportRating.Wood
	];
});

const allowedMixedInputRatings = $derived.by((): ControllerSupportRatingValue[] => {
	if (userReport.mixed_input?.type === undefined) {
		return [];
	}

	if (userReport.mixed_input?.type === MixedInputSupportType.Unsupported) {
		return [ControllerSupportRating.Stone, ControllerSupportRating.Wood];
	}
	if (userReport.mixed_input?.type === MixedInputSupportType.Partial) {
		return [ControllerSupportRating.Bronze, ControllerSupportRating.Stone];
	}
	if (userReport.mixed_input?.type === MixedInputSupportType.WithMod) {
		return [
			ControllerSupportRating.Silver,
			ControllerSupportRating.Bronze,
			ControllerSupportRating.Stone,
			ControllerSupportRating.Wood
		];
	}
	if (userReport.mixed_input?.type === MixedInputSupportType.Supported) {
		return [
			ControllerSupportRating.Platinum,
			ControllerSupportRating.Gold,
			ControllerSupportRating.Silver,
			ControllerSupportRating.Bronze
		];
	}

	return [
		ControllerSupportRating.Platinum,
		ControllerSupportRating.Gold,
		ControllerSupportRating.Silver,
		ControllerSupportRating.Bronze,
		ControllerSupportRating.Stone,
		ControllerSupportRating.Wood
	];
});

const allowedSIAPIRatings = $derived.by((): ControllerSupportRatingValue[] => {
	if (userReport.steaminputapi_support?.type === undefined) {
		return [];
	}

	if (userReport.steaminputapi_support?.type === SteamInputType.None) {
		return [];
	}

	const siapi = userReport.steaminputapi_support;
	if (siapi.type === SteamInputType.NativeAPI || siapi.type === SteamInputType.Required) {
		const goodTagsSelectedCount =
			siapi.tags?.filter(
				(t) =>
					t.selected === true &&
					(t.tag === SteamInputAPISupportType.ActionSets ||
						t.tag === SteamInputAPISupportType.InGameActions)
			).length || 0;
		if (siapi.camera_support_type === SteamInputCameraSupport.Full) {
			if (goodTagsSelectedCount >= 2) {
				return [
					ControllerSupportRating.Platinum,
					ControllerSupportRating.Gold,
					ControllerSupportRating.Stone
				];
			}
			return [
				ControllerSupportRating.Gold,
				ControllerSupportRating.Silver,
				ControllerSupportRating.Bronze,
				ControllerSupportRating.Stone
			];
		}
		if (goodTagsSelectedCount == 1) {
			return [
				ControllerSupportRating.Gold,
				ControllerSupportRating.Silver,
				ControllerSupportRating.Bronze,
				ControllerSupportRating.Stone
			];
		}
		return [
			ControllerSupportRating.Silver,
			ControllerSupportRating.Bronze,
			ControllerSupportRating.Stone
		];
	}

	return [ControllerSupportRating.Silver, ControllerSupportRating.Bronze, ControllerSupportRating.Stone];
});

canContinue = false; // TODO:
</script>

<section id="review" class="card glass" transition:slide|global={{ duration: 196, easing: cubicInOut }}>
	<h3>
		<IcoRating style="width: 1.6em; height: 1.6em;" /> <span>Rating</span>
	</h3>
	<div>
		<h4>How would you rate controller support for each of these categories?</h4>
		<ul class="muted">
			<li>Based on your answers the options of selectable tiers may vary</li>
			<li>
				The requirements for the tiers are <strong>not hard</strong>, but chosen as general guidance
			</li>
			<li>Final ratings are based on the requirements combined with general user ratings</li>
			<li>
				A team of curating moderators can knock a game up or down a tier if required
				<br />
				This will <strong>not</strong> affect <strong>your</strong> ratings of your report
			</li>
		</ul>
	</div>
	<div class="rating-container" onfocusin={() => (currentStep = 'rating-controller-support')}>
		<h4
			id="rating-controller-support"
			class={currentStep === 'rating-controller-support' ? 'active-header' : ''}
		>
			How would you rate the controller support of the game?
		</h4>
		<fieldset class="rating-select">
			{#each allowedControllerSupportRatings as rating (rating)}
				<label for={`rating-controller-support-${rating}`}>
					<input
						type="radio"
						id={`rating-controller-support-${rating}`}
						name="rating-controller-support"
						value={rating}
						bind:group={userReport.rating.controller_support_rating}
					/>
					{#if rating === ControllerSupportRating.Platinum}
						<RatingPlatinum />
						<div>
							<strong style="color: #afd5e0; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
								>Platinum</strong
							>
							<div class="muted rating-description"><ControllerSupportPlatinum /></div>
						</div>
					{:else if rating === ControllerSupportRating.Gold}
						<RatingGold />
						<div>
							<strong style="color: #dab062; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
								>Gold</strong
							>
							<div class="muted rating-description"><ControllerSupportGold /></div>
						</div>
					{:else if rating === ControllerSupportRating.Silver}
						<RatingSilver />
						<div>
							<strong style="color: silver; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
								>Silver</strong
							>
							<div class="muted rating-description"><ControllerSupportSilver /></div>
						</div>
					{:else if rating === ControllerSupportRating.Bronze}
						<RatingBronze />
						<div>
							<strong style="color: #9e7754; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
								>Bronze</strong
							>
							<div class="muted rating-description"><ControllerSupportBronze /></div>
						</div>
					{:else if rating === ControllerSupportRating.Stone}
						<RatingCoal />
						<div>
							<strong>Coal</strong>
							<div class="muted rating-description"><ControllerSupportStone /></div>
						</div>
					{:else if rating === ControllerSupportRating.Wood}
						<RatingNoSupport style="color: firebrick;" />
						<div>
							<strong>No controller support</strong>
						</div>
					{/if}
				</label>
			{/each}
		</fieldset>
	</div>
	{#if allowedMixedInputRatings.length}
		<div class="rating-container" onfocusin={() => (currentStep = 'rating-mixed-input')}>
			<h4 id="rating-mixed-input" class={currentStep === 'rating-mixed-input' ? 'active-header' : ''}>
				How would you rate the Mixed Input support?
			</h4>
			<span class="muted">(Without using any mods)</span>
			<fieldset class="rating-select">
				{#each allowedMixedInputRatings as rating (rating)}
					<label for={`rating-mixed-input-${rating}`}>
						<input
							type="radio"
							id={`rating-mixed-input-${rating}`}
							name="rating-mixed-input"
							value={rating}
							bind:group={userReport.mixed_input!.rating}
						/>
						{#if rating === ControllerSupportRating.Platinum}
							<RatingPlatinum />
							<div>
								<strong
									style="color: #afd5e0; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Platinum</strong
								>
								<div class="muted rating-description"><MixedInputPlatinum /></div>
							</div>
						{:else if rating === ControllerSupportRating.Gold}
							<RatingGold />
							<div>
								<strong
									style="color: #dab062; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Gold</strong
								>
								<div class="muted rating-description"><MixedInputGold /></div>
							</div>
						{:else if rating === ControllerSupportRating.Silver}
							<RatingSilver />
							<div>
								<strong
									style="color: silver; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Silver</strong
								>
								<div class="muted rating-description"><MixedInputSilver /></div>
							</div>
						{:else if rating === ControllerSupportRating.Bronze}
							<RatingBronze />
							<div>
								<strong
									style="color: #9e7754; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Bronze</strong
								>
								<div class="muted rating-description"><MixedInputBronze /></div>
							</div>
						{:else if rating === ControllerSupportRating.Stone}
							<RatingCoal />
							<div>
								<strong>Coal</strong>
								<div class="muted rating-description"><MixedInputStone /></div>
							</div>
						{:else if rating === ControllerSupportRating.Wood}
							<RatingNoSupport style="color: firebrick;" />
							<div>
								<strong>No support</strong>
							</div>
						{/if}
					</label>
				{/each}
			</fieldset>
		</div>
	{/if}
	{#if allowedSIAPIRatings.length}
		<div class="rating-container" onfocusin={() => (currentStep = 'rating-siapi')}>
			<h4 id="rating-siapi" class={currentStep === 'rating-siapi' ? 'active-header' : ''}>
				How would you rate the Steam Input API support?
			</h4>
			<fieldset class="rating-select">
				{#each allowedSIAPIRatings as rating (rating)}
					<label for={`rating-siapi-${rating}`}>
						<input
							type="radio"
							id={`rating-siapi-${rating}`}
							name="rating-siapi"
							value={rating}
							bind:group={userReport.steaminputapi_support!.rating}
						/>
						{#if rating === ControllerSupportRating.Platinum}
							<RatingPlatinum />
							<div>
								<strong
									style="color: #afd5e0; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Platinum</strong
								>
								<div class="muted rating-description"><SIAPIPlatinum /></div>
							</div>
						{:else if rating === ControllerSupportRating.Gold}
							<RatingGold />
							<div>
								<strong
									style="color: #dab062; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Gold</strong
								>
								<div class="muted rating-description"><SIAPIGold /></div>
							</div>
						{:else if rating === ControllerSupportRating.Silver}
							<RatingSilver />
							<div>
								<strong
									style="color: silver; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Silver</strong
								>
								<div class="muted rating-description"><SIAPISilver /></div>
							</div>
						{:else if rating === ControllerSupportRating.Bronze}
							<RatingBronze />
							<div>
								<strong
									style="color: #9e7754; filter: drop-shadow(1px 2px 1px rgb(0 0 0 / 0.67))"
									>Bronze</strong
								>
								<div class="muted rating-description"><SIAPIBronze /></div>
							</div>
						{:else if rating === ControllerSupportRating.Stone}
							<RatingCoal />
							<div>
								<strong>Coal</strong>
								<div class="muted rating-description"><SIAPIStone /></div>
							</div>
						{:else if rating === ControllerSupportRating.Wood}
							<RatingNoSupport style="color: firebrick;" />
							<div>
								<strong>No support</strong>
							</div>
						{/if}
					</label>
				{/each}
			</fieldset>
		</div>
	{/if}

	<h3>
		<IconMdiClipboardCheck style="width: 1.6em; height: 1.6em;" /> <span>Additonal Info</span>
	</h3>
	<div class="mod-link-list" onfocusin={() => (currentStep = 'mods')}>
		<h4 id="mods" class={currentStep === 'mods' ? 'active-header' : ''}>Controller support mods</h4>
		<span class="muted">(Optional) Any game specific mods that improve controller support</span>
		<ul>
			{#each userReport.controller_support_mods! as mod, idx (idx)}
				<li class="row">
					<!-- eslint-disable-next-line -->
					<a href={mod.url} target="_blank" rel="noopener noreferrer">
						{mod.name ? `${mod.name} (${getModHostNameNice(mod.url)})` : getModUrlName(mod.url)}
					</a>
					<button
						type="button"
						style="padding: 0.75em;"
						onclick={() => {
							userReport.controller_support_mods!.splice(idx, 1);
						}}
					>
						<IcoTrash style="width: 1.2em; height: 1.2em;" />
					</button>
				</li>
			{/each}
		</ul>
		<div class="row">
			<div>
				<input
					type="url"
					placeholder="https://..."
					onkeydown={(e) => {
						if (e.key !== 'Enter') {
							return;
						}
						e.preventDefault();
						(e.currentTarget.parentElement!.nextElementSibling as HTMLButtonElement).click();
					}}
				/>
				<input
					type="text"
					placeholder="Name (Optional)"
					onkeydown={(e) => {
						if (e.key !== 'Enter') {
							return;
						}
						e.preventDefault();
						(e.currentTarget.parentElement!.nextElementSibling as HTMLButtonElement).click();
					}}
				/>
			</div>
			<button
				type="button"
				style="padding: 0.75em;"
				onclick={(e) => {
					const urlInput = e.currentTarget.previousElementSibling?.firstChild as HTMLInputElement;
					const nameInput = e.currentTarget.previousElementSibling?.lastChild as HTMLInputElement;
					const url = urlInput.value.trim();
					try {
						const parsed = new URL(url);
						const hasHost = !!parsed.host;
						const hasTLD = !!parsed.hostname.split('.').pop();
						if (!hasHost || !hasTLD) {
							throw new Error('Invalid URL');
						}
					} catch (_) {
						toast({
							message: 'Invalid URL',
							color: 'firebrick',
							duration: 5000
						});
						return;
					}
					userReport.controller_support_mods!.push({
						url,
						name: nameInput.value.trim()
					});
					urlInput.value = '';
					nameInput.value = '';
				}}
			>
				<IcoPlus style="width: 1.2em; height: 1.2em;" />
			</button>
		</div>
	</div>
	<div class="notes-container" onfocusin={() => (currentStep = 'notes')}>
		<h4 id="notes" class={currentStep === 'notes' ? 'active-header' : ''}>Additional Info</h4>
		<span class="muted">(Optional) Anything else about this game's controller support</span>
		<div class="row muted">
			<span>Markdown is supported!</span>
			<a href="https://www.markdownguide.org/cheat-sheet/" target="_blank" rel="noopener noreferrer"
				>Markdown Cheat Sheet</a
			>
		</div>
		<div class="notes">
			{#if !notesPreview}
				<textarea
					placeholder="Extra information..."
					style="width: 0; min-width: 100%; resize: vertical;"
					bind:value={userReport.general_notes}></textarea>
				<button type="button" onclick={() => (notesPreview = true)}>
					<IcoEye style="width: 1.2em; height: 1.2em; " />Preview
				</button>
			{:else}
				<div class="mdcontainer" style="padding: 0 1em;">
					{#if !userReport.general_notes}
						<span class="muted"> Nothing entered...</span>
					{:else}
						<Markdown content={userReport.general_notes ?? ''} />
					{/if}
				</div>
				<button type="button" onclick={() => (notesPreview = false)}>
					<IcoPencil style="width: 1.2em; height: 1.2em; " />Edit
				</button>
			{/if}
		</div>
	</div>

	<h3>
		<IcoEye style="width: 1.6em; height: 1.6em;" /> <span>Preview</span>
	</h3>

	<div class="preview-container">
		<UserReport userReport={userReport} />
	</div>
</section>

<style lang="postcss">
.rating-container {
	display: grid;
	gap: 0.5em;
	width: 100%;
	padding: 1em;
}

.rating-select {
	display: grid;
	gap: 1em;
	padding: 1em 2.5em;

	& label {
		display: grid;
		grid-template-columns: auto auto 1fr;
		align-items: center;
		column-gap: 1ch;
		row-gap: 0.25em;

		& > div {
			display: contents;
		}

		& ul {
			grid-column: 2 / -1;
			margin: 0;
			padding-left: 1em;
		}

		& .rating-description {
			grid-column: 2 / -1;
		}
	}

	& :global(svg) {
		width: 1.4em;
		height: 1.4em;
	}
}

.row {
	display: inline-flex;
	align-items: center;
	width: 100%;
	flex-flow: row wrap;
	gap: 1ch;
}

.mod-link-list {
	display: grid;
	gap: 0.5em;
	width: 100%;
	padding: 1em;

	& a {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	& li {
		justify-content: space-between;
	}

	& .row > div {
		display: grid;
		gap: 0.5em;
		flex: 1;
		min-width: 0;
	}
}

.notes {
	button {
		margin-top: 0.5em;
	}
}

.preview-container {
	padding: 1em 0;
}
</style>
