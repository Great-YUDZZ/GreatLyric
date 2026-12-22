import { describe, expect, it } from "vitest";
import { positionAt } from "./interpolate";

describe("positionAt", () => {
  it("returns the anchor when paused", () => {
    expect(positionAt({ positionSec: 42, atMs: 1000, playing: false }, 9000)).toBe(42);
  });

  it("adds elapsed time while playing", () => {
    const pos = positionAt({ positionSec: 10, atMs: 1000, playing: true }, 3500);
    expect(pos).toBeCloseTo(12.5, 5);
  });

  it("never goes backwards on clock skew", () => {
    expect(positionAt({ positionSec: 10, atMs: 5000, playing: true }, 4000)).toBe(10);
  });
});
