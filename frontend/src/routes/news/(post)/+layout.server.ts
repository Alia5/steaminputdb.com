import { newsPosts } from '#lib/news.js';
import type { LayoutServerLoad } from './$types';

export const prerender = false;

export const load: LayoutServerLoad = ({ url }) => ({
    post: newsPosts.find((post) => post.path === url.pathname)
});
