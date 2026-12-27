export const appIdFromStoreLink = (text: string) =>
    text.match(/store\.steampowered\.com\/(?:agecheck\/)?app\/(\d+)/i)?.[1];
