/** formatTime renders seconds as m:ss, or -:-- when unknown. */
export function formatTime(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) {
    return "-:--";
  }
  const total = Math.floor(sec);
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${m}:${String(s).padStart(2, "0")}`;
}

/** formatOffset renders a millisecond offset with an explicit sign. */
export function formatOffset(ms: number): string {
  const sec = ms / 1000;
  const sign = sec >= 0 ? "+" : "-";
  return `${sign}${Math.abs(sec).toFixed(1)}s`;
}
