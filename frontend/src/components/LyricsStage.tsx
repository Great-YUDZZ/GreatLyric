import { memo, useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { ExternalLink, Mic2 } from "lucide-react";
import type { LyricsResult, PlayerState } from "../types";
import { findActiveLine } from "../lib/activeLine";

interface LyricsStageProps {
  lyrics: LyricsResult | null;
  player: PlayerState | null;
  positionSec: number;
  offsetMs: number;
  onSeek: (sec: number) => void;
  onOpenYouTube: () => void;
}

export function LyricsStage({ lyrics, player, positionSec, offsetMs, onSeek, onOpenYouTube }: LyricsStageProps) {
  const viewportRef = useRef<HTMLDivElement | null>(null);
  const lineRefs = useRef<(HTMLButtonElement | null)[]>([]);
  const shiftRef = useRef(0);
  const animRef = useRef<number | null>(null);
  const [shift, setShift] = useState(0);
  const [pendingSeek, setPendingSeek] = useState<number | null>(null);

  const lines = lyrics?.synced ?? [];

  // After clicking a line, use its timestamp right away instead of waiting
  // for the player to report the new position.
  const displayPos = pendingSeek ?? positionSec;
  const active = findActiveLine(lines, displayPos + offsetMs / 1000);

  useEffect(() => {
    if (pendingSeek === null) return;
    if (Math.abs(positionSec - pendingSeek) < 1.5) {
      setPendingSeek(null);
      return;
    }
    const timer = setTimeout(() => setPendingSeek(null), 4000);
    return () => clearTimeout(timer);
  }, [positionSec, pendingSeek]);

  // Short, immediate tween for the scroll. It starts on the same frame as the
  // click, so there is motion but no visible delay.
  const animateShift = (target: number) => {
    if (animRef.current !== null) {
      cancelAnimationFrame(animRef.current);
      animRef.current = null;
    }
    const from = shiftRef.current;
    const delta = target - from;
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (Math.abs(delta) < 1 || reduced) {
      shiftRef.current = target;
      setShift(target);
      return;
    }
    const duration = 360;
    const start = performance.now();
    const step = (now: number) => {
      const p = Math.min(1, (now - start) / duration);
      const eased = 1 - Math.pow(1 - p, 3);
      const value = from + delta * eased;
      shiftRef.current = value;
      setShift(value);
      animRef.current = p < 1 ? requestAnimationFrame(step) : null;
    };
    animRef.current = requestAnimationFrame(step);
  };

  useEffect(() => {
    return () => {
      if (animRef.current !== null) cancelAnimationFrame(animRef.current);
    };
  }, []);

  useLayoutEffect(() => {
    const el = lineRefs.current[active];
    const viewport = viewportRef.current;
    if (!el || !viewport) {
      animateShift(0);
      return;
    }
    // Anchor the active line at 44% of the stage height, like the reference.
    const anchor = viewport.clientHeight * 0.44;
    const target = -(el.offsetTop + el.offsetHeight / 2 - anchor);
    animateShift(target);
  }, [active, lines.length]);

  const registerRef = useCallback((index: number, el: HTMLButtonElement | null) => {
    lineRefs.current[index] = el;
  }, []);

  const handleSelect = useCallback(
    (index: number) => {
      const line = lines[index];
      if (!line) return;
      const target = line.timeSec - offsetMs / 1000;
      setPendingSeek(target);
      onSeek(target);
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
      <div ref={viewportRef} className="lyrics-viewport relative mt-4 min-h-0 flex-1 overflow-hidden">
        <div className="lyrics-track absolute inset-x-0 top-0 px-1" style={{ transform: `translateY(${shift}px)` }}>
          {lines.map((line, i) => (
            <LyricRow
              key={`${line.timeSec}-${i}`}
              text={line.text}
              index={i}
              active={active}
              onSelect={handleSelect}
              registerRef={registerRef}
            />
          ))}
        </div>
      </div>
    </div>
  );
}

interface LyricRowProps {
  text: string;
  index: number;
  active: number;
  onSelect: (index: number) => void;
  registerRef: (index: number, el: HTMLButtonElement | null) => void;
}

// Memoised so the 5x/second position updates do not re-render every row.
const LyricRow = memo(function LyricRow({ text, index, active, onSelect, registerRef }: LyricRowProps) {
  const isActive = index === active;
  const dist = active >= 0 ? Math.abs(index - active) : index;
  const visible = dist <= 4;
  const blurPx = isActive ? 0 : Math.min(4.5, dist * 1.15);
  const opacity = isActive ? 1 : Math.max(0.12, 0.72 - dist * 0.14);
  const scale = isActive ? 1 : Math.max(0.8, 0.96 - dist * 0.038);

  return (
    <button
      ref={(el) => registerRef(index, el)}
      onClick={() => onSelect(index)}
      className="lyric-row group relative block w-full text-center font-display tracking-[-0.02em] motion-reduce:transition-none"
      style={{
        padding: "10px 0",
        fontSize: "clamp(20px, 2.2vw, 32px)",
        lineHeight: 1.22,
        opacity: visible ? opacity : 0,
        filter: blurPx > 0 ? `blur(${blurPx.toFixed(2)}px)` : "none",
        transform: `scale(${scale.toFixed(3)})`,
        pointerEvents: visible ? "auto" : "none",
        color: isActive ? "var(--text)" : "var(--text-muted)",
        fontWeight: isActive ? 800 : 700,
        // Blur is intentionally not transitioned: animating it on many rows
        // at once is the main jank source in WebKitGTK.
        transition: "opacity 300ms ease, transform 300ms ease, color 300ms ease",
      }}
    >
      {text}
      <span
        aria-hidden="true"
        className="absolute bottom-0 left-1/2 block h-px w-12 -translate-x-1/2 rounded-full transition-opacity duration-500"
        style={{ background: "var(--text)", opacity: isActive ? 0.65 : 0 }}
      />
    </button>
  );
});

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
