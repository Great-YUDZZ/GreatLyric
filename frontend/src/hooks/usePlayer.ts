import { useCallback, useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { LyricsResult, PlayerState } from "../types";
import { positionAt, type Anchor } from "../lib/interpolate";

const EMPTY_ANCHOR: Anchor = { positionSec: 0, atMs: 0, playing: false };

/** usePlayer subscribes to backend events and interpolates the position. */
export function usePlayer() {
  const [player, setPlayer] = useState<PlayerState | null>(null);
  const [lyrics, setLyrics] = useState<LyricsResult | null>(null);
  const [offsetMs, setOffsetMs] = useState(0);
  const [positionSec, setPositionSec] = useState(0);
  const anchorRef = useRef<Anchor>(EMPTY_ANCHOR);

  useEffect(() => {
    let alive = true;
    const applyPlayer = (st: PlayerState) => {
      if (!alive) return;
      anchorRef.current = { positionSec: st.positionSec, atMs: performance.now(), playing: st.playing };
      setPositionSec(st.positionSec);
      setPlayer(st);
    };

    PlayerService.Snapshot()
      .then((snap) => {
        if (!alive) return;
        if (snap.player) applyPlayer(snap.player);
        if (snap.lyrics) setLyrics(snap.lyrics);
        setOffsetMs(snap.offsetMs ?? 0);
      })
      .catch(console.error);

    const offState = Events.On("player:state", (ev: any) => {
      applyPlayer((ev?.data ?? ev) as PlayerState);
    });
    const offLyrics = Events.On("lyrics:loaded", (ev: any) => {
      if (alive) setLyrics((ev?.data ?? ev) as LyricsResult);
    });
    const tick = window.setInterval(() => {
      setPositionSec(positionAt(anchorRef.current, performance.now()));
    }, 200);

    return () => {
      alive = false;
      offState();
      offLyrics();
      window.clearInterval(tick);
    };
  }, []);

  // Load the saved offset whenever the song changes.
  useEffect(() => {
    if (!player?.title || !player?.artist) return;
    let alive = true;
    PlayerService.GetOffset(player.title, player.artist)
      .then((v) => {
        if (alive) setOffsetMs(v);
      })
      .catch(console.error);
    return () => {
      alive = false;
    };
  }, [player?.title, player?.artist]);

  const changeOffset = useCallback(
    async (deltaMs: number) => {
      if (!player?.title) return;
      const next = offsetMs + deltaMs;
      await PlayerService.SetOffset(player.title, player.artist, next);
      setOffsetMs(next);
    },
    [player?.title, player?.artist, offsetMs],
  );

  return { player, lyrics, positionSec, offsetMs, changeOffset };
}
