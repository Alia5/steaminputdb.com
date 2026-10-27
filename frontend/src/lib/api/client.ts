import { browser } from '$app/env';

import {
    PUBLIC_API_BASE_URL,
    PUBLIC_API_BASE_URL_LOCAL,
    PUBLIC_API_SERVER_URL,
    PUBLIC_DEV
} from '$app/env/public';

import { log } from '#lib/log.js';
import createClient, { type FetchResponse } from 'openapi-fetch';
import type { paths } from './openapi';


let apiURL = PUBLIC_DEV ? PUBLIC_API_BASE_URL_LOCAL : PUBLIC_API_BASE_URL;
if (!browser) {
    apiURL = PUBLIC_API_SERVER_URL || apiURL;
}

log.debug('Creating API client with', 'url', apiURL);

export const client = createClient<paths>({ baseUrl: apiURL });
export const clientWithSvelteFetch = (fetch: typeof window.fetch, url?: string) => createClient<paths>({ baseUrl: url || apiURL, fetch });

export type Response<
    M extends keyof typeof client,
    P extends keyof paths> = P extends keyof paths
    ? Lowercase<M> extends keyof paths[P]
        ? paths[P][Lowercase<M>] extends Record<string | number, unknown>
            ? FetchResponse<paths[P][Lowercase<M>], unknown, `${string}/${string}`>
            : never
        : never
    : never;

export type ResponseData<
    M extends keyof typeof client,
    P extends keyof paths> = NonNullable<Response<M, P>['data']>;

export type ResponseVariantByKey<T, K extends PropertyKey> = T extends unknown
    ? K extends keyof T ? T : never
    : never;
