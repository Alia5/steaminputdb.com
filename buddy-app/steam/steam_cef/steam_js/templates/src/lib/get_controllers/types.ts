export interface ControllerInfo {
    strName: string;
    eControllerType: number;
    eControllerStyle: number;
    nXInputIndex: number;
    nControllerIndex: number;
    eRumblePreference: number;
    bWireless: boolean;
    unVendorID: number;
    unProductID: number;
    unCapabilities: bigint | string;
    strFirmwareBuildTime: string;
    strSerialNumber: string;
    strChipID: string;
    flLEDBrightness: number;
    flLEDSaturation: number;
    nTurnOnSound: number;
    nTurnOffSound: number;
    nLEDColorR: number;
    nLEDColorG: number;
    nLEDColorB: number;
    nLStickDeadzone: number;
    nRStickDeadzone: number;
    bHaptics: boolean;
    bSWAntiDrift: boolean;
    bIMUOneEuroFilter: boolean;
    nLHapticStrength: number;
    nRHapticStrength: number;
    flLPadPressureCurve: number;
    flRPadPressureCurve: number;
    bLeftStickTouchDisablesLeftTrackPad: boolean;
    bRightStickTouchDisablesRightTrackPad: boolean;
    ePlayerSlotLEDSetting: number;
    bNintendoLayout: boolean;
    bUseReversedLayout: boolean;
    bUseUniversalFaceButtonGlyphs: boolean;
    flGyroStationaryTolerance: number;
    flAccelerometerStationaryTolerance: number;
    nAuxCapSenseThreshold: number;
    nAuxCapSenseHysteresis: number;
    bRemoteDevice: boolean;
    bBluetooth: boolean;
    vecMacAddrs: string[];
    ucBatteryLevel: number;
    bCharging: boolean;
    bHasTouchscreen: boolean;
}

export interface ControllerStore {
    DoControllerListQuery?: () => Promise<unknown>;
    m_controllerList?: ControllerInfo[];
    [mobxAdministration: symbol]: {
        values_?: Map<string, {
            observe_?: (listener: () => void) => () => void;
        }>;
    } | undefined;
}

declare global {
    interface Window {
        ControllerStore?: ControllerStore & { prototype?: ControllerStore };
    }
}
