import type { paths } from '#lib/api/openapi';
import '@poppanator/sveltekit-svg/dist/svg.d.ts';
import 'unplugin-fonts/client';
import 'unplugin-icons/types/svelte';


// See https://svelte.dev/docs/kit/types#app.d.ts
// for information about these interfaces
declare global {
    namespace App {
        interface Error {
            message: string;
            err?: unknown;
            [key: string]: unknown;
        }
        // interface Locals {}
        interface PageData {
            steamId?: string;
            theme?: 'light' | 'dark';
            userInfo?: paths['/v1/steam/userinfo']['get']['responses']['200']['content']['application/json'];
        }
        // interface PageState {}
        // interface Platform {}
    }
}

export { };

