/**
 * The step from the roubles a person typed to the whole kopecks the wyo server keeps. `NumberField` and `numberField` give the
 * canonical decimal text — digits, one dot, at most two places («300.5») — and this turns that text into kopecks by whole
 * numbers only: «300.5» is 30050, never the 30049.999… that a multiplication by 100 can give. The opposite step is
 * `kopecksToText` (`./kopecks.ts`).
 */
const ROUBLES = /^(\d+)(?:\.(\d{1,2}))?$/;

export function roublesToKopecks(text: string): number {
    const match = ROUBLES.exec(text);
    if (match === null) throw new Error(`Not an amount in roubles: ${text}`);
    const kopecks = BigInt(match[1]) * 100n + BigInt((match[2] ?? '').padEnd(2, '0') || '0');
    if (kopecks > BigInt(Number.MAX_SAFE_INTEGER)) throw new Error(`Not an amount in roubles: ${text}`);
    return Number(kopecks);
}
