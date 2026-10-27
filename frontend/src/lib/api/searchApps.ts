import { clientWithSvelteFetch, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error } from '@sveltejs/kit';

export const PAGE_SIZE = 20;

export const fetchApps = async (
    fetch: typeof globalThis.fetch,
    params: URLSearchParams | FormData
): Promise<ResponseVariantByKey<ResponseData<'POST', '/v1/search/games'>, 'items'>> => {
    if (Array.from(params.keys()).length > 0) {
        const rankby = params.get('sort-by');
        const pageParam = params.get('page')?.toString();
        const pageNum = Math.max(1, Number.parseInt(pageParam ?? '1', 10) || 1);

        // const filterTags = Array.from(params.entries())
        //     .map(([k ]) => k)
        //     .filter(
        //         (k) => k.startsWith('feature_')
        //     );
        // const excludedFilterTags = Array.from(params.entries())
        //     .map(([k ]) => k)
        //     .filter(
        //         (k) => k.startsWith('exclude_feature_')
        //     )
        //     .map((v) => v.replace('exclude_', ''));

        // const controller_filter = params.get('controller_type');
        // if (controller_filter) {
        //     filterTags.push(controller_filter.toString());
        // }

        const apiclient = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
        const r = await apiclient.POST('/v1/search/games', {
            body: {
                limit: PAGE_SIZE,
                query_text: (params.get('searchtext') ?? '') as string,
                raw: false,
                page: pageNum,
                order: {
                    by: (rankby || 'default') as 'default'
                    // direction: 'desc'
                },
                include: {
                    assets: true,
                    info: true,
                    links: false,
                    platforms: true,
                    ratings: true,
                    release: true,
                    steaminputdb_info: true
                },
                filter: {
                    steam_type: {
                        include_demos: true,
                        include_games: true,
                        include_mods: true
                    },
                    steaminputdb_info: {
                        // TODO: fill from url params, just like Config Search
                        // url-params are TBD
                    }
                }

            }
        });
        // log.debug('app search action', 'API response', r);
        if (r.error) {
            error(
                r.error.status || 502,
                r.error.title || 'Failed to complete search',
                {
                    ...r.error
                });
        }
        if (!r.data) {
            error(502, 'No data received from search endpoint');
        }

        return r.data as ResponseVariantByKey<ResponseData<'POST', '/v1/search/games'>, 'items'>;
    }
    return {
        total: 0,
        items: []
    };
};
