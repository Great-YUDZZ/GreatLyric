/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
import type { PlaybackTheme, Rule } from "./program";

export function canFadePanel(_mount?: Element): boolean {
  return false;
}

export function markPanelFade(_mount: Element, _isDrawn: boolean): void {}

export function withPanelFade(_theme: PlaybackTheme): Rule[] | null {
  return null;
}
