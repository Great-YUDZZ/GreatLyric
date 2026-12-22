// Pure helpers for interpolating the player position between backend events.

export interface Anchor {
  positionSec: number;
  atMs: number;
  playing: boolean;
}

/** positionAt returns the estimated playback position at nowMs. */
export function positionAt(anchor: Anchor, nowMs: number): number {
  if (!anchor.playing) {
    return anchor.positionSec;
  }
  const elapsed = Math.max(0, nowMs - anchor.atMs) / 1000;
  return anchor.positionSec + elapsed;
}
