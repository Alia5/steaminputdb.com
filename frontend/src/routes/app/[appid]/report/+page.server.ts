import { clientWithSvelteFetch, type Response, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { log } from '#lib/log.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error, fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';


export const load: PageServerLoad = async ({ params, fetch }) => {

    const appid = params.appid;

    const app_id = parseInt(appid, 10);
    const app_id_valid = !isNaN(app_id) && app_id > 0;


    const loadRes: {
        appInfo?: ResponseVariantByKey<ResponseData<'GET', '/v1/steam/appinfo/{app_id}'>, 'app_id'>;
    } = {};

    await Promise.all([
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
        })()
    ]);
    return loadRes;
};

export const actions = {
    submitUserReport: async ({ request, params, cookies, fetch }) => {
        const app_id = parseInt(params.appid, 10);
        const info = (await request.formData()).get('info');
        if (typeof info !== 'string') {
            return fail(400, { message: 'No info in request' });
        }

        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).POST(
            '/v1/userreport/{app_id}',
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
            log.error('Failed to submit user report', 'app_id', app_id, 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.detail || 'Failed to submit user report'
            });
        }
        return { success: true };
    }
} satisfies Actions;

