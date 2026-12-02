/**
 * The wyo server's API gives money as whole kopecks (an integer, never a fraction). `format.ts` reads decimal text («1234.50»), so
 * this is the one step between them. It is done on whole numbers only — the kopecks are split into roubles and kopecks by integer
 * division — so no amount ever passes through a floating-point step that could change a digit.
 */
export function kopecksToText(kopecks: number): string {
    if (!Number.isSafeInteger(kopecks)) throw new Error(`Not a whole number of kopecks: ${kopecks}`);
    const negative = kopecks < 0;
    const absolute = BigInt(kopecks) * (negative ? -1n : 1n);
    const roubles = absolute / 100n;
    const rest = (absolute % 100n).toString().padStart(2, '0');
    return `${negative ? '-' : ''}${roubles}.${rest}`;
}
