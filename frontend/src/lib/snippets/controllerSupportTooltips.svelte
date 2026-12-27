<script lang="ts" module>
export {
	siSetByDev,
	siapiActionSets,
	siapiIngamePrompts,
	siapiPrompts,
	siapiTextPrompts,
	steamInputGameActionsTab,
	steamInputGameNoActionsTab,
	steamInputXinputActions
};
</script>

{#snippet steamInputGameActionsTab()}
	<div class="tooltip-screenshot">
		<p>
			Games that use the <em>Steam Input API</em> tell Steam their actions
			<br />
			The layout then lists the game's actions and you bind buttons to them
		</p>
		<enhanced:img src="#lib/assets/controller-support-tooltips/siapi-actions.png" />
	</div>
{/snippet}
{#snippet steamInputXinputActions()}
	<div class="tooltip-screenshot">
		<p>The actions are named after gamepad buttons instead of what they do in game</p>
		<enhanced:img src="#lib/assets/controller-support-tooltips/siapi-xinput-actions.png" />
	</div>
{/snippet}
{#snippet steamInputGameNoActionsTab()}
	<div class="tooltip-screenshot">
		<p>Games SIAPI Game action only ever list gamepad / mouse / keyboard tabs</p>
		<enhanced:img src="#lib/assets/controller-support-tooltips/no-siapi-actions.png" />
	</div>
{/snippet}
{#snippet siapiPrompts()}
	<div class="tooltip-screenshot">
		<p>
			The game asks Steam for the glyph image and uses Steam's artwork, <em>
				the same button icons as in Big Picture Mode.
			</em>
			<br />
			Prompts match your controller and follow your Steam bindings.
		</p>
		<enhanced:img src="#lib/assets/controller-support-tooltips/Prey2017-SIAPI-SteamInputPrompts.png" />
	</div>
{/snippet}
{#snippet siapiIngamePrompts()}
	<div class="tooltip-screenshot">
		<p>
			The game asks Steam which button is bound but draws its own artwork.
			<br />
			Prompts match your controller and follow your Steam bindings, in the game's art style
		</p>
		<enhanced:img src="#lib/assets/controller-support-tooltips/Prey2017-SIAPI-InGameButtonPrompts.png" />
	</div>
{/snippet}
{#snippet siapiTextPrompts()}
	<div class="tooltip-screenshot">
		<p>
			The game asks Steam for the button name and shows it as text ("A Button", "Right Trigger") instead
			of an image.
		</p>
	</div>
{/snippet}
{#snippet siapiActionSets()}
	<div class="tooltip-screenshot">
		<p>
			Steam Input API games can define their own action sets, for example "On Foot", "In Ship", "Menu",
			and switch between them on their own
		</p>
		<enhanced:img src="#lib/assets/controller-support-tooltips/siapi-actionsets.png" />
	</div>
{/snippet}
{#snippet siSetByDev()}
	<div class="tooltip-screenshot">
		<p>
			Developers can turn Steam Input on for a controller type. Steam then shows "Set by developer" for
			it
		</p>
		<enhanced:img src="#lib/assets/controller-support-tooltips/si-set-by-dev.png" />
	</div>
{/snippet}
