// Pure playback clock: advances every frame and slews toward backend snapshots.
// Kept free of React so the sync behaviour can be unit tested.

export interface ClockSnapshot {
  trackKey: string;
  positionSec: number;
  playing: boolean;
  durationSec: number;
  kind?: string;
}

const HARD_RESET = 0.45; // seconds of drift before a snapshot wins outright
const SEEK_SETTLE = 2; // seconds: snapshot close enough to the seek target
const SEEK_GIVE_UP_MS = 3000; // stop trusting the target if the player never moves
const SEEK_GUARD_MS = 1200; // ignore stale snapshots right after a seek
const SLEW = 0.22; // fraction of the drift applied per snapshot

export class PlayerClock {
  position = 0;
  private playing = false;
  private duration = 0;
  private trackKey = "";
  private seekTarget: number | null = null;
  private lastSeekAt = -Infinity;

  /** seek writes the target immediately, before the player confirms it. */
  seek(target: number, nowMs: number): void {
    const t = Math.max(0, target);
    this.position = t;
    this.seekTarget = t;
    this.lastSeekAt = nowMs;
  }

  /** applySnapshot reconciles a position reported by the backend. */
  applySnapshot(s: ClockSnapshot, nowMs: number): void {
    const isNewTrack = s.trackKey !== this.trackKey;
    this.trackKey = s.trackKey;
    this.playing = s.playing;
    this.duration = s.durationSec || 0;

    const server = s.positionSec || 0;
    if (isNewTrack) {
      this.seekTarget = null;
      this.lastSeekAt = -Infinity;
      this.position = server;
      return;
    }

    // Authoritative post-seek confirmation directly from <video> seeked event.
    // Snap immediately so lyrics stay locked to the actual audio position.
    if (s.kind === "seeked") {
      this.seekTarget = null;
      this.lastSeekAt = -Infinity;
      this.position = server;
      return;
    }

    const sinceSeek = nowMs - this.lastSeekAt;
    if (this.seekTarget !== null) {
      const settled = Math.abs(server - this.seekTarget) < SEEK_SETTLE;
      if (settled) {
        this.seekTarget = null;
        this.lastSeekAt = -Infinity;
        this.position = server;
        return;
      }
      if (sinceSeek > SEEK_GIVE_UP_MS) {
        this.seekTarget = null;
      } else {
        // The player has not caught up yet; keep the optimistic position.
        return;
      }
    }

    if (!s.playing) {
      // Paused snapshots must not yank the lyrics back after a seek.
      if (sinceSeek > SEEK_GUARD_MS || Math.abs(server - this.position) < HARD_RESET) {
        this.position = server;
      }
      return;
    }

    const drift = server - this.position;
    if (Math.abs(drift) >= HARD_RESET) {
      if (sinceSeek > SEEK_GUARD_MS) {
        this.position = server;
      }
    } else if (Math.abs(drift) > 0.015) {
      this.position += drift * SLEW;
    }
  }

  /** advance moves the clock by dt seconds while playing. */
  advance(dtSec: number): void {
    if (!this.playing || this.seekTarget !== null) return;
    const next = this.position + dtSec;
    this.position = this.duration > 0 ? Math.min(this.duration, next) : next;
  }
}
