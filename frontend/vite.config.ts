// import adapter from '@sveltejs/adapter-static';
import { external_links } from '@mdsvex/plugin-external-links';
import svg from '@poppanator/sveltekit-svg';
import adapter from '@sveltejs/adapter-node';
import { enhancedImages } from '@sveltejs/enhanced-img';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { playwright } from '@vitest/browser-playwright';
import { existsSync } from 'fs';
import { mdsvex, type MdsvexOptions } from 'mdsvex';
import Unfonts from 'unplugin-fonts/vite';
import Icons from 'unplugin-icons/vite';
import { defineConfig } from 'vitest/config';


const chromiumPath = (() =>existsSync('/usr/bin/chromium') ? '/usr/bin/chromium' : undefined
)();

// mdsvex only knows the backslash hard break, not the two trailing spaces
const trailingSpacesHardBreak: NonNullable<MdsvexOptions['parse_plugins']>[number] = {
    name: 'trailing-spaces-hard-break',
    soft_break: {
        parse: (node) => {
            if (node.prev?.type === 'text' && node.prev.text_content.endsWith('  ')) {
                node.type = 'hard_break';
            }
        }
    }
};

const svgoPrefixIndexByPath = new Map<string, number>();
export default defineConfig({
    server: {
        allowedHosts: ['host.docker.internal','steaminputdb.local','dev.local', '*'],
        cors: { origin: '*' }
    },
    build: {
        cssTarget: [
            'chrome123',
            'edge123',
            'firefox120',
            'safari17.5',
            'ios17.5'
        ] /* leave my css alone! */
    },
    plugins: [
        enhancedImages(),
        mdsvex({
            smart_punctuation: true,
            plugins: [external_links({ rel: ['nofollow'], target: '_blank' })],
            parse_plugins: [trailingSpacesHardBreak]
        }),
        sveltekit({
            compilerOptions: { runes: true, experimental: { async: true } },
            // pages: '../backend/frontend/dist',
            // assets: '../backend/frontend/dist',
            // fallback: 'index.html'
            extensions: ['.svelte', '.svx'],
            preprocess: [
                vitePreprocess({ style: true })
            ],
            adapter: adapter({})
        }),

        svg({
            includePaths: [
                './src/static/',
                './src/lib/assets/',
                './src/lib/components/layout_preview/controllers/',
                './src/lib/components/layout_preview/glyphs/'
            ],
            svgoOptions: {
                plugins: [
                    'preset-default',
                    {
                        name: 'prefixIds',
                        params: {
                            delim: '',
                            prefix: (_, info) => {
                                const path = info.path ?? '';
                                if (!svgoPrefixIndexByPath.has(path)) {
                                    svgoPrefixIndexByPath.set(path, svgoPrefixIndexByPath.size);
                                }
                                return `s${svgoPrefixIndexByPath.get(path)}`;
                            }
                        }
                    } as // eslint-disable-next-line @typescript-eslint/no-explicit-any
                    any
                ]
            }
        }),
        Icons({
            compiler: 'svelte',
            autoInstall: true
        }),
        Unfonts({
            google: {
                display: 'block',
                families: [
                    {
                        defer: false,
                        name: 'Noto Sans',
                        styles: 'ital,wdth,wght@0,62.5..100,100..900;1,62.5..100,100..900'
                    },
                    { name: 'Noto Color Emoji', defer: false, styles: 'wght@400' },
                    {
                        name: 'Roboto',
                        defer: false,

                        styles: 'ital,wght@0,400;1,200'
                    }
                ]
            }
        })
    ],
    test: {
        expect: { requireAssertions: true },
        projects: [
            {
                extends: './vite.config.ts',
                test: {
                    name: 'client',
                    browser: {
                        enabled: true,
                        provider: playwright({
                            launchOptions: chromiumPath ? {
                                executablePath: chromiumPath

                            } : {}
                        }),
                        instances: [{ browser: 'chromium', headless: process.env.TEST_SHOW_BROWSER ? false : true }]
                    },
                    include: ['src/**/*.svelte.{test,spec}.{js,ts}'],
                    exclude: ['src/lib/server/**']
                }
            },

            {
                extends: './vite.config.ts',
                test: {
                    name: 'server',
                    environment: 'node',
                    include: ['src/**/*.{test,spec}.{js,ts}'],
                    exclude: ['src/**/*.svelte.{test,spec}.{js,ts}']
                }
            }
        ]
    }
});

