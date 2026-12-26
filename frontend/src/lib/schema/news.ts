import type { NewsPost } from '#lib/news.js';

export function createNewsPostSchemaJsonLd(post: NewsPost) {
    const pageUrl = `https://www.steaminputdb.com${post.path}`;

    return JSON.stringify({
        '@context': 'https://schema.org',
        '@graph': [
            {
                '@id': 'https://www.steaminputdb.com/#website',
                '@type': 'WebSite',
                'name': 'SteamInputDB',
                'url': 'https://www.steaminputdb.com/'
            },
            {
                '@id': `${pageUrl}#article`,
                '@type': 'NewsArticle',
                'headline': post.title,
                'description': post.lead,
                'url': pageUrl,
                'mainEntityOfPage': pageUrl,
                'image': post.imageUrl,
                'datePublished': post.publishedAt,
                'inLanguage': 'en',
                'author': {
                    '@type': 'Person',
                    'name': post.authorName
                },
                'publisher': {
                    '@type': 'Organization',
                    'name': 'SteamInputDB',
                    'url': 'https://www.steaminputdb.com/'
                },
                'isPartOf': {
                    '@id': 'https://www.steaminputdb.com/#website'
                }
            }
        ]
    }).replaceAll('&', '\\u0026'); // svelte would render & as &amp;, which JSON-LD does not decode
}
