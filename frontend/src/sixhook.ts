import { clientWithSvelteFetch } from '#lib/api/client.js';
import { log } from '#lib/log.js';
import { PRIVATE_SIX_HOSTNAME, PRIVATE_SIX_MKDOCS_DIR } from '$app/env/private';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { redirect } from '@sveltejs/kit';
import type { Handle } from '@sveltejs/kit/hooks';
import { lookup as mimeType } from 'mrmime';
import { error } from 'node:console';
import type { Stats } from 'node:fs';
import { readFile, stat } from 'node:fs/promises';
import path from 'node:path';


const ASSET_FILE_TYPES = ['.zip', '.tar.gz', '.rar', '.7z', '.exe', '.dll', '.so']; // Or no ext.

const enhanceDownloadsJson = async (file: Buffer): Promise<string> => {
    const req = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL).GET('/v1/private/sixdownloads');
    if (req.error) {
        throw req.error;
    }
    const response = req.data;
    const json = (JSON.parse(file.toString('utf-8')) as Record<string, unknown>[])
        .map((entry) => Object.assign(
            entry,
            {
                downloads: response[entry.name as string ?? ''] ?? 0
            })
        );
    return JSON.stringify(json);
};

const incDownloadCount = async (assetName: string): Promise<void> => {
    const req = await clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL)
        .POST('/v1/private/sixdownloads/{assetName}', {
            params: {
                path: {
                    assetName
                }
            }
        });

    if (req.error) {
        throw req.error;
    }
};

export const sixHook: Handle = async ({ event, resolve }) => {
    if (event.url.hostname !== PRIVATE_SIX_HOSTNAME) {
        if (event.url.pathname !== '/six' && !event.url.pathname.startsWith('/six/')) {
            return resolve(event);
        }
        const sixUrl = new URL(event.url);
        sixUrl.hostname = PRIVATE_SIX_HOSTNAME;
        sixUrl.pathname = event.url.pathname.slice(('/six').length);
        redirect(307, sixUrl);
    }
    if (event.url.pathname === '/') {
        redirect(307, '/latest/');
    }
    const mkdocsDir = path.resolve(PRIVATE_SIX_MKDOCS_DIR);
    const requestedPath = path.resolve(mkdocsDir, `.${event.url.pathname}`);
    if (!requestedPath.startsWith(mkdocsDir + path.sep)) {
        return resolve(event);
    }

    let requestedStat: Stats;
    try {
        requestedStat = await stat(requestedPath);
    } catch {
        return resolve(event);
    }

    if (requestedStat.isDirectory() && !event.url.pathname.endsWith('/')) {
        redirect(308, `${event.url.pathname}/`);
    }
    const filePath = requestedStat.isDirectory() ? path.join(requestedPath, 'index.html') : requestedPath;
    try {
        let file: Buffer<ArrayBuffer> | string = await readFile(filePath);
        if (filePath.endsWith('downloads.json')) {
            try {
                file = await enhanceDownloadsJson(file);
            } catch (e) {
                log.error('Failed to enhance downloads.json; serving bare', 'error', e);
            }
        }
        if (ASSET_FILE_TYPES.some((ext) => filePath.endsWith(ext)) || path.basename(filePath).indexOf('.') === -1) {
            try {
                await incDownloadCount(path.basename(filePath));
            } catch (e) {
                log.error('Failed to increment download count', 'error', e);
                error(502, 'Bad Gateway');
            }
        }
        return new Response(
            file,
            {
                headers: {
                    'content-type': mimeType(filePath) ?? 'application/octet-stream'
                }
            }
        );
    } catch {
        return resolve(event);
    }
};


