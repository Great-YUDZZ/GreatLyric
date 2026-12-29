import { describe, expect, it } from "vitest";

// Relative luminance and contrast ratio per WCAG 2.1, used to guard the
// built-in theme palettes and the dynamic glass colors against regressions.

function luminance(r: number, g: number, b: number): number {
  const f = (c: number) => {
    const s = c / 255;
    return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
  };
  return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b);
}

function parseHex(hex: string): [number, number, number] {
  const h = hex.replace("#", "");
  return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)];
}

function contrast(fg: string, bg: string): number {
  const [r1, g1, b1] = parseHex(fg);
  const [r2, g2, b2] = parseHex(bg);
  const l1 = luminance(r1, g1, b1);
  const l2 = luminance(r2, g2, b2);
  const [hi, lo] = l1 > l2 ? [l1, l2] : [l2, l1];
  return (hi + 0.05) / (lo + 0.05);
}

describe("built-in palette contrast (WCAG AA body text >= 4.5)", () => {
  it("dark dynamic glass keeps white text readable over a dark tint", () => {
    // --text #ffffff on --glass-strong hsl(265 32% 15%) ~ #231a3b
    expect(contrast("#ffffff", "#231a3b")).toBeGreaterThanOrEqual(4.5);
  });

  it("light porcelain keeps dark text readable over near-white glass", () => {
    // --text #171321 on --glass-strong hsl(220 45% 100%) = #ffffff
    expect(contrast("#171321", "#ffffff")).toBeGreaterThanOrEqual(7);
  });

  it("the dimmest muted text still clears AA-large (3.0) on dark glass", () => {
    // rgba(255,255,255,0.32) over hsl(265 32% 15%) composites to roughly
    // #6f6784; that is decorative-only text, so 3.0 is the floor.
    expect(contrast("#6f6784", "#231a3b")).toBeGreaterThanOrEqual(3.0);
  });

  it("porcelain muted text clears AA on white glass", () => {
    // rgba(23,19,33,0.62) over white composites to about #6b6775.
    expect(contrast("#6b6775", "#ffffff")).toBeGreaterThanOrEqual(4.5);
  });
});
