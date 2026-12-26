import { clientWithSvelteFetch, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { searchPendingReports } from '#lib/api/searchReports.js';
import { log } from '#lib/log.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { fail, isHttpError, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';


export const load: PageServerLoad = async ({ parent, cookies, fetch, url }) => {
    const { userInfo } = await parent();
    if (!userInfo?.steam_input_db_info?.is_admin && !userInfo?.steam_input_db_info?.trusted_mod) {
        redirect(302, '/');
    }

    const loadRes: {
        reports?: ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/pending'>, 'items'>;
        approvedReports?: ResponseVariantByKey<ResponseData<'GET', '/v1/userreport/pending'>, 'items'>;
        searchError?:
            {
                status?: number;
                message?: string;
            } &
            Record<string, unknown>;
    } = {};

    await Promise.all([
        (async () => {
            try {
                const searchParams = new URLSearchParams(url.searchParams);
                searchParams.set('state', 'pending');
                loadRes.reports = await searchPendingReports(fetch, searchParams, cookies.get('token'));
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
        })(),
        (async () => {
            try {
                const searchParams = new URLSearchParams(url.searchParams);
                searchParams.set('state', 'approved');
                loadRes.approvedReports = await searchPendingReports(fetch, searchParams, cookies.get('token'));
            } catch (e) {
                log.error('Error fetching approved reports', 'error', e);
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
    searchReports: async ({ request, cookies, fetch }) => {
        const formData = await request.formData();
        return searchPendingReports(fetch, formData, cookies.get('token'));
    },
    userinfo: async ({ request, fetch }) => {
        const user_id = (await request.formData()).get('user_id');
        if (typeof user_id !== 'string') {
            return fail(400, {
                message: 'No user_id in request'
            });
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
    rejectReport: async ({ request, cookies, fetch }) => {
        const id = (await request.formData()).get('id');
        if (typeof id !== 'string') {
            return fail(400, {
                message: 'No id in request'
            });
        }
        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).PATCH('/v1/userreport/{id}/deny', {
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
            log.error('Failed to reject user report', 'id', id, 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.detail || 'Failed to reject user report'
            });
        }
        return r.data;
    },
    ratingMedians: async ({ request, fetch }) => {
        const app_id = Number((await request.formData()).get('app_id'));
        const r = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).GET(
            '/v1/private/userreport/app/{app_id}/rating-medians',
            {
                params: {
                    path: {
                        app_id
                    },
                    query: {
                        state: 'approved'
                    }
                }
            }
        );
        if (r.error) {
            log.error('Failed to get rating medians', 'app_id', app_id, 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.detail || 'Failed to get rating medians'
            });
        }
        return r.data;
    },
    approveReport: async ({ request, cookies, fetch }) => {
        const formData = await request.formData();
        const id = formData.get('id');
        const info = formData.get('info');
        if (typeof id !== 'string') {
            return fail(400, {
                message: 'No id in request'
            });
        }
        if (info !== null && typeof info !== 'string') {
            return fail(400, {
                message: 'Invalid info in request'
            });
        }
        const client = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
        const approveRes = await client.PATCH('/v1/userreport/{id}/approve', {
            headers: {
                cookie: `token=${cookies.get('token')}`
            },
            params: {
                path: {
                    id
                }
            }
        });
        if (approveRes.error) {
            log.error('Failed to approve user report', 'id', id, 'error', approveRes.error);
            return fail(approveRes.error.status || 502, {
                message: `Failed to approve user report${
                    approveRes.error.detail ? '\n\n' + approveRes.error.detail : ''
                }`
            });
        }
        if (info === null) {
            return approveRes.data;
        }
        if (!approveRes.data?.app_id) {
            log.error('Approve response contains no app_id', 'id', id);
            return fail(502, {
                message: 'Report approved, but failed to update controller support info\n\nApprove response contains no app_id'
            });
        }
        const infoRes = await client.PATCH('/v1/steam/appinfo/{app_id}/steaminputdbinfos', {
            headers: {
                cookie: `token=${cookies.get('token')}`
            },
            params: {
                path: {
                    app_id: approveRes.data.app_id
                }
            },
            body: JSON.parse(info)
        });
        if (infoRes.error) {
            log.error('Failed to patch controller support info', 'app_id', approveRes.data.app_id, 'error', infoRes.error);
            return fail(infoRes.error.status || 502, {
                message: `Report approved, but failed to update controller support info${
                    infoRes.error.detail ? '\n\n' + infoRes.error.detail : ''
                }`
            });
        }
        return approveRes.data;
    }
} satisfies Actions;
