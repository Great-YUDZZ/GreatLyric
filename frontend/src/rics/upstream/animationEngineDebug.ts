/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
export function resetDebugRender(_scrollPos: number): null {
  return null;
}

export function resizeCanvas(): void {}
