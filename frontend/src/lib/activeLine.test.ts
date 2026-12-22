import { describe, expect, it } from "vitest";
import { findActiveLine } from "./activeLine";

const lines = [{ timeSec: 10 }, { timeSec: 20 }, { timeSec: 30 }];

describe("findActiveLine", () => {
  it("returns -1 before the first line", () => {
    expect(findActiveLine(lines, 0)).toBe(-1);
    expect(findActiveLine(lines, 9.99)).toBe(-1);
  });

  it("returns the exact line on a boundary", () => {
    expect(findActiveLine(lines, 10)).toBe(0);
    expect(findActiveLine(lines, 20)).toBe(1);
  });

  it("returns the previous line between timestamps", () => {
    expect(findActiveLine(lines, 25)).toBe(1);
  });

  it("returns the last line after the end", () => {
    expect(findActiveLine(lines, 1000)).toBe(2);
  });

  it("handles an empty list", () => {
    expect(findActiveLine([], 10)).toBe(-1);
  });

  it("tolerates floating point rounding right on a boundary", () => {
    expect(findActiveLine(lines, 10 - 1e-12)).toBe(0);
    expect(findActiveLine(lines, 20 - 0.1 + 0.1)).toBe(1);
  });
});
