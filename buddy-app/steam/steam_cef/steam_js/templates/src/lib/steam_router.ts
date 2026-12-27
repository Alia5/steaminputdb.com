export interface BrowserViewMessage {
    message: string;
    args: string;
}

export interface GamepadBridgePostMessage {
    PostMessage: (message: unknown) => void;
    OnMessage: (message: string, args: string) => void;
}

export interface SteamBrowser {
    DisplayURL?: string;
    m_gamepadBridge: {
        m_postMessage: GamepadBridgePostMessage;
    };
    m_virtualKeyboardHost: {
        OnMessage: (message: string, args: string) => void;
    };
}

export interface SteamRouter {
    Navigate: unknown;
    NavigationManager: unknown;
    WindowStore: {
        GamepadUIMainWindowInstance?: {
            NavigateToSteamWeb?: (url: string) => void;
            m_locationPathname: string;
            m_HeaderStore?: {
                GetCurrentBrowserAndBackstack?: () => {
                    browser?: SteamBrowser | null;
                };
            };
            m_StoreBrowser?: SteamBrowser;
        };
    };
}
