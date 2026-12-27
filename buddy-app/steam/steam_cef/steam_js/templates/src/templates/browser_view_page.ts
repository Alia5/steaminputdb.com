import type { BrowserViewMessage } from '$lib/steam_router';

type BrowserViewMessageCallback = (message: string, args: string) => void;

const siteOrigins: string[] = goTmpl('.SiteOrigins');

if (window === window.top
    && !window.SteamClient
    && siteOrigins.includes(location.origin)
    && navigator.userAgent.includes('Steam Gamepad')
) {
    const callbacks = new Set<BrowserViewMessageCallback>();

    window.__sidb_message_from_parent = ({ message, args }: BrowserViewMessage) => {
        callbacks.forEach((callback) => callback(message, args));
    };

    Object.assign(window, {
        SteamClient: {
            BrowserView: {
                PostMessageToParent: (message: string, args: string) => {
                    window.__sidb_post_message?.(JSON.stringify({ message, args }));
                },
                RegisterForMessageFromParent: (callback: BrowserViewMessageCallback) => {
                    callbacks.add(callback);
                    return {
                        unregister: () => {
                            callbacks.delete(callback);
                        }
                    };
                }
            }
        }
    });

    window.dispatchEvent(new Event('sidb:steamclient'));
}
