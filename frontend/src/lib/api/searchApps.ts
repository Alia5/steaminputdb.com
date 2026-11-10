import { clientWithSvelteFetch, type ResponseData, type ResponseVariantByKey } from '#lib/api/client.js';
import type { components } from '#lib/api/openapi';
import {
    AppGlyphTagType,
    ControllerSupportRating,
    HWFeature,
    HWFeatureControllerType,
    MixedInputSupportType,
    SteamInputAPISupportType,
    SteamInputCameraSupport,
    SteamInputType
} from '#lib/api/steaminputdbEnums.js';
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

        const apiclient = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);

        // eslint-disable-next-line @typescript-eslint/no-use-before-define
        let steamInputDBFilters = maybeSteamInputDbFilter(params);
        if (!steamInputDBFilters && pageNum > 1) {
            steamInputDBFilters = {};
        }

        const r = await apiclient.POST('/v1/search/games', {
            body: {
                limit: PAGE_SIZE,
                query_text: (params.get('searchtext') ?? '') as string,
                raw: false,
                page: pageNum,
                order: {
                    by: (rankby || 'default') as 'default',
                    direction: rankby === 'controller_support_rating' ? 'desc' : undefined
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

                    steaminputdb_info: steamInputDBFilters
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

type SteamInputDbFilter = components['schemas']['SteamInputDBInfoFilter'];

type BoolParam =
    | 'steaminputdb-enhanced'
    | 'mixed-input-glyph-flicker'
    | 'controller-support-mods'
    | 'glyph-autodetect'
    | 'glyph-manual-select';

type EnumParam =
    | 'controller-support-rating'
    | 'mixed-input-type'
    | 'siapi-type'
    | 'siapi-camera-support';

export const maybeSteamInputDbFilter = (
    params: URLSearchParams | FormData
): SteamInputDbFilter | undefined => {
    const filter: SteamInputDbFilter = {};

    const optionalBool = (name: BoolParam) =>
        params.get(name) === 'true'
            ? true
            : params.get(name) === 'false'
                ? false
                : undefined;

    const optionalEnum = <E extends Record<string, number>>(name: EnumParam, choices: E) =>
        (Object.values(choices) as E[keyof E][]).find((value) => `${value}` === params.get(name));


    filter.is_steam_input_db_enhanced = optionalBool('steaminputdb-enhanced');

    const rating = optionalEnum('controller-support-rating', ControllerSupportRating);
    if (rating !== undefined) {
        filter.controller_support = {
            rating,
            or_better: params.get('controller-support-rating-or-better') === 'true'
        };
    }

    const mixedInputType = optionalEnum('mixed-input-type', MixedInputSupportType);
    if (mixedInputType !== undefined || params.has('mixed-input-glyph-flicker')) {
        filter.mixed_input = {
            type: mixedInputType,
            or_better: params.get('mixed-input-or-better') === 'true',
            glyph_flicker: optionalBool('mixed-input-glyph-flicker')
        };
    }

    if (params.has('controller-support-mods')) {
        filter.controller_mod = {
            has_mods: optionalBool('controller-support-mods')
        };
    }

    const controllers = Array.from(params.keys())
        .filter((key) => key.startsWith('glyph-controller-'))
        .map((key) => key.replace('glyph-controller-', '')) as components['schemas']['GlyphInfoFilter']['controllers'];

    if (params.has('glyph-autodetect') || params.has('glyph-manual-select') || controllers?.length) {
        filter.glyph_info = {
            auto_detect: optionalBool('glyph-autodetect'),
            manual_select: optionalBool('glyph-manual-select'),
            controllers: controllers?.length ? controllers : undefined
        };
    }

    const siapiType = optionalEnum('siapi-type', SteamInputType);
    const cameraSupport = optionalEnum('siapi-camera-support', SteamInputCameraSupport);

    const pixelsPer360Known = params.get('siapi-pixels-per-360-known') === 'true';
    const supportTags = Object.entries(SteamInputAPISupportType)

        .filter(([key]) => params.get(`siapi-support-${key.toLowerCase()}`) === 'true')
        .map(([, value]) => value);

    const siapiGlyphs = Object.entries(AppGlyphTagType)
        .filter(([key]) => params.get(`siapi-glyph-${key.toLowerCase()}`) === 'true')
        .map(([, value]) => value);

    if (siapiType !== undefined || cameraSupport !== undefined || pixelsPer360Known || supportTags.length || siapiGlyphs.length) {
        filter.steam_input_api_support = {
            type: siapiType,
            camera_support_type: cameraSupport,
            pixels_per_360_known: pixelsPer360Known ? true : undefined,
            support_tags: supportTags.length ? supportTags : undefined,
            steam_input_api_glyphs: siapiGlyphs.length ? siapiGlyphs : undefined
        };
    }

    const features = Object.entries(HWFeatureControllerType)
        .flatMap(([familyKey, family]) => Object.entries(HWFeature)
            .filter(([featureKey]) => params.get(`hw-feature-${familyKey.toLowerCase()}-${featureKey.toLowerCase()}`) === 'true')
            .map(([, feature]) => ({
                controller_family: family,
                feature
            }))
        );

    if (features.length) {
        filter.hardware_features = {
            features
        };
    }

    return Object.values(filter).some((value) => value !== undefined) ? filter : undefined;
};
