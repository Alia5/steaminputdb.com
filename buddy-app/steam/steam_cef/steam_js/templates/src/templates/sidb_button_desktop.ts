import { injectSvelteComponent } from '$lib/inject_svelte_component/svelteInjector';
import { mount } from 'svelte';
import DesktopButton from '../components/sidb_button_desktop.svelte';

const findContainers = () => [...document.querySelectorAll('.SVGIcon_Settings')]
    .map((icon) => icon.parentElement?.parentElement?.parentElement)
    .filter((container) => !!container?.children[1]) as HTMLElement[];

__INJECT_RETURN = ((useSteamBrowser: boolean) => {
    const openUrl = (url: string) => {
        if (useSteamBrowser) {
            window.opener.SteamUIStore.ActiveWindowInstance.m_Navigator.SteamWebTab(url);
            return;
        }
        open(url);
    };

    injectSvelteComponent(
        'button_desktop',
        findContainers,
        (container: HTMLElement) => mount(DesktopButton, {
            target: container,
            anchor: container.children[container.children.length >= 4 ? 2 : 1],
            props: {
                steamClasses: container.children[1]?.className ?? '',
                openUrl
            }
        }),
        true,
        true
    );
})(goTmpl('.UseSteamBrowser'));
