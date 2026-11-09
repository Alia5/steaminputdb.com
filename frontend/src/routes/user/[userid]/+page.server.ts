import { clientWithSvelteFetch, type Response, type ResponseData, type ResponseVariantByKey } from '#lib/api/client';
import type { components } from '#lib/api/openapi';
import { fetchConfigs } from '#lib/api/searchConfigs';
import { searchUserReports } from '#lib/api/searchReports';
import { log } from '#lib/log';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error, fail, isHttpError, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';


export const load: PageServerLoad = async ({ params, cookies, fetch, url }) => {

    const userid = params.userid;

    const user_id = parseInt(userid, 10);
    const user_id_valid = !isNaN(user_id) && user_id > 0;

    if (!user_id_valid) {
        log.error('Invalid user ID in URL', 'userid', userid);
        error(400, 'Invalid user ID');
    }

    if (url.searchParams.has('page')) {
        const searchParams = new URLSearchParams(url.searchParams);
        searchParams.delete('page');
        redirect(307, `${url.pathname}?${searchParams}`);
    }

    const loadRes: {
        playerInfo?: components['schemas']['UserInfoResponse'];
        configs?: ResponseVariantByKey<ResponseData<'POST', '/v1/search/configs'>, 'items'>;
        reports?: ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/user/{steam_id}'>, 'items'>;
        searchError?:
            { status?: number; message?: string } &
            Record<string, unknown>;
    } = {};

    const client = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
    let infoResp: Response<'GET', '/v1/steam/userinfo'>;

    await Promise.all([
        (async () => {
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
        })(),
        (async () => {

            try {
                const searchParams = url.searchParams;
                searchParams.set('userid', userid);
                loadRes.reports = await searchUserReports(fetch, searchParams, cookies.get('token'));
            } catch (e) {
                log.error('Error fetching reports', 'error', e);
                if (isHttpError(e)) {
                    loadRes.searchError = {
                        status: e.status || 502,
                        message: e.body?.message || 'Error contacting reports endpoint',
                        error: `${e.body}`
                    };
                } else {
                    loadRes.searchError = {
                        status: 502,
                        message: 'Error contacting reports endpoint',
                        error: `${e}`
                    };
                }
            }
        })()
    ]);

    return loadRes;
};

export const actions = {
    searchConfigs: async ({ request, fetch, params }) => {
        const formData = await request.formData();
        formData.set('userid', params.userid);
        return fetchConfigs(fetch, formData);
    }
    ,
    searchReports: async ({ request, cookies, fetch, params }) => {
        const formData = await request.formData();
        formData.set('userid', params.userid);
        return searchUserReports(fetch, formData, cookies.get('token'));
    },
    appinfo: async ({ request, fetch }) => {
        const app_id = Number((await request.formData()).get('app_id'));
        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).GET('/v1/steam/appinfo/{app_id}', {
            params: {
                path: {
                    app_id
                },
                query: {
                    controller_support: true,
                    steaminputdb_info: true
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
    },
    deleteReport: async ({ request, cookies, fetch }) => {
        const id = (await request.formData()).get('id');
        if (typeof id !== 'string') {
            return fail(400, { message: 'No id in request' });
        }
        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).DELETE('/v1/userreport/{id}', {
            headers: {
                cookie: `token=${cookies.get('token')}`
            },
            params: {
                path: {
                    id
                }
            }
        });
        if (r.error) {
            log.error('Failed to delete user report', 'id', id, 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.detail || 'Failed to delete user report'
            });
        }
        return true;
    }
} satisfies Actions;
