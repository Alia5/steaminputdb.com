export const getModUrlName = (url: string) => {
    if (url.toLowerCase().includes('steamcommunity.com')) {
        return 'Steam Workshop';
    }
    if (url.toLowerCase().includes('nexusmods.com')) {
        return 'Nexus Mods';
    }
    if (url.toLowerCase().includes('github.com')) {
        return 'GitHub';
    }
    if (url.toLowerCase().includes('gitlab')) {
        return 'GitLab';
    }
    if (url.toLowerCase().includes('moddb')) {
        return 'Mod DB';
    }
    if (url.toLowerCase().includes('codeberg')) {
        return 'Codeberg';
    }
    try {
        const parsed = new URL(url);
        return (parsed.hostname + parsed.pathname + parsed.search).replace(/^www\./, '');
    } catch {
        return url.replaceAll(/http(s)?:\/\/(www\.)?/g, '');
    }
};


export const getModHostNameNice = (url: string) => {
    const name = getModUrlName(url);
    try {
        const host = new URL(url).hostname.replace(/^www\./, '');
        return name.startsWith(host) ? host : name;
    } catch {
        return name.split('/')[0];
    }
};
