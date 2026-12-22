// Pure binary search over timestamped lines.

export interface TimedLine {
  timeSec: number;
}

/** findActiveLine returns the last index with timeSec <= position, or -1. */
export function findActiveLine(lines: TimedLine[], positionSec: number): number {
  let lo = 0;
  let hi = lines.length - 1;
  let ans = -1;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    if (lines[mid].timeSec <= positionSec) {
      ans = mid;
      lo = mid + 1;
    } else {
      hi = mid - 1;
    }
  }
  return ans;
}
