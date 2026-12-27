import { clientWithSvelteFetch } from '#lib/api/client.js';
import type { components } from '#lib/api/openapi';
import { log } from '#lib/log.js';
import { appIdFromStoreLink } from '#lib/steamapi/storeLink.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { resolve } from '$app/paths';
import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

const HOT_UPDATE_PERIOD_HOURS = 6;
let lastHotUpdate = 0;
let hotToday = [] as components['schemas']['ConfigItem'][];

const RECENTLY_UPDATED_GAMES_LIMIT = 8;

const fetchRecentlyUpdatedGames = async (fetch: typeof window.fetch) => {
    try {
        const res = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).POST('/v1/search/games', {
            body: {
                limit: RECENTLY_UPDATED_GAMES_LIMIT,
                query_text: '',
                raw: false,
                order: {
                    by: 'steaminputdb_info_updated',
                    direction: 'desc'
                },
                filter: {
                    steaminputdb_info: {
                        is_steam_input_db_enhanced: true
                    }
                },
                include: {
                    assets: true,
                    info: false,
                    links: false,
                    platforms: false,
                    ratings: false,
                    release: false,
                    steaminputdb_info: true
                }
            }
        });
        if (res.error) {
            throw res.error;
        }
        return (res.data as components['schemas']['AppsResponse']).items ?? [];
    } catch (e) {
        log.error('Failed to fetch recently updated games', e);
        return [];
    }
};

export const load: PageServerLoad = async (event) => {

    if (Date.now() - lastHotUpdate > HOT_UPDATE_PERIOD_HOURS * 3600 * 1000) {
    // if (true) {
        try {
            log.info('Updating hot configs');
            const res = await clientWithSvelteFetch(event.fetch, PUBLIC_API_BASE_URL_LOCAL).POST('/v1/search/configs', {
                body: {
                    limit: 15,
                    query_text: '',
                    raw: false,
                    page: 0,
                    rank: {
                        by: 'trend',
                        trending_period: 1
                    },
                    filter: {
                    },
                    include: {
                        votes: true,
                        tags: true
                    }
                }
            });
            if (res.error) {
                throw res.error;
            }
            lastHotUpdate = Date.now();
            hotToday = (res.data as { items?: components['schemas']['ConfigItem'][] })?.items
                ?.filter((c) => c.app_id && Number.isInteger(c.app_id))
                ?.sort((a, b) => (a.votes?.up || 0) > (b.votes?.up || 0) ? -1 : 1)
                ?? [];
        } catch (e) {
            log.error('Failed to fetch hot configs', e);
            hotToday = [];
        }
    }

    return {
        hotToday,
        recentlyUpdatedGames: await fetchRecentlyUpdatedGames(event.fetch)
    };

};

export const actions = {
    search: async (event) => {
        const params = await event.request.formData();
        const linkedAppId = appIdFromStoreLink(params.get('searchtext')?.toString() ?? '');
        if (linkedAppId) {
            throw redirect(302, resolve('/app/[appid]', { appid: linkedAppId }));
        }
        throw redirect(302, resolve(`config/search?searchtext=${params.get('searchtext')}&sort-by=vote`));
    },
    searchPreview: async (event) => {
        const params = await event.request.formData();
        const searchTerm = params.get('search_term')?.toString() ?? '';
        const r = await clientWithSvelteFetch(event.fetch, PUBLIC_API_BASE_URL_LOCAL).POST('/v1/search/', {
            body: {
                search_term: appIdFromStoreLink(searchTerm) ?? searchTerm,
                limit_games: Number(params.get('limit_games')),
                limit_configs: Number(params.get('limit_configs')),
                limit: Number(params.get('limit'))
            }
        });
        if (r.error) {
            log.error('Failed to fetch search preview', 'error', r.error);
            return fail(r.error.status || 502, {
                message: r.error.title || 'Failed to fetch search preview'
            });
        }
        return r.data;
    },
    appinfo: async (event) => {
        const app_id = Number((await event.request.formData()).get('app_id'));
        const r = await clientWithSvelteFetch(event.fetch, PUBLIC_API_BASE_URL_LOCAL).GET('/v1/steam/appinfo/{app_id}', {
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
