<script lang="ts">
import type { components } from '#lib/api/openapi';
import { ControllerSupportRating, type ControllerSupportRatingValue } from '#lib/api/steaminputdbEnums.js';
import IcoMixedInput from '#lib/assets/mixedinput.svg?component';
import RatingBronze from '#lib/assets/ratings/RatingBronze.svg?component';
import RatingCoal from '#lib/assets/ratings/RatingCoal.svg?component';
import RatingGold from '#lib/assets/ratings/RatingGold.svg?component';
import RatingNoSupport from '#lib/assets/ratings/RatingNoSupport.svg?component';
import RatingPlatinum from '#lib/assets/ratings/RatingPlatinum.svg?component';
import RatingSilver from '#lib/assets/ratings/RatingSilver.svg?component';
import RatingUnknown from '#lib/assets/ratings/RatingUnknown.svg?component';
import IcoSIAPI from '#lib/assets/steam_controller_type_svgs/siapi.svg?component';
import IcoXbox from '#lib/assets/steam_controller_type_svgs/xbox.svg?component';
import IconSteam from '~icons/mdi/steam';
import CapsuleBar from './CapsuleBar.svelte';
import CapsuleCard from './CapsuleCard.svelte';

const { games }: { games: components['schemas']['AppItem'][] } = $props();
</script>

{#snippet medal(rating?: ControllerSupportRatingValue)}
	{#if rating === ControllerSupportRating.Platinum}
		<RatingPlatinum />
	{:else if rating === ControllerSupportRating.Gold}
		<RatingGold />
	{:else if rating === ControllerSupportRating.Silver}
		<RatingSilver />
	{:else if rating === ControllerSupportRating.Bronze}
		<RatingBronze />
	{:else if rating === ControllerSupportRating.Stone}
		<RatingCoal />
	{:else if rating === ControllerSupportRating.Wood}
		<RatingNoSupport style="color: firebrick;" />
	{:else}
		<RatingUnknown />
	{/if}
{/snippet}

{#snippet tierName(rating?: ControllerSupportRatingValue)}
	{#if rating === ControllerSupportRating.Platinum}
		<span style="color: #afd5e0;">Platinum</span>
	{:else if rating === ControllerSupportRating.Gold}
		<span style="color: #d4a74f;">Gold</span>
	{:else if rating === ControllerSupportRating.Silver}
		<span style="color: silver;">Silver</span>
	{:else if rating === ControllerSupportRating.Bronze}
		<span style="color: #b1865b;">Bronze</span>
	{:else if rating === ControllerSupportRating.Stone}
		<span>Coal</span>
	{:else if rating === ControllerSupportRating.Wood}
		<span>No controller support</span>
	{:else}
		<span>Not yet rated</span>
	{/if}
{/snippet}

<CapsuleBar>
	{#each games as game (game.app_id)}
		{@const controllerRating = game.steaminputdb_info?.controller_support_rating}
		{@const mixedInputRating = game.steaminputdb_info?.mixed_input?.rating}
		{@const siapiRating = game.steaminputdb_info?.steaminputapi_support?.rating}
		<CapsuleCard path={`/app/${game.app_id}`} assets={game.assets}>
			<i>
				<IconSteam style="width: 1.2em; height: 1.2em;" />
				{game.name}
			</i>
			<div>
				<div class="rating">
					<div class="total">
						{@render medal(game.steaminputdb_info?.steaminputdb_rating_total)}
						{@render tierName(game.steaminputdb_info?.steaminputdb_rating_total)}
					</div>
					{#if controllerRating || mixedInputRating || siapiRating}
						<div class="categories">
							{#if controllerRating}
								<div>
									{@render medal(controllerRating)}
									<IcoXbox />
								</div>
							{/if}
							{#if mixedInputRating}
								<div>
									{@render medal(mixedInputRating)}
									<IcoMixedInput />
								</div>
							{/if}
							{#if siapiRating}
								<div>
									{@render medal(siapiRating)}
									<IcoSIAPI />
								</div>
							{/if}
						</div>
					{/if}
				</div>
			</div>
		</CapsuleCard>
	{/each}
</CapsuleBar>

<style lang="postcss">
.rating {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 1em;
	font-size: 0.65em;
	filter: drop-shadow(4px 4px 8px rgb(0 0 0 / 0.7));
}

.total,
.categories > div {
	display: grid;
	place-items: center;

	& > :global(*) {
		grid-row: 1;
		grid-column: 1;
	}
}

.total {
	& > :global(svg) {
		width: 6.66em;
		height: 6.66em;
		filter: drop-shadow(1px 2px 2px rgb(0 0 0 / 0.5));
	}
	& > :global(span) {
		font-size: 1.6em;
		font-weight: bold;
		text-align: center;
		filter: drop-shadow(2px 2px 0px black) drop-shadow(-1px -1px 0px black) drop-shadow(2px 0 1px black)
			drop-shadow(0 2px 1px black);
	}
}

.categories {
	display: flex;
	gap: 1ch;

	& > div > :global(svg:first-of-type) {
		width: 2.4em;
		height: 2.4em;
		filter: drop-shadow(1px 2px 2px rgb(0 0 0 / 0.5));
	}
	& > div > :global(svg:last-of-type) {
		width: 1.4em;
		height: 1.4em;
		filter: drop-shadow(2px 2px 0px rgb(0 0 0 / 0.5)) drop-shadow(-1px -1px 0px black)
			drop-shadow(1px 0 1px black) drop-shadow(0 1px 1px black);
	}
}
</style>
