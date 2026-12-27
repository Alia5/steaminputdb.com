export const STEAM_CLIENT_EVENT = 'sidb:steamclient';

const GAMEPAD_INPUT = 'GamepadInput';
const VIRTUAL_KEYBOARD_MESSAGE = 'VirtualKeyboardMessage';

export const SteamGamepadButton = {
    OK: 1,
    CANCEL: 2,
    SECONDARY: 3,
    OPTIONS: 4,
    DIR_UP: 9,
    DIR_DOWN: 10,
    DIR_LEFT: 11,
    DIR_RIGHT: 12
} as const;

const GameInputSupport = {
    Full: 4
} as const;

interface ForwardedGameEventDetail {
    type: 'ForwardedGameEventDetail';
    data: {
        event: 'vgp_onbuttondown' | 'vgp_onbuttonup';
        details: {
            button: number;
            source: number;
            is_repeat?: boolean;
        };
    };
}

type SteamMessage = ForwardedGameEventDetail | { type: 'TakeFocus' };

interface SteamBrowserView {
    PostMessageToParent: (message: string, args: string) => void;
    RegisterForMessageFromParent: (
        callback: (message: string, args: string) => void
    ) => { unregister: () => void };
}

declare global {
    interface Window {
        SteamClient?: {
            BrowserView?: SteamBrowserView;
        };
    }
}

const postGamepadInput = (type: string, data?: unknown) => {
    window.SteamClient?.BrowserView?.PostMessageToParent(GAMEPAD_INPUT, JSON.stringify({ type, data }));
};

export const showSteamKeyboard = () => {
    window.SteamClient?.BrowserView?.PostMessageToParent(
        VIRTUAL_KEYBOARD_MESSAGE,
        JSON.stringify({ type: VIRTUAL_KEYBOARD_MESSAGE, message: 'ShowVirtualKeyboard' })
    );
};

export const registerForSteamGamepad = (
    onButtonDown: (button: number, isRepeat: boolean) => boolean
) => {
    const registration = window.SteamClient?.BrowserView?.RegisterForMessageFromParent((message, args) => {
        if (message !== GAMEPAD_INPUT) {
            return;
        }
        const received = JSON.parse(args) as SteamMessage;
        if (received.type !== 'ForwardedGameEventDetail' || received.data.event !== 'vgp_onbuttondown') {
            return;
        }
        const { button, is_repeat } = received.data.details;
        if (!onButtonDown(button, !!is_repeat)) {
            postGamepadInput('ButtonPressed', { button });
        }
    });
    if (!registration) {
        return undefined;
    }

    const onPageHide = () => postGamepadInput('PageUnloading');
    window.addEventListener('pagehide', onPageHide);

    postGamepadInput('GameInputState', { support: GameInputSupport.Full, source: 'sidb' });
    postGamepadInput('UpdateActionDescriptions', {
        descriptions: {
            [SteamGamepadButton.OK]: 'Select',
            [SteamGamepadButton.CANCEL]: 'Back'
        }
    });

    return () => {
        registration.unregister();
        window.removeEventListener('pagehide', onPageHide);
    };
};
