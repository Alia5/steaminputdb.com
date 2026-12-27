import type { BrowserViewMessage, GamepadBridgePostMessage, SteamBrowser, SteamRouter } from '$lib/steam_router';

const siteOrigins: string[] = goTmpl('.SiteOrigins');

const showsSite = (browser?: SteamBrowser | null) => siteOrigins.some(
    (origin) => browser?.DisplayURL?.startsWith(`${origin}/`)
);

const siteBrowser = () => {
    const mainWindow = (window.opener.SteamUIStore as SteamRouter).WindowStore.GamepadUIMainWindowInstance;
    return [
        mainWindow?.m_HeaderStore?.GetCurrentBrowserAndBackstack?.().browser,
        mainWindow?.m_StoreBrowser
    ].find(showsSite);
};

let hooked: GamepadBridgePostMessage | undefined;

const unhook = () => {
    if (hooked) {
        Reflect.deleteProperty(hooked, 'PostMessage');
    }
    hooked = undefined;
};

const hook = (browser: SteamBrowser) => {
    const bridge = browser.m_gamepadBridge.m_postMessage;
    if (bridge === hooked) {
        return;
    }
    unhook();
    const postMessage = bridge.PostMessage;
    bridge.PostMessage = (message) => {
        if (!showsSite(browser)) {
            postMessage.call(bridge, message);
            return;
        }
        window.__sidb_post_message?.(JSON.stringify({
            message: 'GamepadInput',
            args: JSON.stringify(message)
        }));
    };
    hooked = bridge;
};

window.__sidb_browser_view_cleanup?.();
window.__sidb_browser_view_cleanup = () => {
    unhook();
    window.__sidb_message_from_page = undefined;
    window.__sidb_browser_view_cleanup = undefined;
};

window.__sidb_message_from_page = ({ message, args }: BrowserViewMessage) => {
    const browser = siteBrowser();
    if (!browser) {
        return;
    }
    hook(browser);
    browser.m_gamepadBridge.m_postMessage.OnMessage(message, args);
    browser.m_virtualKeyboardHost.OnMessage(message, args);
};
