<script lang="ts">
import Searchbar from '#lib/components/search/searchbar.svelte';
import { enhance } from '$app/forms';
import { cubicInOut } from 'svelte/easing';
import type { HTMLFormAttributes } from 'svelte/elements';
import { fade } from 'svelte/transition';

import BPMSelect from '#lib/components/BPM_Select/BPM_Select.svelte';
import BPMOption from '#lib/components/BPM_Select/BPM_option.svelte';
import { browser } from '$app/env';
import { page } from '$app/state';
import IcoDropdown from '~icons/mdi/chevron-down';

let {
	form = $bindable(),
	// eslint-disable-next-line no-useless-assignment
	appname = $bindable(),
	disabled = false,
	method = 'GET',
	values = $bindable({}),
	submitOnChange = false,
	showTotalCount = true,
	scope,
	enhanceParams,
	...rest
}: {
	form?: HTMLFormElement;
	appname?: string;
	disabled?: boolean;
	method?: string;
	values?: Record<string, unknown>;
	submitOnChange?: boolean;
	showTotalCount?: boolean | number;
	scope: 'user' | 'app';
	enhanceParams?: Parameters<typeof enhance>[1];
} & HTMLFormAttributes = $props();

const showIncludePending = $derived(
	(scope === 'user' && page.data.steamId === page.params.userid) ||
		page.data.userInfo?.steam_input_db_info?.is_admin ||
		page.data.userInfo?.steam_input_db_info?.trusted_mod
);

const changeSubmitHandler = () => {
	if (submitOnChange) {
		form?.requestSubmit();
	}
};
let isSteamBigPicture = $derived(browser ? navigator?.userAgent?.includes('Steam Gamepad') : false);
</script>

{#if method === 'POST' || method === 'post'}
	<form
		bind:this={form}
		class="card glass"
		data-sveltekit-reset="false"
		{...rest}
		use:enhance={enhanceParams}
	>
		{@render formcontents()}
	</form>
{:else}
	<form bind:this={form} class="card glass" data-sveltekit-reset="false" {...rest}>
		{@render formcontents()}
	</form>
{/if}

{#snippet formcontents()}
	<div>
		{#if scope === 'app'}
			<Searchbar
				name="user_name"
				placeholder="User..."
				disabled={disabled}
				bind:value={values.user_name}
				inlineButton={false}
			/>
		{:else}
			<Searchbar
				name="app_name"
				placeholder="Game..."
				disabled={disabled}
				bind:value={values.app_name}
				inlineButton={false}
			/>
		{/if}
		<button type="submit" disabled={disabled}>Search</button>
		{#if isSteamBigPicture}
			<BPMSelect
				bind:value={values['order_by']}
				name="sorting"
				onchange={(v) => {
					values['order_by'] = v;
					changeSubmitHandler();
				}}
				disabled={disabled}
			>
				{#snippet children({ ...rest })}
					<span>Sort by:</span>
					{#if !values['order_by']}
						<span>Date</span>
					{/if}
					<BPMOption value="date" {...rest}>Date</BPMOption>
					{#if scope === 'app'}
						<BPMOption value="user_name" {...rest}>User</BPMOption>
					{:else}
						<BPMOption value="app_name" {...rest}>Game</BPMOption>
					{/if}
					<BPMOption value="rating" {...rest}>Rating</BPMOption>
					<BPMOption value="controller_support_rating" {...rest}
						>Controller support rating</BPMOption
					>
					<BPMOption value="mixed_input_rating" {...rest}>Mixed input rating</BPMOption>
					<BPMOption value="siapi_rating" {...rest}>Steam Input API rating</BPMOption>
					<IcoDropdown />
				{/snippet}
			</BPMSelect>
		{/if}
		<label for="order-by" style={isSteamBigPicture ? 'display: none;' : ''}>
			<span>Sort by:</span>
			<select
				id="order-by"
				name="order_by"
				disabled={disabled}
				bind:value={values['order_by']}
				onchange={changeSubmitHandler}
			>
				<option value="date">Date</option>
				{#if scope === 'app'}
					<option value="user_name">User</option>
				{:else}
					<option value="app_name">Game</option>
				{/if}
				<option value="rating">Rating</option>
				<option value="controller_support_rating">Controller support rating</option>
				<option value="mixed_input_rating">Mixed input rating</option>
				<option value="siapi_rating">Steam Input API rating</option>
			</select>

			<IcoDropdown />
		</label>
	</div>
	{#if typeof showTotalCount === 'number'}
		<dl transition:fade={{ duration: 196, easing: cubicInOut }}>
			<dt>Total matching criteria</dt>
			<dd>{showTotalCount ?? 0}</dd>
		</dl>
	{/if}
	{#if showIncludePending}
		<label for="include-pending">
			<input
				type="checkbox"
				id="include-pending"
				name="state"
				value="all"
				disabled={disabled}
				checked={values['state'] === 'all'}
				onchange={changeSubmitHandler}
			/>
			<span>Include pending</span>
		</label>
	{/if}
{/snippet}

<style lang="postcss">
form {
	display: flex;
	flex-flow: row wrap;
	width: 100%;
	gap: 1em;
	backdrop-filter: blur(12px);

	& > :first-child {
		width: 100%;
		flex-grow: 1;
		gap: 1em;
		width: 100%;
		display: flex;
		flex-flow: row wrap-reverse;
		position: relative;
		margin-bottom: 1em;
		:global(> :first-child) {
			flex-grow: 1;
			max-width: max(52ch, 25dvw);
		}
	}

	label {
		display: flex;
		gap: 0.5em;
		align-items: center;
	}

	:global(.bpm-select) {
		margin-left: auto;
		font-size: 1.2em;
	}
	label[for='order-by'] {
		margin-left: auto;
		display: grid;
		grid-template-columns: auto auto;
		gap: 0.5em;
		align-items: center;
		font-size: 1.2em;
		position: relative;
		isolation: isolate;
		border: 1px solid color-mix(in srgb, var(--text-color), transparent 90%);
		padding: 0.5em 1em;
		box-shadow: 0 1px 4px 0 rgb(0 0 0 / 0.25);
		border-radius: 100vw;
		transition: all var(--transition-duration) var(--default-ease);

		& :global([disabled]) {
			opacity: 0.5;
		}

		&:has([disabled]) {
			opacity: 0.5;
		}

		&:hover,
		&:focus-within {
			outline: 0.1em solid var(--color-primary);
			box-shadow: 0 0 1.3em -0.4em var(--color-primary);
		}

		& > :first-child {
			white-space: nowrap;
		}
		:global(> :last-child) {
			content: '';
			color: var(--text-color);
			position: absolute;
			z-index: 1;
			height: 100%;
			width: 1.4em;
			top: 50%;
			translate: 0 -50%;
			right: 0.5em;
			background-size: contain;
			pointer-events: none;
		}
	}

	label[for='include-pending'] {
		margin-left: auto;
		font-size: 1.1em;

		& input {
			min-width: 1.4em;
			min-height: 1.4em;
		}

		&:has([disabled]) {
			opacity: 0.5;
		}
	}
}

select {
	font-style: inherit;
	background: transparent;
	border: 1px solid transparent;
	outline: none;
	color: var(--text-color);
	cursor: pointer;
	appearance: none;
	padding-right: 2em;
	position: relative;
	width: 100%;

	& option {
		color: var(--text-color);
		background: var(--card-color);
	}
}

button:not(.plain) {
	color: var(--text-color-dark);
	font-weight: bold;
	background:
		linear-gradient(
			215deg,
			color-mix(in srgb, var(--card-color), transparent 75%) 0%,
			color-mix(in srgb, var(--card-color), transparent 90%) 70%
		),
		var(--bg-noise-transparent);
	background-color: color-mix(in srgb, var(--color-primary), transparent 20%);

	&[disabled] {
		opacity: 0.5;
	}

	&:hover,
	&:focus-visible {
		color: var(--text-color-dark) !important;
		background-color: color-mix(in srgb, var(--color-primary), rgb(128 128 255 / 0.8) 50%);
	}
}

dl {
	display: flex;
	gap: 0.5em;
	align-items: center;
	font-size: 1.2em;
	color: var(--text-color);
	& dt {
		font-weight: bold;
	}
	& dd {
		opacity: 0.8;
	}
}
</style>
