import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { PlaylistContents } from "../types";

/** usePlaylistContents follows the scan of one playlist. */
export function usePlaylistContents(id: string | null) {
  const [contents, setContents] = useState<PlaylistContents | null>(null);

  useEffect(() => {
    setContents(null);
    if (!id) return;
    let alive = true;
    PlayerService.GetPlaylistContents(id)
      .then((pc) => {
        if (alive && pc) setContents(pc);
      })
      .catch(console.error);
    const off = Events.On("playlist:contents", (ev: any) => {
      const pc = (ev?.data ?? ev) as PlaylistContents;
      if (alive && pc?.id === id) setContents(pc);
    });
    return () => {
      alive = false;
      off();
    };
  }, [id]);

  return contents;
}
