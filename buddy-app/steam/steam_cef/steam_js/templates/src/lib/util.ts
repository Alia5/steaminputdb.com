export const clone = <T,>(obj: T): T => JSON.parse(JSON.stringify(obj));

// __SIDB_STYLE_IDS__ is filled in by vite.config.ts
export const removeStyles = () => {
    document.querySelectorAll('style:is(__SIDB_STYLE_IDS__)').forEach((style) => style.remove());
};
