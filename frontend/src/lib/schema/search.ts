export function createSearchSchemaJsonLd(params: {
    path: '/app/search' | '/config/search';
    name: string;
    description: string;
}) {
    const pageUrl = `https://www.steaminputdb.com${params.path}`;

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
                '@id': `${pageUrl}#webpage`,
                '@type': 'WebPage',
                'name': params.name,
                'url': pageUrl,
                'description': params.description,
                'isPartOf': {
                    '@id': 'https://www.steaminputdb.com/#website'
                }
            }
        ]
    }).replaceAll('&', '\\u0026'); // svelte would render & as &amp;, which JSON-LD does not decode
}
