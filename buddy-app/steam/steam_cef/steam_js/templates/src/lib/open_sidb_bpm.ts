import { sidbURLForCurrentApp } from '$lib/open_sidb';
import { findJSModuleExport } from '$lib/steam_react';
import type { SteamRouter } from '$lib/steam_router';

const steamRouter = findJSModuleExport<SteamRouter>((e) => e.Navigate && e.NavigationManager);
if (!steamRouter) {
    console.error('Router not found');
}

export const openSidbBPM = () => {
    const url = sidbURLForCurrentApp();
    const mainWindow = steamRouter?.WindowStore.GamepadUIMainWindowInstance;
    if (!mainWindow?.NavigateToSteamWeb) {
        (window.opener.open ?? window.open)(url);
        return;
    }
    mainWindow.NavigateToSteamWeb(url);
};
