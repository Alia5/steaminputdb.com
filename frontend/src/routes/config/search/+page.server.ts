import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { clientWithSvelteFetch, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { log } from '#lib/log.js';
import { fail, isHttpError } from '@sveltejs/kit';
import { fetchConfigs } from '../../../lib/api/searchConfigs';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({  url, fetch }) => {
    log.debug('Config search page load', 'searchParams', Array.from(url.searchParams.entries()));

    const loadRes: {
        hasSearched?: boolean;
        results?: ResponseVariantByKey<ResponseData<'POST', '/v1/search/configs'>, 'items'>;
        searchError?: {
            status?: number;
            message?: string;
        } & Record<string, unknown>;
    } = {};

    if (url.searchParams.size > 0) {
        loadRes.hasSearched = true;

        try {
            loadRes.results = await fetchConfigs(fetch, url.searchParams);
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
    searchConfigs: async ({ request, fetch }) => fetchConfigs(fetch, await request.formData()),
    appinfo: async ({ request, fetch }) => {
        const app_id = Number((await request.formData()).get('app_id'));
        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).GET('/v1/steam/appinfo/{app_id}', {
            params: {
                path: {
                    app_id
                }
            }
        });
        if (r.error) {
            log.error('Failed to fetch app details', 'app_id', app_id, 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.detail || 'Failed to fetch app details'
            });
        }
        return r.data;
    }
} satisfies Actions;
