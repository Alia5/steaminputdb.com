import { clientWithSvelteFetch, wrapClientError } from '#lib/api/client.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';

export const SITE_URL = 'https://www.steaminputdb.com';
export const MAX_URLS_PER_SITEMAP = 50_000; // limit set by sitemaps.org

const BAD_GATEWAY = 502;

export const fetchGames = (fetch: typeof window.fetch) => wrapClientError(
    clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).GET('/v1/steam/games'),
    BAD_GATEWAY,
    'Failed to fetch games'
);

export const xmlResponse = (xml: string, contentType = 'application/xml') => new Response(
    `<?xml version="1.0" encoding="UTF-8" ?>\n${xml}`,
    {
        headers: {
            'Content-Type': contentType
        }
    }
);
