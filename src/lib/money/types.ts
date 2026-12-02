/**
 * The shapes of money handling. Type declarations only.
 *
 * An amount travels as decimal text with two places («1234.50», the way the wyo server's own API writes it) or as anything whose
 * `toString()` is that decimal text — never as a JavaScript number, whose binary fractions drift: 0.1 + 0.2 is not 0.3.
 */
export type TMoneyInput = string | { toString(): string };
