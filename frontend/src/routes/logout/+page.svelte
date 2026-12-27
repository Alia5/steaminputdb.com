<script lang="ts">
import { toast } from '#lib/toaster/toaster.svelte';
import { enhance } from '$app/forms';
import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { page } from '$app/state';
import { cubicInOut } from 'svelte/easing';
import { slide } from 'svelte/transition';
import IcoChevronDown from '~icons/mdi/chevron-down';
import IcoChevronUp from '~icons/mdi/chevron-up';

let values: Record<string, unknown> = $state({});

$effect(() => {
	if (!values['delete-data']) {
		values['include-reports'] = false;
	}
});

let showDeleteOptions = $state(false);
</script>

<svelte:head>
	<title>SteamInputDB - Logout</title>
	<meta property="og:title" content="SteamInputDB - Logout" />
	<meta name="description" content="Log out of SteamInputDB and optionally delete your data" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content="SteamInputDB - Logout" />
</svelte:head>

<main>
	<div>
		<h2>Do you want to log out?</h2>
		<form
			method="POST"
			action="?/logout"
			use:enhance={() => {
				return async ({ result }) => {
					if (result.type !== 'success') {
						toast({
							message: 'Failed to log out',
							color: 'firebrick'
						});
					} else {
						window.scrollTo(0, 0);
						toast({
							message: 'Successfully logged out',
							color: 'green'
						});
						goto(resolve('/'));
					}
				};
			}}
		>
			<div>
				<button type="submit">Logout</button>
			</div>
			<button
				type="button"
				class="plain filter"
				onclick={() => {
					showDeleteOptions = !showDeleteOptions;
				}}
			>
				Delete my data
				{#if showDeleteOptions}
					<IcoChevronUp style="width: 1.8em; height: 1.8em;" />
				{:else}
					<IcoChevronDown style="width: 1.8em; height: 1.8em;" />
				{/if}
			</button>
			{#if showDeleteOptions}
				<div transition:slide={{ duration: 196, easing: cubicInOut }}>
					<label for="delete-data">
						<input
							type="checkbox"
							id="delete-data"
							name="delete-data"
							value={true}
							bind:checked={values['delete-data'] as boolean}
						/>
						<span>Delete my data</span>
					</label>
					<p>
						This will permanently remove the account data we have stored about you
						<br />
						Your reports will not be deleted, but will instead be disassociated from your account
						<br />
						If you decide to come back, re-linking your previous reports is
						<strong>not</strong> possible
					</p>
					<p>You can include deleting your reports using the checkbox below</p>
					<p>
						Your Steam Input layouts are relayed directly from Steam's <em>(public)</em> API and
						<strong> will stay on this site </strong>
						<br />
						SteamInputDB cannot influence visibility of items provided by a third-party service (Steam).
					</p>
				</div>
				<div transition:slide={{ duration: 196, easing: cubicInOut }}>
					<label for="include-reports">
						<input
							type="checkbox"
							id="include-reports"
							name="include-reports"
							disabled={!values['delete-data'] as boolean}
							value={true}
							bind:checked={values['include-reports'] as boolean}
						/>
						<span>Also delete my reports</span>
					</label>
					<p>This will permanently delete all of your reports too</p>
					<p>
						You can delete individual reports <a
							href={resolve('/user/[userid]', {
								userid: page.data.userInfo?.steamid || '0'
							})}
						>
							on your profile page
						</a>
					</p>
				</div>
			{/if}
		</form>
		<div></div>
	</div>
</main>

<style lang="postcss">
main {
	padding: 2em;
	display: grid;
	place-items: center;
	width: 100%;
	height: 100%;
	& > div {
		display: grid;
		place-self: center;
		gap: 1em;
		place-items: center;
		min-width: 50%;
		--max-width: 1440px;
		max-width: min(100%, var(--max-width));
		isolation: isolate;
		width: 100%;
	}
}

p {
	white-space: normal;
	margin-left: 2.1em;
}

form {
	display: grid;
	gap: 1em;
	width: 100%;
	--max-width: 720px;
	max-width: min(100%, var(--max-width));
	& > div {
		display: grid;
		gap: 0.5em;
	}
}

label {
	display: flex;
	gap: 0.5em;
	align-items: center;
	font-size: 1.1em;

	& input {
		min-width: 1.4em;
		min-height: 1.4em;
	}

	&:has([disabled]) {
		opacity: 0.5;
	}
}

button {
	font-size: 1.2em;
	padding: 0.5em 1.25em;

	&:is(.filter) {
		width: fit-content;
		justify-content: center;
		align-items: center;
		font-size: 1em;
		padding: 0.5em 1.5em;
		margin-left: auto;
		&::before {
			content: '';
			position: absolute;
			inset: 0;
			border-radius: inherit;
			border: 1px solid transparent;
			background: var(--card-border-pseudo-gradient) border-box;
			mask:
				linear-gradient(black, black) border-box,
				linear-gradient(black, black) padding-box;
			mask-composite: subtract;
		}
	}
}
</style>
