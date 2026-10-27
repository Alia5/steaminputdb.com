import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
    PRIVATE_SIX_HOSTNAME: { static: true },
    PRIVATE_SIX_MKDOCS_DIR: { static: true },
    PUBLIC_API_BASE_URL_LOCAL: { public: true, static: true },
    PUBLIC_LOG_LEVEL: { public: true, static: true },
    PUBLIC_API_BASE_URL: { public: true, static: true },
    PUBLIC_API_SERVER_URL: { public: true, static: true },
    PUBLIC_DEV: { public: true, static: true }
});
