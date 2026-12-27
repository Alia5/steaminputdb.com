import type { ControllerInfo } from '$lib/get_controllers/types';

__INJECT_RETURN = (async (): Promise<ControllerInfo[]> => {
    const store = window.ControllerStore;

    await (store?.DoControllerListQuery?.() ?? store?.prototype?.DoControllerListQuery?.())?.catch((e: unknown) => {
        console.log(e);
    });

    const controllers = store?.m_controllerList ?? store?.prototype?.m_controllerList ?? [];

    return controllers.map((c) => JSON.parse(
        JSON.stringify(c, (_, val: unknown) => typeof val === 'bigint' ? val.toString() : val)
    ));
})();
