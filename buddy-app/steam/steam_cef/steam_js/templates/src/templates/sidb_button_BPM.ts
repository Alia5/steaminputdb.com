import { injectSvelteComponent } from '$lib/inject_svelte_component/svelteInjector';
import type { SteamRouter } from '$lib/steam_router';
import { mount } from 'svelte';
import SidbBPMButton from '../components/sidb_button_bpm.svelte';

const APP_PAGE_PATH = /^\/library\/app\/\d+/;

const findContainer = () => {
    const mainWindow = (window.opener.SteamUIStore as SteamRouter).WindowStore.GamepadUIMainWindowInstance;
    if (!APP_PAGE_PATH.test(mainWindow?.m_locationPathname ?? '')) {
        return undefined;
    }
    const icons = document.querySelectorAll('.SVGIcon_BigPicture');
    return [...(icons.length ? icons : document.querySelectorAll('path[d^="M33 20.38V15.62"]'))]
        .map((icon) => icon.closest('[role="button"]')?.parentElement?.parentElement)
        .filter((container) => !!container)
        .pop();
};

__INJECT_RETURN = (() => {
    window.__sidb_uimod_button_bpm_cleanup?.();
    injectSvelteComponent(
        'button_bpm',
        findContainer,
        (container: HTMLElement) => mount(SidbBPMButton,
            {
                target: container,
                anchor: container.children[1],
                props: {
                    steamClasses: container.querySelector('[role="button"]')?.className
                }
            }));
})();
