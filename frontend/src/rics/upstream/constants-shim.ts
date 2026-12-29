/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
export const TAB_RENDERER_SELECTOR = "[data-greatlyric-rics-scroll]" as const;
export const ERROR_CLASS = "blyrics--error" as const;
export const LYRICS_CLASS = "blyrics-container" as const;
export const RENDERER_UNAVAILABLE_CLASS = "blyrics-renderer-unavailable" as const;
export const RENDERER_UNAVAILABLE_HINT_CLASS = "blyrics-renderer-unavailable-hint" as const;
export const RENDERER_UNAVAILABLE_LOG = "[GreatLyric] The Braccato lyrics renderer is unavailable" as const;
export const RENDERER_WASM_LOAD_FAILED_LOG = "[GreatLyric] The Braccato lyrics renderer could not load:" as const;
