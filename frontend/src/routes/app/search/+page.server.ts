import { type ResponseData, type ResponseVariantByKey } from '#lib/api/client';
import { fetchApps } from '#lib/api/searchApps';
import { log } from '#lib/log';
import { isHttpError } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({  url, fetch }) => {
    log.debug('Game search page load', 'searchParams', Array.from(url.searchParams.entries()));

    const loadRes: {
        hasSearched?: boolean;
        results?: ResponseVariantByKey<ResponseData<'POST', '/v1/search/games'>, 'items'>;
        searchError?: {
            status?: number;
            message?: string;
        } & Record<string, unknown>;
    } = {};

    if (url.searchParams.size > 0) {
        loadRes.hasSearched = true;

        try {
            loadRes.results = await fetchApps(fetch, url.searchParams);
        } catch (e) {
            log.error('Error fetching search results', 'error', e);
            if (isHttpError(e)) {
                loadRes.searchError = {
                    status: e.status || 502,
                    message: e.body?.message || 'Error contacting search endpoint',
                    error: `${e.body}`
                };
            } else {
                loadRes.searchError = {
                    status: 502,
                    message: 'Error contacting search endpoint',
                    error: `${e}`
                };
            }
        }
    }

    return loadRes;
};

export const actions = {
    searchApps: async ({ request, fetch }) => fetchApps(fetch, await request.formData())
} satisfies Actions;
