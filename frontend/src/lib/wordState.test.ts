import { describe, expect, it } from "vitest";
import { findWordState } from "./wordState";

const words = [
  { startSec: 10, endSec: 12 },
  { startSec: 12, endSec: 15 },
];

describe("findWordState", () => {
  it("returns -1 without words", () => {
    expect(findWordState([], 10)).toEqual({ wordIndex: -1, wordProgress: 0 });
  });

  it("clamps before the first word", () => {
    const s = findWordState(words, 5);
    expect(s.wordIndex).toBe(0);
    expect(s.wordProgress).toBe(0);
  });

  it("tracks progress inside the active word", () => {
    const s = findWordState(words, 13.5);
    expect(s.wordIndex).toBe(1);
    expect(s.wordProgress).toBeCloseTo(0.5, 5);
  });

  it("is complete after the last word", () => {
    const s = findWordState(words, 100);
    expect(s.wordIndex).toBe(1);
    expect(s.wordProgress).toBe(1);
  });
});
