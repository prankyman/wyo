import type { TApiResult, TMeta } from '$lib/api/api';

/**
 * The wyo server's answer to `GET /api/v1/meta` that the tests share: a build for tests, with the connection to a fulfilment centre
 * switched on or off (it is off in every release), the time zone not yet chosen (Moscow's); `overrides` change what one test needs.
 */
export function metaAnswer(fulfilmentCentre: boolean, overrides: Partial<TMeta> = {}): TApiResult<TMeta> {
    return {
        ok: true,
        data: {
            name: 'wyo',
            version: 'dev',
            mode: 'test',
            fulfilmentCentre,
            timeZone: { name: 'Europe/Moscow', chosen: false },
            ...overrides
        }
    };
}
