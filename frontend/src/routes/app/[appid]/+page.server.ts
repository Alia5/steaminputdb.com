import { clientWithSvelteFetch, type Response, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { fetchConfigs } from '#lib/api/searchConfigs.js';
import { searchAppReports } from '#lib/api/searchReports.js';
import { log } from '#lib/log.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error, fail, isHttpError } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';


export const load: PageServerLoad = async ({ params, cookies, fetch, url }) => {

    const appid = params.appid;

    const app_id = Number(appid);
    const app_id_valid = Number.isInteger(app_id) && app_id > 0;


    const loadRes: {
        appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
        configs?: ResponseVariantByKey<ResponseData<'POST', '/v1/search/configs'>, 'items'>;
        reports?: ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/app/{app_id}'>, 'items'>;
        searchError?:
            { status?: number; message?: string } &
            Record<string, unknown>;
        steamVersion?: { app_id: number; name: string };
    } = {};

    await Promise.all([
        (async () => {
            if (app_id_valid) {
                return;
            }

            try {
                const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).POST('/v1/search/games', {
                    body: {
                        query_text: appid,
                        limit: 5,
                        raw: false
                    },
                    signal: AbortSignal.timeout(5000)
                });
                if (r.error) {
                    log.error('Failed to search Steam version', 'appid', appid, 'error', r.error);
                    return;
                }
                const games = r.data as ResponseVariantByKey<ResponseData<'POST', '/v1/search/games'>, 'items'>;
                const steamVersion = games.items?.find(
                    (game) => game.name?.replace(/[™®©]/g, '').trim().toLowerCase() === appid.trim().toLowerCase()
                );
                if (steamVersion?.app_id && steamVersion.name) {
                    loadRes.steamVersion = { app_id: steamVersion.app_id, name: steamVersion.name };
                }
            } catch (err) {
                log.error('Failed to search Steam version', 'appid', appid, 'error', err);
            }
        })(),
        (async () => {
            if (!app_id_valid) {
                return;
            }

            const client = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
            let infoResp: Response<'GET', '/v1/steam/appinfo/{app_id}'>;
            try {
                infoResp = await client.GET('/v1/steam/appinfo/{app_id}', {
                    params: {
                        path: {
                            app_id
                        },
                        query: {
                            raw: false,
                            controller_support: true,
                            official_configs: true,
                            steaminputdb_info: true
                        }
                    }
                });
            } catch (err) {
                log.error('Failed to fetch app details', 'app_id', app_id, 'error', err);
                error(
                    500,
                    'An unexpected error occurred while fetching app details',
                    {
                        error: err
                    });
            }
            if (infoResp.error) {
                log.error('Failed to fetch app details', 'app_id', app_id, 'error', infoResp.error);
                error(
                    infoResp.error.status || 503,
                    infoResp.error.detail || 'Failed to fetch app details',
                    {
                        error: infoResp.error
                    });
            }
            let data = infoResp.data as ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
            if (!data || !data.name) {
                data = {
                    ...data,
                    app_id,
                    name: `App ID: ${app_id}`,
                    store_url_path: '',
                    type: 'game'
                };
            }

            loadRes.appInfo = data;
        })(),
        (async () => {
            try {
                const searchParams = url.searchParams;
                searchParams.set('appid', appid);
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
            if (!app_id_valid) {
                loadRes.reports = { total: 0, items: [] };
                return;
            }

            try {
                const searchParams = url.searchParams;
                searchParams.set('appid', appid);
                loadRes.reports = await searchAppReports(fetch, searchParams, cookies.get('token'));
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
    patchControllerSupportInfo: async ({ request, params, cookies, fetch }) => {
        const app_id = Number(params.appid);
        const info = (await request.formData()).get('info');
        if (typeof info !== 'string') {
            return fail(400, { message: 'No info in request' });
        }

        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).PATCH(
            '/v1/steam/appinfo/{app_id}/steaminputdbinfos',
            {
                headers: {
                    cookie: `token=${cookies.get('token')}`
                },
                params: {
                    path: {
                        app_id
                    }
                },
                body: JSON.parse(info)
            }
        );
        if (r.error) {
            log.error('Failed to patch controller support info', 'app_id', app_id, 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.detail || 'Failed to update controller support info'
            });
        }
        return { success: true };
    },
    searchConfigs: async ({ request, fetch, params }) => {
        const formData = await request.formData();
        formData.set('appid', params.appid);
        return fetchConfigs(fetch, formData);
    },
    userinfo: async ({ request, fetch }) => {
        const user_id = (await request.formData()).get('user_id');
        if (typeof user_id !== 'string') {
            return fail(400, { message: 'No user_id in request' });
        }
        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).GET('/v1/steam/userinfo', {
            params: {
                query: {
                    user_id,
                    include_avatar_frame: true,
                    include_report_count: true
                }
            }
        });
        if (r.error) {
            log.error('Failed to fetch user details', 'user_id', user_id, 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.detail || 'Failed to fetch user details'
            });
        }
        return r.data;
    },
    searchReports: async ({ request, cookies, fetch, params }) => {
        const formData = await request.formData();
        formData.set('appid', params.appid);
        return searchAppReports(fetch, formData, cookies.get('token'));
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
