import { describe, expect, it } from "vitest";
import { isRichSync, toBraccatoLyrics } from "./adapter";
import type { LyricsResult } from "../types";

function result(lines: LyricsResult["synced"]): LyricsResult {
  return { status: "synced" as LyricsResult["status"], synced: lines } as LyricsResult;
}

describe("toBraccatoLyrics", () => {
  it("maps richsync words relative to the line and applies one offset shift", () => {
    const lyrics = toBraccatoLyrics(
      result([
        {
          timeSec: 10,
          endSec: 14,
          text: "satu dua",
          words: [
            { text: "satu", startSec: 10.2, endSec: 11 },
            { text: "dua", startSec: 11, endSec: 12.5 },
          ],
        },
        { timeSec: 16, endSec: 18, text: "tiga" },
      ]),
      0.5,
    );

    expect(lyrics[0].startTimeMs).toBe(10500);
    expect(lyrics[0].durationMs).toBe(4000);
    expect(lyrics[0].parts?.[0].startTimeMs).toBe(200);
    expect(lyrics[0].parts?.[1].durationMs).toBe(1500);
    expect(isRichSync(lyrics)).toBe(true);
  });

  it("forwards estimated word timings so Braccato can animate them", () => {
    const lyrics = toBraccatoLyrics(
      result([
        {
          timeSec: 1,
          endSec: 4,
          text: "estimasi kata",
          wordsEstimated: true,
          words: [
            { text: "estimasi ", startSec: 1, endSec: 2 },
            { text: "kata", startSec: 2, endSec: 4 },
          ],
        },
      ]),
    );

    expect(lyrics[0].parts).toHaveLength(2);
    expect(lyrics[0].parts?.[0].startTimeMs).toBe(0);
    expect(lyrics[0].parts?.[0].durationMs).toBe(1000);
    expect(lyrics[0].parts?.[1].startTimeMs).toBe(1000);
    expect(isRichSync(lyrics)).toBe(true);
  });

  it("maps backing lines and instrumental markers", () => {
    const lyrics = toBraccatoLyrics(
      result([
        { timeSec: 2, endSec: 5, text: "vokal latar", backing: true, singer: 2 },
        { timeSec: 8, endSec: 12, text: "♪" },
      ]),
    );

    expect(lyrics[0].agent).toBe("2");
    expect(lyrics[0].parts?.[0].isBackground).toBe(true);
    expect(lyrics[0].parts?.[0].backgroundGroup).toBe(0);
    expect(lyrics[1].isInstrumental).toBe(true);
  });

  it("derives duration from next line and clamps negative starts after offset", () => {
    const lyrics = toBraccatoLyrics(
      result([
        { timeSec: 1, endSec: 0, text: "pertama" },
        { timeSec: 4, endSec: 0, text: "kedua" },
      ]),
      -2,
    );

    expect(lyrics[0].startTimeMs).toBe(0);
    // Start clamps from -1s to 0, shifted end is 2s, so duration is 2s.
    expect(lyrics[0].durationMs).toBe(2000);
    expect(toBraccatoLyrics({ status: "plain_only" as LyricsResult["status"], plain: "teks" })).toEqual([]);
    expect(toBraccatoLyrics(null)).toEqual([]);
  });
});
