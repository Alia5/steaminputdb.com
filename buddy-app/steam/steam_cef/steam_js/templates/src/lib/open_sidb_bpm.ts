import { sidbURLForCurrentApp } from '$lib/open_sidb';
import { findJSModuleExport } from '$lib/steam_react';
import { BrowserInputSupport, type BrowserInputSupportLevel, controllerButtonToHID, type SteamRouter } from '$lib/steam_router';

const steamRouter = findJSModuleExport<SteamRouter>((e) => e.Navigate && e.NavigationManager);
if (!steamRouter) {
    console.error('Router not found');
}

let oskPrimed = false;

const setGameInputSupportLevel = (raw: string, router: SteamRouter) => {
    const level = Math.min(
        Math.max(Number.parseInt(raw, 10), BrowserInputSupport.PageUnloading),
        BrowserInputSupport.Full
    ) as BrowserInputSupportLevel;
    router.WindowStore.GamepadUIMainWindowInstance
        .m_StoreBrowser.m_gamepadBridge
        .SetGameInputSupportLevel(level, 'sidb');
};

const setFooterPrompts = (encoded: string, router: SteamRouter) => {
    const map = JSON.parse(decodeURIComponent(encoded));
    router.WindowStore.GamepadUIMainWindowInstance
        .m_FooterStore.m_Instance
        .m_ActionDescriptionStore.SetActionsFromMap(map);
};

const sidbActions: Record<string, (payload: string, router: SteamRouter) => void> = {
    SetGameInputSupportLevel: setGameInputSupportLevel,
    SetFooterPrompts: setFooterPrompts,
    PrimeOSK: () => { oskPrimed = true; }
};

const handleSteamURLCallback = (
    router: SteamRouter
) => (cb_url: string) => {
    const sidbMatch = cb_url.match(/^steam:\/\/sidb\/(\w+)(?:\/(.+))?$/);
    if (sidbMatch) {
        const [, action, payload] = sidbMatch;
        sidbActions[action!]?.(payload!, router);
        return;
    }
    if (cb_url.includes('https://store.steampowered.com')) {
        router.WindowStore.GamepadUIMainWindowInstance.NavigateToSteamWeb!(
            'http' + cb_url.split('http').pop(), 'sidb', true
        );
    }
};

const registerControllerForwarding = (
    Router: SteamRouter
) => {
    const unreg: { unregister: () => void } | null = SteamClient.Input.RegisterForControllerInputMessages(
        (_idx: number, button: number, pressed: boolean) => {
            const url = Router.WindowStore.GamepadUIMainWindowInstance.m_StoreBrowser
                .m_URL;
            if (!url?.includes('steaminput')
                && !url?.includes('localhost:5173')
            ) {
                return;
            }

            if ((
                Router.WindowStore.GamepadUIMainWindowInstance
                    .m_StoreBrowser.m_gamepadBridge.m_NavigationController
                    ?.m_ActiveContext?.m_activeBrowserView)
                    !== 'MainBrowser'
            ) {
                return;
            }

            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            if ((Router.WindowStore.GamepadUIMainWindowInstance as any)
                .m_VirtualKeyboardManager?.IsShowingVirtualKeyboard?.m_currentValue) {
                return;
            }

            if (pressed && button !== 0) {
                oskPrimed = false;
            }
            if (button === 0 && pressed && oskPrimed) {
                oskPrimed = false;
                try {
                    // eslint-disable-next-line @typescript-eslint/no-explicit-any
                    (Router.WindowStore.GamepadUIMainWindowInstance.m_StoreBrowser as any)
                        .m_refKeyboard?.ShowVirtualKeyboard();
                } catch (e) {
                    console.error('Failed to open OSK', e);
                }
                return;
            }

            const hids = controllerButtonToHID[button];
            if (hids !== undefined) {
                if (hids.length > 1) {
                    if (pressed) {
                        hids.forEach((hid) => {
                            window.opener.SteamClient.Input.ControllerKeyboardSetKeyState!(hid, true);
                            window.opener.SteamClient.Input.ControllerKeyboardSetKeyState!(hid, false);
                        });
                    }
                } else {
                    window.opener.SteamClient.Input.ControllerKeyboardSetKeyState!(hids[0]!, pressed);
                }
            }
            if (button === 1 && pressed) {
                if (Router.WindowStore.GamepadUIMainWindowInstance.m_StoreBrowser.m_fnGoBackOverride) {
                    if (Router.WindowStore.GamepadUIMainWindowInstance.m_StoreBrowser.m_fnGoBackOverride()) {
                        setTimeout(() => {
                            if (!Router.WindowStore.GamepadUIMainWindowInstance.m_StoreBrowser.m_fnGoBackOverride && unreg) {
                                unreg.unregister();
                                window.__sidbGamepadCallbackClean = undefined;
                            }
                        }, 1000);
                    }
                } else if (Router.WindowStore.GamepadUIMainWindowInstance.m_StoreBrowser.m_bCanGoBackward) {
                    Router.WindowStore.GamepadUIMainWindowInstance.m_StoreBrowser.m_browserView.GoBack();
                }
            }
        }
    );
    if (window.__sidbGamepadCallbackClean) {
        window.__sidbGamepadCallbackClean.unregister?.();
        window.__sidbGamepadCallbackClean = undefined;
    }
    window.__sidbGamepadCallbackClean = unreg;
};

export const unregisterControllerForwarding = () => {
    window.__sidbGamepadCallbackClean?.unregister?.();
    window.__sidbGamepadCallbackClean = undefined;
};

const steamWebOpener = (Router: SteamRouter) => {
    const mainWindow = Router.WindowStore.GamepadUIMainWindowInstance;
    if (!mainWindow.NavigateToSteamWeb) {
        return undefined;
    }

    return (url: string) => {
        try {
            mainWindow.NavigateToSteamWeb!(url, 'sidb', true);
            setGameInputSupportLevel(String(BrowserInputSupport.Full), Router);
            mainWindow.m_StoreBrowser.m_browserView.on('finished-request', () => {
                setTimeout(() => {
                    window.opener.SteamClient.Window.SetKeyFocus(false);
                    mainWindow.m_StoreBrowser.m_browserView.SetFocus(true);
                    window.opener.SteamClient.Input.SetWebBrowserActionset!(true);

                    setGameInputSupportLevel(String(BrowserInputSupport.Full), Router);
                    mainWindow.m_FooterStore.m_Instance
                        .m_ActionDescriptionStore.SetActionsFromMap({ 0: 'Select', 1: 'Back' });
                }, 1000);
            });
            registerControllerForwarding(Router);
            mainWindow.m_StoreBrowser.m_browserView.SetSteamURLCallback(handleSteamURLCallback(Router));
        } catch (e) {
            console.error('SIDB: opening in Steam browser failed, falling back', e);
            (window.opener.open ?? window.open)(url);
        }
    };
};

export const openSidbBPM = () => {
    const openFn = (steamRouter && steamWebOpener(steamRouter)) ?? window.opener.open ?? window.open;
    openFn(sidbURLForCurrentApp());
};
