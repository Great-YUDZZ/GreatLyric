import { useCallback, useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { LyricsResult, PlayerState } from "../types";

/**
 * usePlayer keeps a smooth local clock. The backend sends a position twice per
 * second; the clock advances every frame and gently slews toward each snapshot
 * instead of hard-resetting, so the lyrics never jump.
 */
export function usePlayer() {
  const [player, setPlayer] = useState<PlayerState | null>(null);
  const [lyrics, setLyrics] = useState<LyricsResult | null>(null);
  const [offsetMs, setOffsetMs] = useState(0);
  const [positionSec, setPositionSec] = useState(0);

  const positionRef = useRef(0);
  const playingRef = useRef(false);
  const durationRef = useRef(0);
  const trackKeyRef = useRef("");
  const lastSeekAt = useRef(0);

  useEffect(() => {
    let alive = true;

    const applyPlayer = (st: PlayerState) => {
      if (!alive) return;
      const key = `${st.artist}::${st.title}`;
      const isNewTrack = key !== trackKeyRef.current;
      trackKeyRef.current = key;
      playingRef.current = st.playing;
      durationRef.current = st.durationSec || 0;
      setPlayer(st);

      const server = st.positionSec || 0;
      if (isNewTrack || !st.playing) {
        positionRef.current = server;
        setPositionSec(server);
        return;
      }
      const drift = server - positionRef.current;
      if (Math.abs(drift) >= 0.45) {
        // A stale snapshot can arrive just after an optimistic seek; ignore it.
        if (performance.now() - lastSeekAt.current < 1200) return;
        positionRef.current = server;
        setPositionSec(server);
      } else if (Math.abs(drift) > 0.015) {
        // Slew a fraction of the drift instead of jumping.
        positionRef.current += drift * 0.22;
      }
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

  // Frame clock: advance while playing, publish to React at 10 Hz.
  useEffect(() => {
    let raf = 0;
    let lastFrame = performance.now();
    let lastUi = 0;
    const tick = (now: number) => {
      const dt = Math.min(0.1, Math.max(0, (now - lastFrame) / 1000));
      lastFrame = now;
      if (playingRef.current) {
        const next = positionRef.current + dt;
        positionRef.current = durationRef.current > 0 ? Math.min(durationRef.current, next) : next;
      }
      if (now - lastUi >= 100) {
        lastUi = now;
        setPositionSec(positionRef.current);
      }
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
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

  // Seek writes the target into the clock immediately, then asks the player.
  const seek = useCallback((sec: number) => {
    const target = Math.max(0, sec);
    positionRef.current = target;
    lastSeekAt.current = performance.now();
    setPositionSec(target);
    void PlayerService.Seek(target);
  }, []);

  return { player, lyrics, positionSec, offsetMs, changeOffset, seek };
}
