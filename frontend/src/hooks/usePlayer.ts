import { useCallback, useEffect, useRef, useState } from "react";
import { useReducedMotion } from "./useReducedMotion";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { LyricsResult, PlayerState } from "../types";
import { PlayerClock } from "../lib/clock";

/**
 * usePlayer keeps a smooth local clock. The backend sends a position twice per
 * second; the clock advances every frame and gently slews toward each snapshot
 * instead of hard-resetting, so the lyrics never jump.
 */
export function usePlayer() {
  const reducedMotion = useReducedMotion();
  const [player, setPlayer] = useState<PlayerState | null>(null);
  const [lyrics, setLyrics] = useState<LyricsResult | null>(null);
  const [offsetMs, setOffsetMs] = useState(0);
  const [positionSec, setPositionSec] = useState(0);
  const clockRef = useRef(new PlayerClock());

  useEffect(() => {
    let alive = true;

    const applyPlayer = (st: PlayerState) => {
      if (!alive) return;
      const clock = clockRef.current;
      clock.applySnapshot(
        {
          trackKey: `${st.artist}::${st.title}`,
          positionSec: st.positionSec || 0,
          playing: st.playing,
          durationSec: st.durationSec || 0,
          kind: st.kind,
        },
        performance.now(),
      );
      setPlayer(st);
      setPositionSec(clock.position);
    };

    PlayerService.Snapshot()
      .then((snap) => {
        if (!alive) return;
        if (snap.player) applyPlayer(snap.player);
        if (snap.lyrics) setLyrics(snap.lyrics);
        setOffsetMs(snap.offsetMs ?? 0);
      })
      .catch(console.error);

    const offState = Events.On("player:state", (ev: any) => applyPlayer((ev?.data ?? ev) as PlayerState));
    const offLyrics = Events.On("lyrics:loaded", (ev: any) => {
      if (alive) setLyrics((ev?.data ?? ev) as LyricsResult);
    });

    return () => {
      alive = false;
      offState();
      offLyrics();
    };
  }, []);

  // Frame clock: advance while playing, publish to React at 10 Hz. Under
  // reduced motion (or when the tab is hidden) the publish rate drops to
  // 2 Hz so background work stays cheap; the clock itself still advances.
  useEffect(() => {
    let raf = 0;
    let lastFrame = performance.now();
    let lastUi = 0;
    const tick = (now: number) => {
      const dt = Math.min(0.1, Math.max(0, (now - lastFrame) / 1000));
      lastFrame = now;
      const clock = clockRef.current;
      clock.advance(dt);
      const interval = reducedMotion || document.hidden ? 500 : 100;
      if (now - lastUi >= interval) {
        lastUi = now;
        setPositionSec(clock.position);
      }
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [reducedMotion]);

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

  const getPosition = useCallback(() => clockRef.current.position, []);

  // Seek writes the target into the clock immediately, then asks the player.
  const seek = useCallback((sec: number) => {
    const clock = clockRef.current;
    clock.seek(sec, performance.now());
    setPositionSec(clock.position);
    void PlayerService.Seek(Math.max(0, sec));
  }, []);

  return { player, lyrics, positionSec, getPosition, offsetMs, changeOffset, seek };
}
