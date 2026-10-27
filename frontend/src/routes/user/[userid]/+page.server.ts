import { clientWithSvelteFetch, type Response, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import type { components } from '#lib/api/openapi';
import { fetchConfigs } from '#lib/api/searchConfigs.js';
import { log } from '#lib/log.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error, fail, isHttpError } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';


export const load: PageServerLoad = async ({ params, fetch, url }) => {

    const userid = params.userid;

    const user_id = parseInt(userid, 10);
    const user_id_valid = !isNaN(user_id) && user_id > 0;

    if (!user_id_valid) {
        log.error('Invalid user ID in URL', 'userid', userid);
        error(400, 'Invalid user ID');
    }

    const loadRes: {
        playerInfo?: components['schemas']['UserInfoResponse'];
        configs?: ResponseVariantByKey<ResponseData<'POST', '/v1/search/configs'>, 'items'>;
        searchError?:
            { status?: number; message?: string } &
            Record<string, unknown>;
    } = {};

    const client = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
    let infoResp: Response<'GET', '/v1/steam/userinfo'>;


    await Promise.all([ (async () => {
        try {
            infoResp = await client.GET('/v1/steam/userinfo', {
                params: {
                    query: {
                        user_id: userid,
                        raw: false,
                        include_avatar_frame: true,
                        include_mini_profile_background: true,
                        include_profile_background: true
                    }
                }
            });
        } catch (err) {
            log.error('Failed to fetch user details', 'user_id', user_id, 'error', err);
            error(
                500,
                'An unexpected error occurred while fetching user details',
                {
                    error: err
                });
        }
        if (infoResp.error) {
            log.error('Failed to fetch user details', 'user_id', user_id, 'error', infoResp.error);
            error(
                infoResp.error.status || 503,
                infoResp.error.detail || 'Failed to fetch user details',
                {
                    error: infoResp.error
                });
        }
        if (!infoResp.data || !infoResp.data.personaname) {
            error(404, 'User not found');
        }
        loadRes.playerInfo = infoResp.data;

    })(),
    (async () => {
        try {
            const searchParams = url.searchParams;
            searchParams.set('userid', userid);
            loadRes.configs = await fetchConfigs(fetch, searchParams);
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
    })()]);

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
