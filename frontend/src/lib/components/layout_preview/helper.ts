import type { ControllerGroup, GroupSettings } from './config.types';
import {
    defaultGyroButtonBits,
    gyroButtonFlagOverrides,
    gyroButtonFlags,
    legacyGyroButtonBits,
    niceInputMap
} from './const';
export const niceInputName = (input?: string) => {
    const [type, key] = input?.split(' ') ?? [];
    if (!key || !type) {
        return input;
    }
    const strippedKey = key.replace(
        /^(?:LEFT_)?(.)(.*)/,
        (_, a, b) => a + b.toLowerCase()
            .replace(
                /_([a-z])/g,
                (__: unknown, c: string) => c.toUpperCase()
            )
    );

    const keyLabel = (niceInputMap as Record<string, string>)[key] ?? strippedKey;


    const buttons = [
        keyLabel,
        (niceInputMap as Record<string, string>)[type] ?? type
    ].join(' ');

    if (type === 'xinput_button') {
        const isABXY = ['A', 'B', 'X', 'Y'].includes(key.toUpperCase());
        return isABXY ? `${keyLabel} Button` : keyLabel;
    }

    return buttons;
};

export const mergeLayerInputs = (
    layerGroups: { group: ControllerGroup; binding: string }[],
    parentGroups: { group: ControllerGroup; binding: string }[]
): { group: ControllerGroup; binding: string }[] => layerGroups.map((entry) => {
    if (entry.binding.includes('modeshift')) {
        return entry;
    }
    const parentActive = parentGroups.find((pg) => !pg.binding.includes('modeshift'));
    if (!parentActive) {
        return entry;
    }
    const { group } = entry;
    const parent = parentActive.group;
    return {
        ...entry,
        group: {
            ...group,
            inputs: parent.inputs ? { ...parent.inputs, ...group.inputs } : group.inputs,
            settings: parent.mode === group.mode
                ? { ...parent.settings, ...group.settings }
                : group.settings
        }
    };
});

const parseUint = (value: unknown): bigint | undefined => {
    const str = String(value ?? '').trim();
    return /^\d+$/.test(str) ? BigInt(str) : undefined;
};

const maskToBits = (mask: bigint): number[] => {
    const bits: number[] = [];
    for (let i = 0; i < 64; i++) {
        if (mask & (1n << BigInt(i))) {
            bits.push(i);
        }
    }
    return bits;
};

/** Glyph names of the buttons controlling the gyro; empty if the gyro is always on */
export const getGyroButtons = (
    settings: GroupSettings | undefined,
    controllerType: string
): string[] => {
    const mask = parseUint(settings?.gyro_ratchet_button_mask);
    const legacy = parseUint(settings?.gyro_button);
    let bits = defaultGyroButtonBits[controllerType] ?? [];
    if (mask !== undefined) {
        bits = maskToBits(mask);
    } else if (legacy !== undefined) {
        const legacyBits = legacyGyroButtonBits[Number(legacy)];
        if (!legacyBits) {
            return [`Unknown (${legacy})`];
        }
        bits = legacyBits;
    }
    return bits.map((bit) => gyroButtonFlagOverrides[controllerType]?.[bit]
        ?? gyroButtonFlags[bit]
        ?? `Unknown (bit ${bit})`);
};
