// Pure word-level progress for the karaoke renderer.

export interface TimedWord {
  startSec: number;
  endSec: number;
}

export interface WordState {
  wordIndex: number;
  wordProgress: number;
}

/** findWordState returns the active word and progress inside it. */
export function findWordState(words: TimedWord[], positionSec: number): WordState {
  if (words.length === 0) {
    return { wordIndex: -1, wordProgress: 0 };
  }
  let lo = 0;
  let hi = words.length - 1;
  let ans = 0;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    if (words[mid].startSec <= positionSec) {
      ans = mid;
      lo = mid + 1;
    } else {
      hi = mid - 1;
    }
  }
  const w = words[ans];
  const span = Math.max(0.001, w.endSec - w.startSec);
  const p = (positionSec - w.startSec) / span;
  return { wordIndex: ans, wordProgress: Math.max(0, Math.min(1, p)) };
}
