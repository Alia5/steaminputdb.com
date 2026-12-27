import { describe, expect, it } from 'vitest';
import { appIdFromStoreLink } from './storeLink';

describe('appIdFromStoreLink', () => {
    it.each([
        ['https://store.steampowered.com/app/250900/The_Binding_of_Isaac_Rebirth', '250900'],
        ['https://store.steampowered.com/app/250900/The_Binding_of_Isaac_Rebirth/?snr=1_4_4__100_1', '250900'],
        ['https://store.steampowered.com/app/250900', '250900'],
        ['store.steampowered.com/app/250900/', '250900'],
        ['https://store.steampowered.com/agecheck/app/292030/', '292030'],
        ['https://store.steampowered.com/bundle/232/', undefined],
        ['250900', undefined],
        ['The Binding of Isaac', undefined],
        ['', undefined]
    ])('%s', (text, expected) => {
        expect(appIdFromStoreLink(text)).toBe(expected);
    });
});
