import { Fragment, memo, useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { ExternalLink, LocateFixed, Mic2, Music2 } from "lucide-react";
import type { LyricLine, LyricsResult, PlayerState } from "../types";
import { findActiveLine } from "../lib/activeLine";
import { findWordState } from "../lib/wordState";

interface LyricsStageProps {
  lyrics: LyricsResult | null;
  player: PlayerState | null;
  getPosition: () => number;
  offsetMs: number;
  onSeek: (sec: number) => void;
  onOpenYouTube: () => void;
}

const ANCHOR = 0.44;
const GAP_FOR_INSTRUMENTAL = 8;

export function LyricsStage({ lyrics, player, getPosition, offsetMs, onSeek, onOpenYouTube }: LyricsStageProps) {
  const viewportRef = useRef<HTMLDivElement | null>(null);
  const lineRefs = useRef<(HTMLButtonElement | null)[]>([]);
  const animRef = useRef<number | null>(null);
  const lastProgrammatic = useRef(0);
  const lastClickAt = useRef(0);
  const [following, setFollowing] = useState(true);
  const [padY, setPadY] = useState(0);
  const [active, setActive] = useState(-1);
  const [browseFocus, setBrowseFocus] = useState(-1);
  const [wordIndex, setWordIndex] = useState(-1);
  const [wordProgress, setWordProgress] = useState(0);

  const lines = lyrics?.synced ?? [];

  // Poll the live clock at 10 Hz and only re-render when something changes.
  useEffect(() => {
    let raf = 0;
    let last = 0;
    const tick = (now: number) => {
      if (now - last >= 100) {
        last = now;
        const pos = getPosition() + offsetMs / 1000;
        const index = findActiveLine(lines, pos);
        setActive((prev) => (prev === index ? prev : index));
        const words = index >= 0 ? lines[index]?.words : undefined;
        if (words && words.length > 0) {
          const ws = findWordState(words, pos);
          setWordIndex((prev) => (prev === ws.wordIndex ? prev : ws.wordIndex));
          setWordProgress(ws.wordProgress);
        } else {
          setWordIndex((prev) => (prev === -1 ? prev : -1));
        }
      }
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [lines, offsetMs, getPosition]);

  // Keep enough padding to center the first and last line.
  useLayoutEffect(() => {
    const vp = viewportRef.current;
    if (!vp) return;
    const update = () => setPadY(vp.clientHeight * ANCHOR);
    update();
    const observer = new ResizeObserver(update);
    observer.observe(vp);
    return () => observer.disconnect();
  }, []);

  // Animate scrollTop so the target line lands at the anchor position.
  const animateScroll = useCallback((target: number, duration: number) => {
    const vp = viewportRef.current;
    if (!vp) return;
    if (animRef.current !== null) {
      cancelAnimationFrame(animRef.current);
      animRef.current = null;
    }
    const from = vp.scrollTop;
    const delta = target - from;
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (Math.abs(delta) < 1 || reduced) {
      lastProgrammatic.current = performance.now();
      vp.scrollTop = target;
      return;
    }
    const start = performance.now();
    const step = (now: number) => {
      const p = Math.min(1, (now - start) / duration);
      const eased = 1 - Math.pow(1 - p, 3);
      lastProgrammatic.current = performance.now();
      vp.scrollTop = from + delta * eased;
      animRef.current = p < 1 ? requestAnimationFrame(step) : null;
    };
    animRef.current = requestAnimationFrame(step);
  }, []);

  useEffect(() => {
    return () => {
      if (animRef.current !== null) cancelAnimationFrame(animRef.current);
    };
  }, []);

  // Follow the active line unless the user is browsing the lyrics.
  useLayoutEffect(() => {
    if (!following) return;
    const el = lineRefs.current[active];
    const vp = viewportRef.current;
    if (!el || !vp) return;
    const target = el.offsetTop + el.offsetHeight / 2 - vp.clientHeight * ANCHOR;
    const quick = performance.now() - lastClickAt.current < 300;
    animateScroll(Math.max(0, target), quick ? 170 : 360);
  }, [active, lines.length, following, animateScroll]);

  const userTookOver = useCallback(() => setFollowing(false), []);

  // While browsing, the sharp line is the one nearest the anchor.
  const updateBrowseFocus = useCallback(() => {
    const vp = viewportRef.current;
    if (!vp) return;
    const anchor = vp.scrollTop + vp.clientHeight * ANCHOR;
    let best = -1;
    let bestDist = Infinity;
    lineRefs.current.forEach((el, i) => {
      if (!el) return;
      const center = el.offsetTop + el.offsetHeight / 2;
      const dist = Math.abs(center - anchor);
      if (dist < bestDist) {
        bestDist = dist;
        best = i;
      }
    });
    setBrowseFocus((prev) => (prev === best ? prev : best));
  }, []);

  const handleScroll = useCallback(() => {
    if (performance.now() - lastProgrammatic.current > 150) {
      setFollowing(false);
      updateBrowseFocus();
    }
  }, [updateBrowseFocus]);

  const registerRef = useCallback((index: number, el: HTMLButtonElement | null) => {
    lineRefs.current[index] = el;
  }, []);

  const handleSelect = useCallback(
    (index: number) => {
      const line = lines[index];
      if (!line) return;
      lastClickAt.current = performance.now();
      setFollowing(true);
      onSeek(line.timeSec - offsetMs / 1000);
    },
    [lines, offsetMs, onSeek],
  );

  if (!player?.title) {
    return (
      <Empty
        title="Belum ada lagu"
        body="Putar lagu di YouTube Music, liriknya akan muncul di sini mengikuti irama."
        action="Buka YouTube Music"
        onAction={onOpenYouTube}
      />
    );
  }
  if (!lyrics) {
    return <Empty title="Mencari lirik..." body={`Menunggu lirik untuk "${player.title}".`} />;
  }
  if (lyrics.status === "not_found") {
    return (
      <Empty
        title="Lirik tidak ditemukan"
        body="Musik tetap jalan. Coba lagu lain, atau buka YouTube Music untuk melihat lirik bawaannya."
        action="Buka YouTube Music"
        onAction={onOpenYouTube}
      />
    );
  }
  if (lyrics.status === "plain_only" && lyrics.plain) {
    return (
      <div className="flex h-full flex-col">
        <StageLabel />
        <div className="mt-4 flex-1 overflow-y-auto whitespace-pre-wrap pr-2 text-[15px] leading-relaxed" style={{ color: "var(--text-muted)" }}>
          {lyrics.plain}
        </div>
      </div>
    );
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <StageLabel />
      <div className="relative mt-4 min-h-0 flex-1">
        <div
          ref={viewportRef}
          onScroll={handleScroll}
          onWheel={userTookOver}
          onTouchMove={userTookOver}
          onKeyDown={userTookOver}
          tabIndex={0}
          className="lyrics-viewport h-full overflow-y-auto overscroll-contain outline-none"
        >
          <div className="relative px-1" style={{ paddingTop: padY, paddingBottom: padY }}>
            {lines.map((line, i) => (
              <Fragment key={`${line.timeSec}-${i}`}>
                <LyricRow
                  line={line}
                  index={i}
                  active={active}
                  focus={following ? active : browseFocus}
                  browsing={!following}
                  wordIndex={i === active ? wordIndex : -1}
                  wordProgress={i === active ? wordProgress : 0}
                  onSelect={handleSelect}
                  registerRef={registerRef}
                />
                {i + 1 < lines.length && lines[i + 1].timeSec - line.timeSec > GAP_FOR_INSTRUMENTAL && (
                  <InstrumentalGap
                    key={`gap-${i}`}
                    startSec={line.timeSec}
                    endSec={lines[i + 1].timeSec}
                    offsetSec={offsetMs / 1000}
                    getPosition={getPosition}
                  />
                )}
              </Fragment>
            ))}
          </div>
        </div>

        {!following && (
          <button
            onClick={() => setFollowing(true)}
            className="glass-strong absolute bottom-3 left-1/2 flex -translate-x-1/2 items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold"
          >
            <LocateFixed size={13} />
            Sync ke lirik
          </button>
        )}
      </div>
    </div>
  );
}

interface LyricRowProps {
  line: LyricLine;
  index: number;
  active: number;
  focus: number;
  browsing: boolean;
  wordIndex: number;
  wordProgress: number;
  onSelect: (index: number) => void;
  registerRef: (index: number, el: HTMLButtonElement | null) => void;
}

// Memoised so the 10 Hz position updates only touch the active row.
const LyricRow = memo(function LyricRow({
  line,
  index,
  active,
  focus,
  browsing,
  wordIndex,
  wordProgress,
  onSelect,
  registerRef,
}: LyricRowProps) {
  const isFocus = index === focus;
  const isActive = index === active;
  const dist = focus >= 0 ? Math.abs(index - focus) : index;
  const visible = browsing || dist <= 5;
  const blurPx = isFocus ? 0 : Math.min(4.5, dist * 1.15);
  const opacity = isFocus ? 1 : Math.max(0.12, 0.72 - dist * 0.14);
  const scale = isFocus ? 1 : Math.max(0.8, 0.96 - dist * 0.038);
  const lineColor = isFocus ? singerColor(line.singer ?? 0) : "var(--text-muted)";
  const words = line.words ?? [];
  const rtl = /[\u0590-\u08FF\uFB1D-\uFDFD\uFE70-\uFEFC]/.test(line.text);

  return (
    <button
      ref={(el) => registerRef(index, el)}
      onClick={() => onSelect(index)}
      dir="auto"
      className={`lyric-row group relative block w-full text-center font-display tracking-[-0.02em] motion-reduce:transition-none ${
        line.backing ? "lyric-backing" : ""
      }`}
      style={{
        padding: "10px 0",
        fontSize: line.backing ? "clamp(16px, 1.7vw, 24px)" : "clamp(20px, 2.2vw, 32px)",
        fontStyle: line.backing ? "italic" : undefined,
        lineHeight: 1.22,
        opacity: visible ? opacity : 0,
        filter: blurPx > 0 ? `blur(${blurPx.toFixed(2)}px)` : "none",
        transform: `scale(${scale.toFixed(3)})`,
        pointerEvents: visible ? "auto" : "none",
        color: lineColor,
        fontWeight: isFocus ? 800 : 700,
        transition: "opacity 200ms ease, transform 200ms ease, color 200ms ease, background 160ms ease",
      }}
    >
      {isActive && words.length > 0 ? (
        <span style={{ whiteSpace: "pre-wrap" }}>
          {words.map((word, wi) => {
            const done = wi < wordIndex;
            const current = wi === wordIndex;
            const p = done ? 1 : current ? wordProgress : 0;
            const pct = Math.min(100, Math.max(0, p * 100));
            return (
              <span
                key={wi}
                style={{
                  position: "relative",
                  display: "inline-block",
                  whiteSpace: "pre",
                  transform: current ? `scale(${(1 + 0.06 * Math.sin(Math.PI * wordProgress)).toFixed(3)})` : undefined,
                  filter: current ? `drop-shadow(0 0 ${(6 + 10 * wordProgress).toFixed(1)}px hsl(var(--h) 70% 70% / 0.45))` : undefined,
                  transition: "transform 100ms linear, filter 100ms linear",
                }}
              >
                <span style={{ color: "var(--text-muted)" }}>{word.text}</span>
                <span
                  aria-hidden="true"
                  style={{
                    position: "absolute",
                    inset: 0,
                    overflow: "hidden",
                    color: lineColor,
                    clipPath: rtl ? `inset(0 0 0 ${100 - pct}%)` : `inset(0 ${100 - pct}% 0 0)`,
                    transition: "clip-path 140ms linear",
                  }}
                >
                  {word.text}
                </span>
              </span>
            );
          })}
        </span>
      ) : (
        line.text
      )}
    </button>
  );
});

function singerColor(singer: number): string {
  return singer > 0 ? "var(--singer-2)" : "var(--text)";
}

function InstrumentalGap({
  startSec,
  endSec,
  offsetSec,
  getPosition,
}: {
  startSec: number;
  endSec: number;
  offsetSec: number;
  getPosition: () => number;
}) {
  const [progress, setProgress] = useState(0);

  useEffect(() => {
    const span = Math.max(0.001, endSec - startSec);
    const update = () => {
      const pos = getPosition() + offsetSec;
      setProgress(Math.max(0, Math.min(1, (pos - startSec) / span)));
    };
    update();
    const id = window.setInterval(update, 100);
    return () => window.clearInterval(id);
  }, [startSec, endSec, offsetSec, getPosition]);

  return (
    <div className="flex items-center justify-center gap-1.5 py-3" aria-hidden="true">
      {[0, 1, 2].map((i) => {
        const lit = progress >= [0.33, 0.66, 0.9][i];
        return (
          <Music2
            key={i}
            size={13}
            className="instrumental-note"
            style={{ opacity: lit ? 0.95 : 0.25, transform: lit ? "scale(1.1)" : "scale(0.92)", color: lit ? "var(--text)" : "var(--text-muted)" }}
          />
        );
      })}
    </div>
  );
}

function StageLabel() {
  return (
    <div className="flex items-center gap-2">
      <Mic2 size={13} style={{ color: "var(--text-dim)" }} />
      <span className="label-xs">Synced lyrics</span>
    </div>
  );
}

function Empty({ title, body, action, onAction }: { title: string; body: string; action?: string; onAction?: () => void }) {
  return (
    <div className="flex h-full flex-col items-center justify-center text-center">
      <div className="glass grid h-14 w-14 place-items-center rounded-full">
        <Mic2 size={20} style={{ color: "var(--text-muted)" }} />
      </div>
      <h2 className="mt-5 font-display text-xl font-extrabold">{title}</h2>
      <p className="mt-2 max-w-[360px] text-sm leading-relaxed" style={{ color: "var(--text-muted)" }}>
        {body}
      </p>
      {action && onAction && (
        <button
          onClick={onAction}
          className="mt-5 flex items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold transition hover:opacity-90"
          style={{ background: "var(--accent)", color: "var(--on-accent)" }}
        >
          <ExternalLink size={14} />
          {action}
        </button>
      )}
    </div>
  );
}
