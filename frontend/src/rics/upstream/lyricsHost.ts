/*
 * Adapted from Better Lyrics (GPL-3.0-only).
 * Original: https://raw.githubusercontent.com/better-lyrics/better-lyrics/master/src/modules/ui/lyricsHost.ts
 * Copyright: Better Lyrics contributors. See third_party/braccato/README.md.
 * Modifications: browser-extension host APIs replaced with GreatLyric/Wails adapters;
 * imports rewritten; no behavior copied beyond the GPL-licensed upstream modules.
 */
import { TAB_RENDERER_SELECTOR } from "./constants-shim";
let seekHandler: (timeS: number) => void = () => {};
export function setGreatLyricSeekHandler(handler: (timeS: number) => void): void { seekHandler = handler; }
const isLoaderActive = () => false;
const isAdPlaying = () => false;
const hideAdOverlay = () => undefined;
const showAdOverlay = () => undefined;
const isLyricsTabVisible = (_doc: Document) => true;
const getResumeScrollElement = () => ({ removeAttribute: (_name: string) => undefined, setAttribute: (_name: string, _value: string) => undefined });
import type { LyricsRendererHost } from "@braccato/core";
import { resetDebugRender, resizeCanvas } from "./animationEngineDebug";
import { type LogSink, logCore } from "./logger";

/**
 * The side panel's answers to what a lyrics view cannot work out on its own. Every lookup runs on
 * demand: this is built at import time, long before YouTube Music has rendered a player page.
 */
export const ytmHost: LyricsRendererHost = {
  isViewVisible(): boolean {
    return isLyricsTabVisible(document);
  },
  isLoaderActive,
  syncAdState(): boolean {
    if (!isAdPlaying()) {
      hideAdOverlay();
      return false;
    }
    showAdOverlay();
    return true;
  },
  setResumeAffordanceVisible(visible: boolean): void {
    const resumeButton = getResumeScrollElement();
    if (visible) {
      resumeButton.removeAttribute("autoscroll-hidden");
    } else {
      resumeButton.setAttribute("autoscroll-hidden", "true");
    }
  },
  /**
   * Resolved per call rather than once at creation: the view is built at import time, long before
   * the tab renderer is mounted, and YouTube Music swaps the node out often enough that the tick
   * compares it against the node it observes and reinstalls its ResizeObserver whenever it changed.
   */
  getScrollElement(): HTMLElement | null {
    return document.querySelector<HTMLElement>(TAB_RENDERER_SELECTOR);
  },
  seek: (timeS: number) => seekHandler(timeS),
  get log(): LogSink {
    return logCore;
  },
  debug: { beginFrame: resetDebugRender, resize: resizeCanvas },
};
