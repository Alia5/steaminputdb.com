import { newsPosts } from '#lib/news.js';
import { SITE_URL, xmlResponse } from '#lib/sitemap.js';
import type { RequestHandler } from './$types';

const escapeXml = (text: string) => text
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;');

export const GET: RequestHandler = () => xmlResponse(`<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
<channel>
<title>SteamInputDB News</title>
<link>${SITE_URL}/news</link>
<description>News, updates and announcements about SteamInputDB</description>
<language>en</language>
<atom:link href="${SITE_URL}/news/rss.xml" rel="self" type="application/rss+xml" />
${newsPosts.map((post) => `<item>
<title>${escapeXml(post.title)}</title>
<link>${SITE_URL}${post.path}</link>
<guid>${SITE_URL}${post.path}</guid>
<pubDate>${new Date(post.publishedAt).toUTCString()}</pubDate>
<description>${escapeXml(post.lead)}</description>
</item>`).join('\n')}
</channel>
</rss>`, 'application/rss+xml');
