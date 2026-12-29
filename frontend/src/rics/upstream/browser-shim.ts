/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
export type BrowserVendor = "firefox" | "edge" | "chromium";

export function getBrowserVendor(): BrowserVendor {
  return "chromium";
}
