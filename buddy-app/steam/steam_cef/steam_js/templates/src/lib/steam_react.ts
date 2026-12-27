export interface React {
    createElement: (type: unknown, props: unknown, ...children: unknown[]) => HTMLElement;
    useState: <S>(initialState: S) => [S, (value: S) => void];
}

export interface ReactDOM {
    createPortal: (children: unknown, container: HTMLElement, key: string) => HTMLElement;
    flushSync: (update: () => void) => void;
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type Render = (...args: any[]) => any;

export interface ReactFiber {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    type: any;
    elementType: unknown;
    key: string | null;
    index: number;
    lanes: number;
    childLanes: number;
    memoizedProps: object;
    return: ReactFiber | null;
    stateNode?: {
        forceUpdate?: () => void;
        render?: Render;
    };
    alternate?: ReactFiber;
}


const REACT_SYNC_UPDATE_PRIORITY = 2;

const JS_MODULE_URL = /\/(chunk~[0-9a-f]+|library)\.js\?contenthash=/;
const importJSModule = new (window.opener ?? window).Function('url', 'return import(url)');

// eslint-disable-next-line @typescript-eslint/no-explicit-any
const jsModules: any[] = await Promise.all(
    [...new Set<string>(
        (window.opener ?? window).performance.getEntriesByType('resource').map(
            (resource: PerformanceResourceTiming) => resource.name
        )
    )].filter(
        (url) => JS_MODULE_URL.test(url)
    ).map(
        (url) => importJSModule(url)
    )
);


// eslint-disable-next-line @typescript-eslint/no-explicit-any
let instantiatedModules: any[] | undefined;

const modules = () => {
    if (instantiatedModules) {
        return instantiatedModules;
    }
    instantiatedModules = jsModules.flatMap(
        (jsModule) => [
            jsModule,
            ...Object.values(jsModule).flatMap(
                (exported) => {
                    try {
                        return typeof exported === 'function' && String(exported).includes('{exports:{}}).exports')
                            ? [exported()].filter(Boolean)
                            : [];
                    } catch {
                        return [];
                    }
                }
            )
        ]
    );
    return instantiatedModules;
};


// eslint-disable-next-line @typescript-eslint/no-explicit-any
export const findJSModule = <T>(filter: (m: any) => boolean) => modules()
    .flatMap(
        (m) => [m.default, m]
    )
    .find(
        (candidate) => candidate && filter(candidate)
    ) as T | undefined;

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export const findJSModuleExport = <T>(filter: (m: any) => boolean) => {
    let found: T | undefined;
    modules()
        .flatMap(
            (m) => [m.default, m]
        )
        .some(
            (mod) => typeof mod === 'object' && mod && Object.keys(mod).some(
                (key) => {
                    try {
                        found = mod[key] && filter(mod[key]) ? mod[key] : undefined;
                    } catch {
                        found = undefined;
                    }
                    return found !== undefined;
                }
            )
        );
    return found;
};

const STEAM_APP_CHUNK_URL_REGEX = /\((https:[^\s)]+\.js\?contenthash=[\w-]+):\d+:\d+\)/;

export const evaluateInSteamAppChunk = <T>(expr?: string): T | undefined => {
    if (!expr) {
        return undefined;
    }
    const steamWindow = window.opener ?? window;
    debug(
        steamWindow.App.BFinishedInitBeforeLogin,
        `(window.__sidb_steam_app_chunk_evaluated = ${expr}, false)`
    );
    steamWindow.App.BFinishedInitBeforeLogin();
    undebug(steamWindow.App.BFinishedInitBeforeLogin);
    const evaluated = steamWindow.__sidb_steam_app_chunk_evaluated;
    delete steamWindow.__sidb_steam_app_chunk_evaluated;
    return evaluated;
};

export const fetchSteamAppChunkSource = async () => {
    const steamAppChunkURL = STEAM_APP_CHUNK_URL_REGEX.exec(
        evaluateInSteamAppChunk<string>('new Error().stack') ?? ''
    )?.[1];
    if (!steamAppChunkURL) {
        throw new Error('SteamApp chunk URL not found');
    }
    return (await fetch(steamAppChunkURL)).text();
};

export const getReactFiber = (
    el: HTMLElement
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
) => (el as any)?.[
    Object.keys(el).find((k) => k.startsWith('__reactFiber')) || ''
] as ReactFiber | undefined;

const markPendingSyncUpdate = (fiber: ReactFiber | null, field: 'lanes' | 'childLanes') => {
    if (!fiber) {
        return;
    }
    [fiber, fiber.alternate].forEach(
        (version) => {
            if (version) {
                version[field] |= REACT_SYNC_UPDATE_PRIORITY;
            }
        }
    );
    markPendingSyncUpdate(fiber.return, 'childLanes');
};

export const rerender = (fiber: ReactFiber, hasRendered: () => boolean) => {
    const reactDOM = findJSModule<ReactDOM>((m) => m.createPortal && m.flushSync);
    if (!reactDOM) {
        console.error('ReactDOM not found');
        return;
    }
    markPendingSyncUpdate(fiber, 'lanes');
    [fiber, fiber.alternate].forEach(
        (version) => {
            if (version) {
                version.memoizedProps = {};
            }
        }
    );

    const forceUpdateFrom = (ancestor: ReactFiber | null) => {
        if (!ancestor || hasRendered()) {
            return;
        }
        if (ancestor.stateNode?.forceUpdate) {
            reactDOM.flushSync(
                () => ancestor.stateNode!.forceUpdate!()
            );
        }
        forceUpdateFrom(ancestor.return);
    };
    forceUpdateFrom(fiber.return);
};

export const replaceFiberType = (fiber: ReactFiber, render: (orig: Render, args: unknown[]) => unknown) => {
    let replaced = true;
    if (fiber.type.prototype?.isReactComponent) {
        const component = fiber.stateNode;
        const origRender = component?.render;
        if (!component || !origRender || !component.forceUpdate) {
            return null;
        }
        const patchedRender = function (this: unknown, ...args: unknown[]) {
            if (!replaced) {
                return origRender.apply(this, args);
            }
            return render((...origArgs) => origRender.apply(this, origArgs), args);
        };
        component.render = patchedRender;
        component.forceUpdate();
        return () => {
            replaced = false;
            if (component.render === patchedRender) {
                component.render = origRender;
            }
            component.forceUpdate?.();
        };
    }

    const orig = fiber.type;
    let hasRendered = false;
    const patchedType = function (this: unknown, ...args: unknown[]) {
        hasRendered = true;
        if (!replaced) {
            return orig.apply(this, args);
        }
        return render((...origArgs) => orig.apply(this, origArgs), args);
    };
    fiber.type = patchedType;
    Object.assign(fiber.type, orig);
    fiber.type.toString = () => orig.toString();
    if (fiber.alternate) {
        fiber.alternate.type = fiber.type;
    }
    rerender(fiber, () => hasRendered);

    return () => {
        replaced = false;
        hasRendered = false;
        rerender(fiber, () => hasRendered);
        if (fiber.type === patchedType) {
            fiber.type = orig;
        }
        if (fiber.alternate?.type === patchedType) {
            fiber.alternate.type = orig;
        }
    };
};

const componentFiberOf = (fiber: ReactFiber | null | undefined): ReactFiber | null | undefined => (
    !fiber || (typeof fiber.type === 'function'
        && Object.getOwnPropertyDescriptor(fiber.stateNode ?? {}, 'render')?.writable !== false)
        ? fiber
        : componentFiberOf(fiber.return)
);

export const patchReactFiber = (parentEl: HTMLElement, childElement: HTMLElement, insertIdx: number) => {
    const fiber = componentFiberOf(getReactFiber(parentEl));
    if (!fiber) {
        return null;
    }
    return replaceFiberType(
        fiber,
        (orig, args) => {
            const rendered = orig(...args);
            try {
                if (!rendered?.props) {
                    return rendered;
                }
                const children = ([] as unknown[]).concat(rendered.props.children);
                children.splice(insertIdx, 0, childElement);
                return {
                    ...rendered,
                    props: {
                        ...rendered.props,
                        children
                    }
                };
            } catch (err) {
                console.error('patchReactFiber: render left unpatched', err);
                return rendered;
            }
        }
    );
};

const topFiberBelowHost = (fiber: ReactFiber | undefined): ReactFiber | undefined => (
    fiber?.return && typeof fiber.return.type !== 'string' && fiber.return.type !== null
        ? topFiberBelowHost(fiber.return)
        : fiber
);

const pathFromRender = (fiber: ReactFiber, path: number[]): { component: ReactFiber; path: number[] } | null => {
    const parent = fiber.return;
    if (!parent || typeof parent.type === 'function') {
        return parent && {
            component: parent,
            path
        };
    }
    return pathFromRender(
        parent,
        typeof parent.type === 'object' && parent.type !== null && ('render' in parent.type || 'type' in parent.type)
            ? path
            : [fiber.index, ...path]
    );
};

// eslint-disable-next-line @typescript-eslint/no-explicit-any
const withoutChild = (node: any, path: number[], shouldRemove: (child: any, index: number) => boolean): unknown => {
    if (!Array.isArray(node) && node?.props?.children === undefined) {
        return node;
    }
    const [step, ...rest] = path;
    const children = ([] as unknown[]).concat(Array.isArray(node) ? node : node.props.children);
    if (step !== undefined) {
        if (step >= children.length) {
            return node;
        }
        children[step] = withoutChild(children[step], rest, shouldRemove);
    }

    const kept = step === undefined
        ? children.filter((child, index) => !shouldRemove(child, index))
        : children;
    return Array.isArray(node)
        ? kept
        : {
            ...node,
            props: {
                ...node.props,
                children: kept
            }
        };
};

export const removeReactElement = (el: HTMLElement) => {
    const removed = topFiberBelowHost(getReactFiber(el));
    const rendered = removed?.return && pathFromRender(removed.return, []);
    if (!removed || !rendered) {
        return null;
    }
    return replaceFiberType(
        rendered.component,
        (orig, args) => {
            const output = orig(...args);
            try {
                return withoutChild(
                    output,
                    rendered.path,
                    (child, index) => (
                        removed.key === null
                            ? index === removed.index
                            : child?.type === removed.elementType && child?.key === removed.key
                    )
                );
            } catch (err) {
                console.error('removeReactElement: render left unpatched', err);
                return output;
            }
        }
    );
};
