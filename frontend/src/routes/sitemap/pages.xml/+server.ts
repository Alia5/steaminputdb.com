import { newsPosts } from '#lib/news.js';
import { SITE_URL, xmlResponse } from '#lib/sitemap.js';
import type { RequestHandler } from './$types';

const pagePaths = [
    '/',
    '/app/search',
    '/config/search',
    '/contribute',
    '/faq',
    '/buddy-app',
    '/buddy-app/install',
    '/news',
    ...newsPosts.map((post) => post.path),
    '/privacy',
    '/imprint'
];

export const GET: RequestHandler = () => xmlResponse(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${pagePaths.map((path) => `<url><loc>${SITE_URL}${path}</loc></url>`).join('\n')}
</urlset>`);
