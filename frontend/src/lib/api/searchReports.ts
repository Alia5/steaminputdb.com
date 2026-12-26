import { clientWithSvelteFetch, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error } from '@sveltejs/kit';

export const PAGE_SIZE = 20;

export const searchUserReports = async (
    fetch: typeof globalThis.fetch,
    params: URLSearchParams | FormData,
    token: string | undefined
): Promise<ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/user/{steam_id}'>, 'items'>> => {
    if (Array.from(params.keys()).length > 0) {
        const orderBy = params.get('order_by');
        const pageParam = params.get('page')?.toString();
        const pageNum = Math.max(1, Number.parseInt(pageParam ?? '1', 10) || 1);
        const state = params.get('state');

        const apiclient = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
        const r = await apiclient.GET('/v1/userreport/user/{steam_id}', {
            headers: {
                cookie: `token=${token}`
            },
            params: {
                path: {
                    steam_id: params.get('userid')?.toString() || '0'
                },
                query: {
                    app_name: params.get('app_name')?.toString(),
                    order_by: orderBy?.toString() as 'date' ?? 'date',
                    order_dir: orderBy === 'app_name' ? 'asc' : 'desc',
                    page: pageNum,
                    state: state?.toString() as 'approved' | undefined
                }
            }
        });
        if (r.error) {
            error(
                r.error.status || 502,
                r.error.title || 'Failed to list reports',
                {
                    ...r.error
                });
        }
        if (!r.data) {
            error(502, 'No data received from report endpoint');
        }

        return r.data;
    }
    return {
        items: [],
        total: 0
    };
};

export const searchAppReports = async (
    fetch: typeof globalThis.fetch,
    params: URLSearchParams | FormData,
    token: string | undefined
): Promise<ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/app/{app_id}'>, 'items'>> => {
    if (Array.from(params.keys()).length > 0) {
        const orderBy = params.get('order_by');
        const pageParam = params.get('page')?.toString();
        const pageNum = Math.max(1, Number.parseInt(pageParam ?? '1', 10) || 1);
        const state = params.get('state');

        const apiclient = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
        const r = await apiclient.GET('/v1/userreport/app/{app_id}', {
            headers: {
                cookie: `token=${token}`
            },
            params: {
                path: {
                    app_id: Number(params.get('appid'))
                },
                query: {
                    user_name: params.get('user_name')?.toString(),
                    order_by: orderBy?.toString() as 'date' ?? 'date',
                    order_dir: orderBy === 'user_name' ? 'asc' : 'desc',
                    page: pageNum,
                    state: state?.toString() as 'approved' | undefined
                }
            }
        });
        if (r.error) {
            error(
                r.error.status || 502,
                r.error.title || 'Failed to list reports',
                {
                    ...r.error
                });
        }
        if (!r.data) {
            error(502, 'No data received from report endpoint');
        }

        return r.data;
    }
    return {
        items: [],
        total: 0
    };
};

export const searchPendingReports = async (
    fetch: typeof globalThis.fetch,
    params: URLSearchParams | FormData,
    token: string | undefined
): Promise<ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/pending'>, 'items'>> => {
    const pageParam = params.get('page')?.toString();
    const pageNum = Math.max(1, Number.parseInt(pageParam ?? '1', 10) || 1);
    const state = params.get('state');

    const apiclient = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
    const r = await apiclient.GET('/v1/userreport/pending', {
        headers: {
            cookie: `token=${token}`
        },
        params: {
            query: {
                page: pageNum,
                state: state?.toString() as 'pending' | undefined
            }
        }
    });
    if (r.error) {
        error(
            r.error.status || 502,
            r.error.title || 'Failed to list reports',
            {
                ...r.error
            });
    }
    if (!r.data) {
        error(502, 'No data received from report endpoint');
    }

    return r.data;
};
