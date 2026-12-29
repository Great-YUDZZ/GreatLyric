/*
 * GreatLyric hook for Better Lyrics lyric themes (.rics).
 *
 * Copyright: GreatLyric contributors, GPL-3.0-only. Builtin .rics sources are
 * redistributed from Better Lyrics under GPL-3.0; see
 * third_party/braccato/README.md and NOTICE.
 */
import { useCallback, useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { RicsDocument, RicsSummary } from "../types";

export const DOM_RICS_ID = "dom";

const BUILTIN_SOURCES: Record<string, string> = {
  default: "/rics/default.rics",
  "material-pulse": "/rics/material-pulse.rics",
  "material-pulse-timeline": "/rics/material-pulse-timeline.rics",
  "sunset-fm": "/rics/sunset-fm.rics",
};

const sourceCache = new Map<string, Promise<string>>();

async function fetchBuiltinSource(id: string): Promise<string> {
  let pending = sourceCache.get(id);
  if (!pending) {
    const url = BUILTIN_SOURCES[id];
    if (!url) throw new Error(`Builtin RICS theme not found: ${id}`);
    pending = fetch(url).then(async (response) => {
      if (!response.ok) throw new Error(`RICS theme fetch failed (${response.status}): ${id}`);
      return response.text();
    });
    sourceCache.set(id, pending);
  }
  return pending;
}

export function useRicsTheme() {
  const [themes, setThemes] = useState<RicsSummary[]>([]);
  const [activeID, setActiveID] = useState<string>(DOM_RICS_ID);
  const [source, setSource] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const activeIDRef = useRef(DOM_RICS_ID);

  const loadList = useCallback(async () => {
    const list = (await PlayerService.ListRicsThemes()) as unknown as RicsSummary[] | null;
    setThemes(list ?? []);
    return list ?? [];
  }, []);

  const loadSource = useCallback(async (id: string) => {
    if (id === DOM_RICS_ID || !id) {
      setSource("");
      return "";
    }
    if (BUILTIN_SOURCES[id]) {
      const text = await fetchBuiltinSource(id);
      setSource(text);
      return text;
    }
    const doc = (await PlayerService.GetRicsTheme(id)) as unknown as RicsDocument;
    setSource(doc.source ?? "");
    return doc.source ?? "";
  }, []);

  useEffect(() => {
    activeIDRef.current = activeID;
  }, [activeID]);

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const [list, active] = await Promise.all([
          PlayerService.ListRicsThemes() as unknown as Promise<RicsSummary[] | null>,
          PlayerService.ActiveRicsTheme() as unknown as Promise<string>,
          PlayerService.Snapshot() as unknown as Promise<{ ricsId?: string }>,
        ]);
        if (!alive) return;
        setThemes(list ?? []);
        const initial = active || DOM_RICS_ID;
        setActiveID(initial);
        activeIDRef.current = initial;
        if (initial !== DOM_RICS_ID) {
          await loadSource(initial);
        }
      } catch (err) {
        if (alive) setError(String(err));
      } finally {
        if (alive) setLoading(false);
      }
    })();

    const offList = Events.On("rics:list", (ev: any) => {
      if (alive) setThemes(((ev?.data ?? ev) as RicsSummary[]) ?? []);
    });
    const offActive = Events.On("rics:active", (ev: any) => {
      const next = String(ev?.data ?? ev ?? DOM_RICS_ID);
      if (!alive) return;
      setActiveID(next);
      activeIDRef.current = next;
      void loadSource(next).catch((err) => alive && setError(String(err)));
    });
    return () => {
      alive = false;
      offList();
      offActive();
    };
  }, [loadSource]);

  const activate = useCallback(async (id: string) => {
    setError("");
    await PlayerService.ActivateRicsTheme(id);
    setActiveID(id);
    activeIDRef.current = id;
    await loadSource(id);
  }, [loadSource]);

  const importTheme = useCallback(
    async (file: File) => {
      const text = await file.text();
      const base = file.name.replace(/\.[^.]+$/, "");
      const id = base
        .toLowerCase()
        .replace(/[^a-z0-9._-]+/g, "-")
        .replace(/^-+|-+$/g, "")
        .slice(0, 64) || `theme-${Date.now().toString(36)}`;
      const doc = (await PlayerService.ImportRicsTheme(
        id,
        base || id,
        "",
        "",
        "GPL-3.0-only",
        text,
      )) as unknown as RicsDocument;
      sourceCache.delete(doc.id);
      await loadList();
      return doc;
    },
    [loadList],
  );

  const removeTheme = useCallback(
    async (id: string) => {
      await PlayerService.DeleteRicsTheme(id);
      sourceCache.delete(id);
      await loadList();
      if (activeIDRef.current === id) {
        setActiveID(DOM_RICS_ID);
        setSource("");
      }
    },
    [loadList],
  );

  return {
    themes,
    activeID,
    source,
    loading,
    error,
    isDom: activeID === DOM_RICS_ID,
    activate,
    importTheme,
    removeTheme,
    reloadList: loadList,
  };
}
