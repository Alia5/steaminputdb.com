import { clientWithSvelteFetch, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { log } from '#lib/log.js';
import { appIdFromStoreLink } from '#lib/steamapi/storeLink.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { resolve } from '$app/paths';
import { fail, redirect } from '@sveltejs/kit';
import type { Actions } from './$types';

const searchGames = async (fetch: typeof globalThis.fetch, searchText: string, limit: number) => {
    const { data, error } = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).POST('/v1/search/games', {
        body: {
            query_text: appIdFromStoreLink(searchText) ?? searchText,
            limit,
            raw: false,
            filter: {
                steam_type: {
                    include_demos: true,
                    include_games: true,
                    include_mods: true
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
    if (error) {
        log.error('Failed to search games', 'error', error);
    }
    return {
        games: (data as ResponseVariantByKey<ResponseData<'POST', '/v1/search/games'>, 'items'> | undefined)?.items,
        error
    };
};

export const actions = {
    search: async ({ request, fetch }) => {
        const searchText = (await request.formData()).get('searchtext')?.toString().trim() ?? '';
        if (!searchText) {
            redirect(302, resolve('/contribute'));
        }

        // Big Picture shows no live results to pick from
        const isSteamBigPicture = request.headers.get('user-agent')?.includes('Steam Gamepad');
        if (!isSteamBigPicture) {
            const { games } = await searchGames(fetch, searchText, 1);
            const appId = games?.[0]?.app_id;
            if (appId) {
                redirect(302, resolve('/app/[appid]/report', { appid: `${appId}` }));
            }
        }

        const searchParams = new URLSearchParams({
            searchtext: appIdFromStoreLink(searchText) ?? searchText,
            report: 'true'
        });
        redirect(302, resolve(`/app/search?${searchParams}`));
    },
    searchPreview: async ({ request, fetch }) => {
        const params = await request.formData();
        const { games, error } = await searchGames(
            fetch,
            params.get('search_term')?.toString() ?? '',
            Number(params.get('limit'))
        );
        if (error) {
            return fail(error.status || 502, {
                message: error.title || 'Failed to fetch game search preview'
            });
        }
        return { games };
    }
} satisfies Actions;
