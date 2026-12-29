/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
export type LogSink = (...args: unknown[]) => void;

export const logCore: LogSink = (...args) => console.log("[GreatLyric:RICS]", ...args);
export const logError: LogSink = (...args) => console.error("[GreatLyric:RICS]", ...args);
