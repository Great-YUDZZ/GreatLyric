import { describe, expect, it } from "vitest";
import { PlayerClock } from "./clock";

const snap = (positionSec: number, playing = true, trackKey = "a::t") => ({
  trackKey,
  positionSec,
  playing,
  durationSec: 200,
});

describe("PlayerClock", () => {
  it("advances while playing and stops while paused", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10, true), 0);
    c.advance(0.5);
    expect(c.position).toBeCloseTo(10.5);
    c.applySnapshot(snap(10.5, false), 500);
    c.advance(1);
    expect(c.position).toBeCloseTo(10.5);
  });

  it("keeps the optimistic position after a seek when a stale snapshot arrives", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10), 0);
    c.seek(100, 1000);
    expect(c.position).toBe(100);
    // Snapshot captured before the seek, delivered afterwards.
    c.applySnapshot(snap(10.2), 1200);
    expect(c.position).toBe(100);
  });

  it("accepts a snapshot once the player catches up with the seek", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10), 0);
    c.seek(100, 1000);
    c.applySnapshot(snap(100.1), 1500);
    expect(c.position).toBeGreaterThan(99.9);
  });

  it("does not yank a paused seek back within the guard window", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10, false), 0);
    c.seek(100, 1000);
    c.applySnapshot(snap(10, false), 1400);
    expect(c.position).toBe(100);
  });

  it("gives up on a seek the player never applied", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10, false), 0);
    c.seek(100, 1000);
    c.applySnapshot(snap(10, false), 4500);
    expect(c.position).toBe(10);
  });

  it("slews small drift and hard-resets large drift", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10), 0);
    c.applySnapshot(snap(10.2), 2000);
    expect(c.position).toBeCloseTo(10.044, 3);
    c.applySnapshot(snap(30), 4000);
    expect(c.position).toBe(30);
  });

  it("hard-resets on a new track", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10), 0);
    c.applySnapshot(snap(50, true, "b::u"), 100);
    expect(c.position).toBe(50);
  });

  it("snaps immediately on an authoritative seeked snapshot", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10), 0);
    c.seek(83, 1000);
    c.applySnapshot({ ...snap(83.6), kind: "seeked" }, 1080);
    expect(c.position).toBe(83.6);
  });

  it("snaps when a settled post-seek snapshot arrives ahead of the target", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10), 0);
    c.seek(83, 1000);
    c.applySnapshot(snap(83.65), 1400);
    expect(c.position).toBe(83.65);
  });

  it("holds position while waiting for seeked confirmation so it does not run ahead", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(10, true), 0);
    c.seek(27.19, 1000);
    c.advance(0.8);
    expect(c.position).toBe(27.19);
    c.applySnapshot({ ...snap(27.19, true), kind: "seeked" }, 1800);
    c.advance(0.5);
    expect(c.position).toBeCloseTo(27.69, 2);
  });
});

describe("PlayerClock performance budget (M9)", () => {
  it("sustains a 3-minute song of snapshots without drift blow-up", () => {
    const c = new PlayerClock();
    c.applySnapshot(snap(0, true), 0);
    // 360 snapshots at 500 ms intervals over 3 minutes, each 0.02s behind the
    // ideal clock (simulated player jitter). The clock must stay within
    // 0.5s of the true position the whole time.
    let now = 0;
    for (let i = 1; i <= 360; i++) {
      now += 500;
      c.advance(0.5);
      c.applySnapshot(snap(i * 0.5 - 0.02, true), now);
      expect(Math.abs(c.position - i * 0.5)).toBeLessThan(0.5);
    }
  });

  it("does not accumulate error across repeated hard resets", () => {
    const c = new PlayerClock();
    for (let round = 0; round < 20; round++) {
      c.applySnapshot(snap(10, true, `track-${round}::song`), round * 1000);
      expect(c.position).toBe(10);
    }
  });
});
