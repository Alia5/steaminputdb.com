import hljs from 'highlight.js';

export const registerVDFLang = () => {
    hljs.registerLanguage('vdf', (hl) => {
        const QUOTED_VALUE = {
            className: 'string',
            begin: /"/,
            end: /"/,
            contains: [{ begin: /\\./ }],
            endsParent: true
        };

        // Unquoted value (e.g., 1, true, [$WIN32])
        const UNQUOTED_VALUE = {
            className: 'string',
            begin: /[^\s"{}\[\]\/]+/,
            endsParent: true
        };

        // Numeric value
        const NUMBER_VALUE = {
            className: 'number',
            begin: /-?\d+(\.\d+)?(?=\s|$|\/\/)/,
            endsParent: true
        };

        const VALUE_SLOT = {
            begin: /[ \t]+/,
            end: /(?=\n|$)/,
            contains: [
                {
                    className: 'symbol',
                    begin: /\[!?\$[A-Za-z0-9_]+\]/
                },
                NUMBER_VALUE,
                QUOTED_VALUE,
                UNQUOTED_VALUE
            ]
        };

        const KEY_OR_HEADER = {
            begin: /(?="[^\n"]*"|[A-Za-z0-9_.-]+)/,
            end: /(?=\s*\{|\r?\n|$)/,
            contains: [
                {
                    className: 'attr',
                    begin: /"([^"\\]|\\.)*"|[A-Za-z0-9_.-]+/,
                    starts: VALUE_SLOT
                }
            ]
        };

        return {
            name: 'Valve Data Format',
            aliases: ['vdf', 'keyvalues', 'kv', 'res', 'vmt'],
            contains: [
                hljs.C_LINE_COMMENT_MODE,
                {
                    className: 'meta',
                    begin: /#(include|base)\b/,
                    end: /$/
                },
                {
                    className: 'symbol',
                    begin: /\[!?\$[A-Za-z0-9_]+\]/
                },
                KEY_OR_HEADER
            ]
        };
    });
};
