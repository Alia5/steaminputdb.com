import { fetchGames, MAX_URLS_PER_SITEMAP, SITE_URL, xmlResponse } from '#lib/sitemap.js';
import { error } from '@sveltejs/kit';
import type { RequestHandler } from './$types';

const NOT_FOUND = 404;

export const GET: RequestHandler = async ({ params, fetch }) => {
    const page = Number(params.page);
    if (!Number.isInteger(page) || page < 1) {
        error(NOT_FOUND, 'Not Found');
    }

    const games = await fetchGames(fetch);
    const pageGames = games.slice((page - 1) * MAX_URLS_PER_SITEMAP, page * MAX_URLS_PER_SITEMAP);
    if (pageGames.length === 0) {
        error(NOT_FOUND, 'Not Found');
    }

    const urls = pageGames.map((game) => {
        const lastmod = game.steaminputdb_info_updated_at
            ? `<lastmod>${game.steaminputdb_info_updated_at}</lastmod>`
            : '';
        return `<url><loc>${SITE_URL}/app/${game.app_id}</loc>${lastmod}</url>`;
    });

    return xmlResponse(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls.join('\n')}
</urlset>`);
};
