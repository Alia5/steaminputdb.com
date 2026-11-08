import { clientWithSvelteFetch } from '#lib/api/client';
import { log } from '#lib/log';
import { PUBLIC_API_BASE_URL_LOCAL } from '$app/env/public';
import { error } from '@sveltejs/kit';
import type { Actions } from './$types';


export const actions = {
    logout: async ({ request, cookies, fetch, url  }) => {
        const formData = await request.formData();
        if (formData.get('delete-data') === 'true') {

            const token = cookies.get('token');
            if (!token) {
                error(401, 'No token');
            }
            const [, jwtPayload] = token.split('.');
            if (!jwtPayload) {
                error(401, 'Invalid token');
            }
            const steamId = JSON.parse(Buffer.from(jwtPayload, 'base64url').toString()).sub as string;

            log.info(
                'Deleting user data',
                'userId',steamId,
                'includeReports', formData.get('include-reports')
            );
            const client = clientWithSvelteFetch(fetch, PUBLIC_API_BASE_URL_LOCAL);
            const r = await client.DELETE('/v1/user/{userID}', {
                headers: {
                    cookie: `token=${token}`
                },
                params: {
                    path: {
                        userID: steamId
                    },
                    query: {
                        includeReports: formData.get('include-reports') === 'true'
                    }
                }
            });
            if (r.error) {
                error(
                    r.error.status || 502,
                    r.error.title || 'Failed to complete search',
                    {
                        ...r.error
                    });
            }
        }

        cookies.delete('token', { path: '/' });
        const tld = url.hostname.split('.').slice(-2).join('.');
        cookies.set('token', '', {
            path: '/',
            domain: `${tld}`,
            httpOnly:  true,
            secure:  true,
            sameSite: 'lax',
            expires: undefined,
            maxAge: 1
        });
    }
} satisfies Actions;


// import { resolve } from '$app/paths';
// import { redirect, type RequestHandler } from '@sveltejs/kit';

// export const GET: RequestHandler = async (event) => {
//     event.cookies.delete('token', { path: '/' });

//     const tld = event.url.hostname.split('.').slice(-2).join('.');
//     event.cookies.set('token', '', {
//         path: '/',
//         domain: `${tld}`,
//         httpOnly:  true,
//         secure:  true,
//         sameSite: 'lax',
//         expires: undefined,
//         maxAge: 1
//     });

//     throw redirect(303, resolve('/'));
// };
