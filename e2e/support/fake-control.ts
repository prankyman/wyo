import { request } from '@playwright/test';
import { FAKE_MARKETPLACES_ADDRESS } from './fakes.js';

/**
 * The one way the browser tests talk to a fake marketplace, sent from the test's own process (never from the page, so the page's
 * requests stay the wyo server's only). The fakes that share the address of the fake marketplaces are told apart by the first part of
 * the path, the host they stand for (`''` for the fake Wildberries, which answers every other path); `label` names the fake in an error.
 * Fake-only: nothing here ever reaches a real marketplace (rule R3).
 */
function pathOf(host: string, controlPath: string): string {
    return host === '' ? `/__control/${controlPath}` : `/${host}/__control/${controlPath}`;
}

/** The answer's JSON, or its text when it is not JSON. */
function answerOf(text: string): unknown {
    try {
        return JSON.parse(text) as unknown;
    } catch {
        return text;
    }
}

/**
 * One control call of a fake for the state of `key`; returns the fake's answer and throws with it when the fake refuses.
 */
export async function fakeControl(
    label: string,
    host: string,
    key: string,
    controlPath: string,
    body?: unknown
): Promise<unknown> {
    const fake = await request.newContext({ baseURL: `http://${FAKE_MARKETPLACES_ADDRESS}` });
    try {
        const response = await fake.post(pathOf(host, controlPath), { headers: { Authorization: key }, data: body });
        const text = await response.text();
        if (!response.ok()) {
            throw new Error(`${label} refused /__control/${controlPath} with ${response.status()}: ${text}`);
        }
        return answerOf(text);
    } finally {
        await fake.dispose();
    }
}

/** One call a fake received, without its key (`GET /__control/calls`). */
export interface IFakeCall {
    method: string;
    path: string;
    status: number;
}

/** Every call the fake received for the state of `key`, oldest first, so a test can tell what the wyo server sent and how often. */
export async function fakeCalls(label: string, host: string, key: string): Promise<IFakeCall[]> {
    const fake = await request.newContext({ baseURL: `http://${FAKE_MARKETPLACES_ADDRESS}` });
    try {
        const response = await fake.get(pathOf(host, 'calls'), { headers: { Authorization: key } });
        if (!response.ok()) throw new Error(`${label} refused /__control/calls with ${response.status()}`);
        return ((await response.json()) as { calls: IFakeCall[] }).calls;
    } finally {
        await fake.dispose();
    }
}
