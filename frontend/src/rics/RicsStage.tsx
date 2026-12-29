/*
 * RicsStage bridges GreatLyric's PlayerClock/DOM lyrics stage to the official
 * Braccato renderer used by Better Lyrics themes.
 *
 * Copyright: GreatLyric contributors, GPL-3.0-only. The Braccato renderer and
 * theme compiler are third-party components documented in
 * third_party/braccato/README.md; adapted Better Lyrics host modules live in
 * ./upstream and retain their GPL headers.
 */
import { useEffect, useRef } from "react";
import { createLyricsView, loadRendererBytes, provideRendererWasm, rendererIsLoaded } from "./upstream/lyricsRenderer";
import { compileRicsToStyles, setThemeCompilerWasmUrl } from "./upstream/compile";
import { ytmHost, setGreatLyricSeekHandler } from "./upstream/lyricsHost";
import { configureRendererFonts } from "./upstream/rendererWasm-shim";
import type { Lyric } from "@braccato/core";
import type { PlaybackTheme } from "./upstream/program";
import "@braccato/core/styles/variables.css";
import "@braccato/core/styles/lyrics.css";
import "@braccato/core/styles/instrumental.css";
import "@braccato/core/styles/stage.css";

import coreWasmUrl from "../../node_modules/@braccato/core/pkg/braccato_core_rs_bg.wasm?url";
import webglModuleUrl from "../../node_modules/@braccato/core/pkg/webgl/braccato_gl.js?url";
import themeCompilerWasmUrl from "../../node_modules/@braccato/theme-compiler/dist/lyrics_theme_bg.wasm?url";
import burmeseDictUrl from "../../node_modules/@braccato/core/pkg/dictionaries/burmesedict.bin?url";
import cjDictUrl from "../../node_modules/@braccato/core/pkg/dictionaries/cjdict.bin?url";
import khmerDictUrl from "../../node_modules/@braccato/core/pkg/dictionaries/khmerdict.bin?url";
import laoDictUrl from "../../node_modules/@braccato/core/pkg/dictionaries/laodict.bin?url";
import thaiDictUrl from "../../node_modules/@braccato/core/pkg/dictionaries/thaidict.bin?url";

const DICTIONARIES: Record<string, string> = {
  burmese: burmeseDictUrl,
  cj: cjDictUrl,
  khmer: khmerDictUrl,
  lao: laoDictUrl,
  thai: thaiDictUrl,
};

let assetsConfigured = false;
let rendererLoadPromise: Promise<boolean> | null = null;
const compiledCache = new Map<string, Promise<PlaybackTheme | null>>();

function configureAssets(): void {
  if (assetsConfigured) return;
  assetsConfigured = true;
  setThemeCompilerWasmUrl(themeCompilerWasmUrl);
  configureRendererFonts({
    fonts: [],
    dictionaryUrl: (name: string) => DICTIONARIES[name] ?? `${name}.bin`,
    onError: (...args: unknown[]) => console.warn("[GreatLyric:RICS]", ...args),
  });
}

async function bytesFromUrl(url: string): Promise<Uint8Array> {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`RICS asset failed (${response.status}): ${url}`);
  return new Uint8Array(await response.arrayBuffer());
}

async function ensureRenderer(): Promise<boolean> {
  configureAssets();
  if (rendererIsLoaded()) return true;
  rendererLoadPromise ??= (async () => {
    try {
      const bytes = await bytesFromUrl(coreWasmUrl);
      return loadRendererBytes(bytes, webglModuleUrl);
    } catch (error) {
      console.error("[GreatLyric:RICS] renderer load failed", error);
      // The upstream unavailable-view path expects a data URL if the byte
      // loader is bypassed later; keep the failure observable here and let
      // RicsStage fall back to the DOM renderer.
      provideRendererWasm("", window.location.href);
      return false;
    }
  })();
  return rendererLoadPromise;
}

function compile(source: string): Promise<PlaybackTheme | null> {
  let pending = compiledCache.get(source);
  if (!pending) {
    pending = compileRicsToStyles(source).catch((error) => {
      console.error("[GreatLyric:RICS] compile failed", error);
      return null;
    });
    compiledCache.set(source, pending);
  }
  return pending;
}

export interface RicsStageProps {
  source: string;
  lyrics: Lyric[];
  songKey: string;
  positionSec: number;
  playing: boolean;
  pausedPositionSec: number;
  offsetSec: number;
  immersive: boolean;
  reducedMotion: boolean;
  onSeek: (sec: number) => void;
  onUnavailable: () => void;
  onUserScroll: () => void;
}

export function RicsStage(props: RicsStageProps) {
  const mountRef = useRef<HTMLDivElement | null>(null);
  const viewRef = useRef<ReturnType<typeof createLyricsView> | null>(null);
  const propsRef = useRef(props);
  propsRef.current = props;
  const lastLyricsKeyRef = useRef("");
  const failedRef = useRef(false);

  // The host's scroll element is the Braccato mount itself: GreatLyric's
  // viewport is the ordinary scroll container around the canvas-backed view.
  useEffect(() => {
    setGreatLyricSeekHandler((timeS) => {
      propsRef.current.onSeek(Math.max(0, timeS));
    });
  }, []);

  useEffect(() => {
    const mount = mountRef.current;
    if (!mount) return;
    let cancelled = false;
    let view: ReturnType<typeof createLyricsView> | null = null;

    (async () => {
      const { source, immersive, reducedMotion } = propsRef.current;
      if (!source.trim()) return;
      const loaded = await ensureRenderer();
      if (cancelled || !mount.isConnected) return;
      if (!loaded) {
        if (!failedRef.current) {
          failedRef.current = true;
          propsRef.current.onUnavailable();
        }
        return;
      }

      const theme = await compile(source);
      if (cancelled || !mount.isConnected) return;
      if (!theme) {
        if (!failedRef.current) {
          failedRef.current = true;
          propsRef.current.onUnavailable();
        }
        return;
      }

      view = createLyricsView({
        document,
        window,
        mount,
        layout: immersive ? "stage" : "scroll",
        host: {
          ...ytmHost,
          getScrollElement: () => mount,
          isViewVisible: () => mount.isConnected && !document.hidden,
          seek: (timeS: number) => {
            propsRef.current.onSeek(Math.max(0, timeS));
          },
          setResumeAffordanceVisible: (visible: boolean) => {
            if (!visible) propsRef.current.onUserScroll();
          },
        },
        onUnavailable: () => {
          if (!failedRef.current) {
            failedRef.current = true;
            propsRef.current.onUnavailable();
          }
        },
      });
      viewRef.current = view;
      view.applyProgram(theme);
      const lyrics = propsRef.current.lyrics;
      view.setLyrics(lyrics, { mount, songKey: propsRef.current.songKey || undefined });
      lastLyricsKeyRef.current = propsRef.current.songKey;
      view.tick(propsRef.current.playing ? propsRef.current.positionSec : propsRef.current.pausedPositionSec, {
        isPlaying: propsRef.current.playing,
        eventCreationTime: Date.now(),
        smoothScroll: !reducedMotion,
      });
    })().catch((error) => {
      console.error("[GreatLyric:RICS] stage failed", error);
      if (!cancelled && !failedRef.current) {
        failedRef.current = true;
        propsRef.current.onUnavailable();
      }
    });

    return () => {
      cancelled = true;
      view?.destroy();
      if (viewRef.current === view) viewRef.current = null;
    };
    // Recreate only when the theme source or layout mode changes; lyric and
    // clock updates are handled by the effects below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [props.source, props.immersive]);

  // Lyrics/song changes.
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    if (lastLyricsKeyRef.current === props.songKey && props.lyrics.length === 0) return;
    lastLyricsKeyRef.current = props.songKey;
    view.setLyrics(props.lyrics, { mount: mountRef.current ?? undefined, songKey: props.songKey || undefined });
  }, [props.lyrics, props.songKey]);

  // Playback clock. The Braccato renderer advances on its own frames after a
  // snapshot; ticking at the PlayerClock publish rate is enough and keeps the
  // GreatLyric seek/settle logic authoritative.
  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    const time = props.playing ? props.positionSec : props.pausedPositionSec;
    view.tick(time, {
      isPlaying: props.playing,
      eventCreationTime: Date.now(),
      smoothScroll: !props.reducedMotion,
    });
  }, [props.positionSec, props.pausedPositionSec, props.playing, props.offsetSec, props.reducedMotion]);

  return <div ref={mountRef} className="greatlyric-rics-stage h-full min-h-0 w-full overflow-y-auto" data-greatlyric-rics-scroll="true" aria-label="Lyrics" />;
}
