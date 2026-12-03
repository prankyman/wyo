import { request } from '@playwright/test';
import { FAKE_MARKETPLACES_ADDRESS } from './fakes.js';

/**
 * One control call of a fake marketplace's host for the state of `key`, sent from the test's own process (never from the page, so the
 * page's requests stay the wyo server's only); throws with the fake's answer when it refuses. The fakes that share the address of
 * the fake marketplaces are told apart by the first part of the path, the host they stand for; `label` names the fake in the error.
 * Fake-only: nothing here ever reaches a real marketplace (rule R3).
 */
export async function fakeControl(
    label: string,
    host: string,
    key: string,
    controlPath: string,
    body?: unknown
): Promise<void> {
    const fake = await request.newContext({ baseURL: `http://${FAKE_MARKETPLACES_ADDRESS}` });
    try {
        const response = await fake.post(`/${host}/__control/${controlPath}`, {
            headers: { Authorization: key },
            data: body
        });
        if (!response.ok()) {
            throw new Error(
                `${label} refused /__control/${controlPath} with ${response.status()}: ${JSON.stringify(await response.json())}`
            );
        }
    } finally {
        await fake.dispose();
    }
}
