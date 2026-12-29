import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { ThemeState } from "../types";

const DYNAMIC: ThemeState = { id: "dynamic", active: false, vars: {} };

/** Keys the dynamic palette owns; a custom theme may still override them,
 *  but clearing the theme must restore the palette values. */
const DYNAMIC_KEYS = ["--h", "--s"] as const;

/**
 * useCustomTheme tracks the active .gltheme and applies its CSS variables.
 * When no custom theme is active the variables are removed so the dynamic
 * wallpaper/cover palette (useTheme) keeps full control.
 */
export function useCustomTheme() {
  const [state, setState] = useState<ThemeState>(DYNAMIC);

  useEffect(() => {
    let alive = true;
    const off = Events.On("theme:active", (ev: any) => {
      if (alive) setState((ev?.data ?? ev) as ThemeState);
    });
    (PlayerService.ActiveTheme() as unknown as Promise<ThemeState>)
      .then((s) => {
        if (alive && s) setState(s);
      })
      .catch(console.error);
    return () => {
      alive = false;
      off();
    };
  }, []);

  useEffect(() => {
    const root = document.documentElement;
    const applied: string[] = [];
    if (state.active) {
      for (const [key, value] of Object.entries(state.vars ?? {})) {
        root.style.setProperty(key, value);
        applied.push(key);
      }
    } else {
      for (const key of DYNAMIC_KEYS) root.style.removeProperty(key);
    }
    return () => {
      for (const key of applied) root.style.removeProperty(key);
      for (const key of DYNAMIC_KEYS) root.style.removeProperty(key);
    };
  }, [state]);

  return state;
}

/** applyThemeVarsPreview temporarily applies draft vars for the editor
 *  preview. It returns a restore function for the previous inline values. */
export function applyThemeVarsPreview(vars: Record<string, string>): () => void {
  const root = document.documentElement;
  const previous = new Map<string, string>();
  for (const key of Object.keys(vars)) {
    previous.set(key, root.style.getPropertyValue(key));
    root.style.setProperty(key, vars[key]);
  }
  return () => {
    for (const [key, value] of previous) {
      if (value) root.style.setProperty(key, value);
      else root.style.removeProperty(key);
    }
  };
}
