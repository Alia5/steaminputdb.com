const SIDB_URL = 'https://steaminputdb.com';

export const sidbURLForCurrentApp = () => {
    try {
        const appIdPath: string = window.opener.SteamUIStore.ActiveWindowInstance.m_locationPathname;
        const appId = Number.parseInt(
            appIdPath.split('/').find((p) => Number.isInteger(Number.parseInt(p, 10))) ?? '0',
            10
        );
        const details = window.opener.appDetailsStore.m_mapAppData?.get(appId)?.details;
        const app = details?.strShortcutExe
            ? encodeURIComponent(details.strDisplayName)
            : appId;
        return `${SIDB_URL}/app/${app}?buddy-app=enabled`;
    } catch (e) {
        console.error('SIDB: failed to get current app', e);
        return `${SIDB_URL}/config/search?buddy-app=enabled`;
    }
};
