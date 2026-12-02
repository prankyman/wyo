/**
 * The whole minutes until «Обновить» may be pressed again, rounded up — «Обновить можно через 1 мин.» stays until the moment
 * itself; 0 when the time is not given or has passed.
 */
export function minutesUntil(nextAllowedAt: string | undefined, now: Date): number {
    if (nextAllowedAt === undefined) return 0;
    const left = new Date(nextAllowedAt).getTime() - now.getTime();
    return left <= 0 ? 0 : Math.ceil(left / 60_000);
}

/** The states of an account that «Обновить» reads: the account works, or its key is about to expire, or it cannot connect right now. */
const READ_STATES: readonly string[] = ['working', 'key_expiring', 'no_connection'];

/** Whether some account is in a state «Обновить» reads; with none the button says there is nothing to read. */
export function accountsToRefresh(accounts: readonly { state: string }[]): boolean {
    return accounts.some((account) => READ_STATES.includes(account.state));
}

/** When a page reads its list again after «Обновить»: the jobs answer within seconds. */
const REREAD_AFTER_MS: readonly number[] = [3_000, 10_000];

/**
 * After a press of «Обновить» the page reads its list again twice, a few seconds later, when the first answers are in; `reread` is
 * the page's own reading. The function it returns cancels the readings still to come (the page is left).
 */
export function rereadAfterRefresh(reread: () => void): () => void {
    const timers = REREAD_AFTER_MS.map((delay) => setTimeout(reread, delay));
    return () => timers.forEach((timer) => clearTimeout(timer));
}
