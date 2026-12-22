import { useCallback, useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { Playlist } from "../types";

/** usePlaylists loads saved playlists and keeps them in sync with the backend. */
export function usePlaylists() {
  const [playlists, setPlaylists] = useState<Playlist[]>([]);
  const [playingID, setPlayingID] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    PlayerService.Snapshot()
      .then((snap) => {
        if (alive) setPlaylists(snap.playlists ?? []);
      })
      .catch(console.error);
    const off = Events.On("playlists:changed", (ev: any) => {
      if (alive) setPlaylists(((ev?.data ?? ev) ?? []) as Playlist[]);
    });
    return () => {
      alive = false;
      off();
    };
  }, []);

  const add = useCallback(async (name: string, link: string) => {
    await PlayerService.AddPlaylist(name, link);
  }, []);

  const rename = useCallback(async (id: string, name: string) => {
    await PlayerService.RenamePlaylist(id, name);
  }, []);

  const remove = useCallback(async (id: string) => {
    await PlayerService.DeletePlaylist(id);
  }, []);

  const play = useCallback(async (id: string) => {
    await PlayerService.PlayPlaylist(id);
    setPlayingID(id);
  }, []);

  return { playlists, playingID, add, rename, remove, play };
}
