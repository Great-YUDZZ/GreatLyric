import type { Lyric, LyricPart } from "@braccato/core";
import type { LyricLine, LyricsResult } from "../types";

function ms(sec: number): number {
  return Math.max(0, Math.round(sec * 1000));
}

function shiftedMs(sec: number, offsetSec: number): number {
  return ms(sec + offsetSec);
}

function isInstrumentalText(text: string): boolean {
  const t = text.trim();
  return t === "♪" || t === "♫" || t === "♬" || /^\[?(instrumental|interlude)\]?$/i.test(t);
}

/**
 * Adapt GreatLyric's line model to Braccato's Lyric[] model.
 *
 * - Lines with non-estimated word timings become richsync parts.
 * - Estimated word timings are reduced to line-synced parts, because treating
 *   estimates as word-accurate would recreate the lyric sweep problem the DOM
 *   renderer deliberately removed.
 * - Backing lines become background parts, preserving group 0.
 * - Singer is mapped to Braccato's agent string when present.
 * - offsetSec shifts every timestamp once, so Braccato ticks must use raw
 *   PlayerClock seconds and neither adapter nor host applies it again.
 */
export function toBraccatoLyrics(result: LyricsResult | null | undefined, offsetSec = 0): Lyric[] {
  if (!result?.synced?.length) return [];
  const lines = result.synced;
  return lines.map((line, index) => {
    const start = shiftedMs(line.timeSec, offsetSec);
    const explicitEnd = line.endSec > line.timeSec ? line.endSec : undefined;
    const nextStart = index + 1 < lines.length ? lines[index + 1].timeSec : undefined;
    const end = explicitEnd ?? nextStart ?? line.timeSec + 4;
    const shiftedEnd = shiftedMs(end, offsetSec);
    const durationMs = Math.max(0, shiftedEnd - start);

    const words = (line.words ?? []).filter((w) => w.text.trim() !== "");
    const hasUsableWords = words.length > 0 && words.every((w) => Number.isFinite(w.startSec) && Number.isFinite(w.endSec));
    const parts: LyricPart[] | undefined =
      hasUsableWords && !line.wordsEstimated
        ? words.map((word) => {
            const wordStart = shiftedMs(word.startSec, offsetSec);
            const wordEnd = Math.max(wordStart, shiftedMs(word.endSec, offsetSec));
            return {
              words: word.text,
              startTimeMs: Math.max(0, wordStart - start),
              durationMs: Math.max(0, wordEnd - wordStart),
              ...(line.backing ? { isBackground: true, backgroundGroup: 0 } : {}),
            };
          })
        : undefined;

    const lyric: Lyric = {
      words: line.text,
      startTimeMs: start,
      durationMs,
      ...(parts?.length ? { parts } : {}),
      ...(line.backing ? {} : {}),
      ...(line.singer ? { agent: String(line.singer) } : {}),
      ...(isInstrumentalText(line.text) ? { isInstrumental: true } : {}),
    };
    if (line.backing && !parts?.length) {
      lyric.parts = [
        {
          words: line.text,
          startTimeMs: 0,
          durationMs,
          isBackground: true,
          backgroundGroup: 0,
        },
      ];
    }
    return lyric;
  });
}

export function isRichSync(lines: readonly Lyric[]): boolean {
  return lines.some((line) => !line.isInstrumental && line.parts?.some((part) => part.durationMs !== 0));
}

export function braccatoLineKey(line: LyricLine, player: { title?: string; artist?: string; videoId?: string } | null): string {
  return [player?.videoId || "", player?.artist || "", player?.title || "", line.timeSec, line.text].join("|");
}
