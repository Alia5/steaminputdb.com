import { fetchGames, MAX_URLS_PER_SITEMAP, SITE_URL, xmlResponse } from '#lib/sitemap.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ fetch }) => {
    const games = await fetchGames(fetch);
    const appSitemapCount = Math.ceil(games.length / MAX_URLS_PER_SITEMAP);
    const sitemapPaths = [
        '/sitemap/pages.xml',
        ...Array.from({ length: appSitemapCount }, (_, index) => `/sitemap/apps-${index + 1}.xml`)
    ];

    return xmlResponse(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${sitemapPaths.map((path) => `<sitemap><loc>${SITE_URL}${path}</loc></sitemap>`).join('\n')}
</sitemapindex>`);
};
