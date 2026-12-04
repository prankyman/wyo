/**
 * A file's bytes as base64 text, for the calls of the wyo server that carry a whole file in their JSON body (the financial report,
 * `POST /api/v1/accounts/{id}/money/file`). The bytes are turned into text in pieces: one call with a whole large file would
 * pass more arguments than the browser allows.
 */

const PIECE = 0x8000;

/** `bytes` as base64 text. */
export function base64Of(bytes: Uint8Array): string {
    let binary = '';
    for (let at = 0; at < bytes.length; at += PIECE) {
        binary += String.fromCharCode(...bytes.subarray(at, at + PIECE));
    }
    return btoa(binary);
}

/** A chosen file, read whole, as base64 text. */
export async function fileBase64(file: Blob): Promise<string> {
    return base64Of(new Uint8Array(await file.arrayBuffer()));
}
