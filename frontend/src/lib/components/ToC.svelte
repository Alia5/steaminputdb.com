<script lang="ts">
import { onMount } from 'svelte';

interface TocEntry {
	id: string;
	text: string;
	level: number;
	index: number;
	children: TocEntry[];
}

let {
	container,
	levels = ['H2', 'H3', 'H4']
}: {
	container: HTMLElement | undefined;
	levels?: string[];
} = $props();

let entries = $state<TocEntry[]>([]);
let activeIndex = $state(0);

const slugify = (s: string) =>
	s
		.toLowerCase()
		.trim()
		.replace(/[^\w\s-]/g, '')
		.replace(/\s+/g, '-');

onMount(() => {
	if (!container) {
		return;
	}

	const headings = Array.from(container.querySelectorAll<HTMLHeadingElement>(levels.join(','))).filter(
		(heading) => !heading.closest('.box')
	);

	headings
		.filter((heading) => !heading.id)
		.forEach((heading) => {
			heading.id = slugify(heading.textContent ?? '');
		});

	headings.find((heading) => `#${heading.id}` === decodeURIComponent(location.hash))?.scrollIntoView();

	entries = headings.reduce<TocEntry[]>((tree, heading, index) => {
		const entry: TocEntry = {
			id: heading.id,
			text: heading.textContent ?? '',
			level: levels.indexOf(heading.tagName),
			index,
			children: []
		};

		const parent = Array.from({ length: entry.level }).reduce<TocEntry[]>(
			(siblings) => siblings.at(-1)?.children ?? siblings,
			tree
		);

		parent.push(entry);
		return tree;
	}, []);

	const observer = new IntersectionObserver(
		() => {
			const passed = headings.filter((heading) => heading.getBoundingClientRect().top <= 1);
			activeIndex = Math.max(0, passed.length - 1);
		},
		{
			rootMargin: '0px 0px -80% 0px'
		}
	);

	headings.forEach((heading) => observer.observe(heading));
	return () => observer.disconnect();
});
</script>

{#snippet list(items: TocEntry[])}
	<ul>
		{#each items as entry (entry.id)}
			<li>
				<a
					href="#{entry.id}"
					class:active={entry.index === activeIndex}
					class:passed={entry.index < activeIndex}
				>
					<span>{entry.text}</span>
				</a>
				{#if entry.children.length}
					{@render list(entry.children)}
				{/if}
			</li>
		{/each}
	</ul>
{/snippet}

<nav class="toc">
	{@render list(entries)}
</nav>

<style lang="postcss">
.toc {
	overflow-x: hidden;

	& ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	& ul ul {
		padding-left: 1em;
	}

	& li {
		margin-top: 0.5em;
	}

	& a {
		display: flex;
		gap: 0.5em;
		color: var(--text-color);
		text-decoration: none;

		&.passed {
			opacity: var(--text-muted);
		}

		&.active {
			color: var(--highlight-color);
		}

		&:hover,
		&:focus-visible {
			color: var(--color-primary);
		}
	}
}
</style>
