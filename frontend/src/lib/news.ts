import { SITE_URL } from '#lib/sitemap.js';

interface NewsPostMetadata {
    title: string;
    lead: string;
    date: string;
    hero?: string;
    author?: { name: string };
}

const DEFAULT_IMAGE_PATH = '/ogimage-new.png';
const DEFAULT_AUTHOR_NAME = 'Peter Repukat';

const metadataByFile = import.meta.glob<NewsPostMetadata>('/src/routes/news/\\(post\\)/**/+page.svx', {
    eager: true,
    import: 'metadata'
});

export const newsPosts = Object.entries(metadataByFile)
    .map(([file, metadata]) => {
        const [imagePath] = (metadata.hero ?? DEFAULT_IMAGE_PATH).split('?'); // without the ?enhanced params
        return {
            path: file.replace('/src/routes/news/(post)', '/news').replace('/+page.svx', ''),
            title: metadata.title,
            lead: metadata.lead,
            publishedAt: new Date(metadata.date).toISOString(),
            imageUrl: `${SITE_URL}${imagePath}`,
            authorName: metadata.author?.name ?? DEFAULT_AUTHOR_NAME
        };
    })
    .sort((a, b) => b.publishedAt.localeCompare(a.publishedAt));

export type NewsPost = (typeof newsPosts)[number];
