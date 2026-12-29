/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
import type { FontOptions } from "@braccato/core";

let configured: FontOptions | undefined;

export function configureRendererFonts(options: FontOptions): void {
  configured = options;
}

export function rendererFonts(): FontOptions | undefined {
  return configured;
}
