import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { ThemePalette } from "../types";

const FALLBACK: ThemePalette = { hue: 265, saturation: 0.28, source: "fallback" } as ThemePalette;

/**
 * useTheme applies the single glass theme. The hue follows the active source:
 * the wallpaper on Home, the album cover on the lyrics screen.
 */
export function useTheme() {
  const [palette, setPalette] = useState<ThemePalette>(FALLBACK);

  useEffect(() => {
    let alive = true;
    const off = Events.On("theme:changed", (ev: any) => {
      if (alive) setPalette((ev?.data ?? ev) as ThemePalette);
    });
    PlayerService.Snapshot()
      .then((snap) => {
        if (alive && snap.theme?.hue) setPalette(snap.theme);
      })
      .catch(console.error);
    return () => {
      alive = false;
      off();
    };
  }, []);

  useEffect(() => {
    const root = document.documentElement;
    root.style.setProperty("--h", String(Math.round(palette.hue)));
    root.style.setProperty("--s", `${Math.round((palette.saturation ?? 0.28) * 100)}%`);
    // Auto contrast: a bright visual source switches to dark text on light glass.
    root.dataset.theme = (palette.luminance ?? 0.5) > 0.62 ? "light" : "dark";
  }, [palette]);

  return { palette };
}
