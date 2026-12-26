const websiteId = 'https://www.steaminputdb.com/#website';
const webPageId = 'https://www.steaminputdb.com/#webpage';
const searchActionId = 'https://www.steaminputdb.com/#search-action';

export function createHomeSchemaJsonLd() {
    return JSON.stringify({
        '@context': 'https://schema.org',
        '@graph': [
            {
                '@id': websiteId,
                '@type': 'WebSite',
                'name': 'SteamInputDB',
                'alternateName': ['Steam Input DB', 'SteamInput DB'],
                'url': 'https://www.steaminputdb.com/',
                'description': 'Community-driven database of every Steam Input configuration, plus controller compatibility, mixed input support and controller mods for Steam games.',
                'inLanguage': 'en',
                'potentialAction': {
                    '@id': searchActionId,
                    '@type': 'SearchAction',
                    'target': 'https://www.steaminputdb.com/config/search?searchtext={searchtext}',
                    'query-input': 'required name=searchtext'
                }
            },
            {
                '@id': webPageId,
                '@type': 'WebPage',
                'name': 'SteamInputDB',
                'url': 'https://www.steaminputdb.com/',
                'description': 'Community-driven database of every Steam Input configuration, plus controller compatibility, mixed input support and controller mods for Steam games.',
                'isPartOf': {
                    '@id': websiteId
                },
                'primaryImageOfPage': {
                    '@type': 'ImageObject',
                    'url': 'https://www.steaminputdb.com/ogimage.png'
                }
            }
        ]
    });
}
