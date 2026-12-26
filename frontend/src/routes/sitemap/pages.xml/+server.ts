import { SITE_URL, xmlResponse } from '#lib/sitemap.js';
import type { RequestHandler } from './$types';

const newsPaths = Object.keys(import.meta.glob('/src/routes/news/\\(post\\)/**/+page.svx'))
    .map((file) => file.replace('/src/routes/news/(post)', '/news').replace('/+page.svx', ''));

const pagePaths = [
    '/',
    '/app/search',
    '/config/search',
    '/faq',
    '/buddy-app',
    '/buddy-app/install',
    '/news',
    ...newsPaths,
    '/privacy',
    '/imprint'
];

export const GET: RequestHandler = () => xmlResponse(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${pagePaths.map((path) => `<url><loc>${SITE_URL}${path}</loc></url>`).join('\n')}
</urlset>`);
