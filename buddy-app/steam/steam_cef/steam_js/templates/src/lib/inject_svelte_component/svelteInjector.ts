/* eslint-disable @typescript-eslint/no-explicit-any */
import type { React as ReactModule } from '$lib/steam_react';
import { removeStyles } from '$lib/util';
import { unmount } from 'svelte';

export type FindContainerFunc = () => Element | Element[] | null | undefined;
export type Mounter = (container: HTMLElement) => Record<string, any>;

export const createSvelteRoot = (React: ReactModule, mounter: Mounter) => {
    const rootRef = (target: HTMLElement | null) => {
        if (!target) {
            return;
        }
        const component = mounter(target);
        return () => {
            unmount(component).catch((e) => {
                console.error(e);
            });
        };
    };
    return React.createElement(() => React.createElement('div', {
        ref: rootRef
    }), {});
};

interface MountedComponent {
    container: Element;
    component: Record<string, any>;
}


export const injectSvelteComponent = (id: string, findContainer: FindContainerFunc, mounter: Mounter, stable = true, override = false) => {
    if ((window as Record<string, any>)[`__sidb_uimod_${id}_cleanup`] || (window as Record<string, any>)[`__sidb_uimod_${id}_observer`]) {
        if (override) {
            if ((window as Record<string, any>)[`__sidb_uimod_${id}_cleanup`]) {
                (window as Record<string, any>)[`__sidb_uimod_${id}_cleanup`]();
            }
            if ((window as Record<string, any>)[`__sidb_uimod_${id}_observer`]) {
                (window as Record<string, any>)[`__sidb_uimod_${id}_observer`].disconnect();
                delete (window as Record<string, any>)[`__sidb_uimod_${id}_observer`];
            }
        } else {
            return;
        }
    }

    const mounted: (MountedComponent | undefined)[] = [];
    const tryMount = () => {
        try {
            const found = findContainer();
            const containers = Array.isArray(found) ? found : [found];
            mounted.forEach((entry, idx) => {
                if (!entry || entry.container === containers[idx]) {
                    return;
                }
                mounted[idx] = undefined;
                unmount(entry.component).catch((e) => console.error(e));
            });
            containers.forEach((container, idx) => {
                if (!container || mounted[idx]) {
                    return;
                }
                mounted[idx] = {
                    container,
                    component: mounter(container as HTMLElement)
                };
            });
        } catch (e) {
            console.error(e);
        }
    };
    tryMount();
    if (stable) {
        const observer = new MutationObserver(tryMount);
        observer.observe(document.body, { childList: true, subtree: true });
        (window as Record<string, any>)[`__sidb_uimod_${id}_observer`] = observer;
        (window as Record<string, any>)[`__sidb_uimod_${id}_cleanup`] = () => {
            try {
                observer.disconnect();
                delete (window as Record<string, any>)[`__sidb_uimod_${id}_observer`];
                delete (window as Record<string, any>)[`__sidb_uimod_${id}_cleanup`];
                mounted.forEach((entry, idx) => {
                    if (!entry) {
                        return;
                    }
                    mounted[idx] = undefined;
                    unmount(entry.component).catch((e) => console.error(e));
                });
                removeStyles();
            } catch (e) {
                console.error(e);
            }
        };
    }
};
