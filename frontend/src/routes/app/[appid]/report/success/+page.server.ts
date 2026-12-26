import { clientWithSvelteFetch, type Response, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { log } from '#lib/log.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';


export const load: PageServerLoad = async ({ params, fetch }) => {

    const appid = params.appid;

    const app_id = Number(appid);
    const app_id_valid = Number.isInteger(app_id) && app_id > 0;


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
                            controller_support: false,
                            official_configs: false,
                            steaminputdb_info: false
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
