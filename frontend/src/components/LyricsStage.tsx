import { Fragment, memo, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { ExternalLink, LocateFixed, Mic2, Music2 } from "lucide-react";
import type { LyricLine, LyricsResult, PlayerState } from "../types";
import { findActiveLine } from "../lib/activeLine";
import { useLanguage } from "../i18n/LanguageContext";
import { useRicsTheme } from "../hooks/useRicsTheme";
import { useReducedMotion } from "../hooks/useReducedMotion";
import { toBraccatoLyrics } from "../rics/adapter";
import { RicsStage } from "../rics/RicsStage";

interface LyricsStageProps {
  lyrics: LyricsResult | null;
  player: PlayerState | null;
  getPosition: () => number;
  offsetMs: number;
  positionSec?: number;
  immersive?: boolean;
  onSeek: (sec: number) => void;
  onOpenYouTube: () => void;
}

const ANCHOR = 0.44;
const GAP_FOR_INSTRUMENTAL = 8;

export function LyricsStage({ lyrics, player, getPosition, offsetMs, positionSec = 0, immersive = false, onSeek, onOpenYouTube }: LyricsStageProps) {
  const { t } = useLanguage();
  const reducedMotion = useReducedMotion();
  const { activeID: ricsID, source: ricsSource, isDom } = useRicsTheme();
  const [ricsUnavailable, setRicsUnavailable] = useState(false);
  const braccatoLyrics = useMemo(() => toBraccatoLyrics(lyrics, offsetMs / 1000), [lyrics, offsetMs]);
  useEffect(() => { setRicsUnavailable(false); }, [ricsID, ricsSource]);
  const songKey = useMemo(
    () => [player?.videoId || "", player?.artist || "", player?.title || ""].join("|"),
    [player?.videoId, player?.artist, player?.title],
  );
  const viewportRef = useRef<HTMLDivElement | null>(null);
  const lineRefs = useRef<(HTMLButtonElement | null)[]>([]);
  const animRef = useRef<number | null>(null);
  const lastProgrammatic = useRef(0);
  const lastClickAt = useRef(0);
  const [following, setFollowing] = useState(true);
  const [padY, setPadY] = useState(0);
  const [active, setActive] = useState(-1);
  const [browseFocus, setBrowseFocus] = useState(-1);

  const lines = lyrics?.synced ?? [];

  // Poll the live clock at 10 Hz and only re-render when the line changes.
  useEffect(() => {
    let raf = 0;
    let last = 0;
    const tick = (now: number) => {
      if (now - last >= 100) {
        last = now;
        const pos = getPosition() + offsetMs / 1000;
        const index = findActiveLine(lines, pos);
        setActive((prev) => (prev === index ? prev : index));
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
        title={t("noSongLyricsTitle")}
        body={t("noSongLyricsBody")}
        action={t("openYouTube")}
        onAction={onOpenYouTube}
      />
    );
  }
  if (!lyrics) {
    return <Empty title={t("searchingLyrics")} body={t("waitingLyrics", { title: player.title })} />;
  }
  if (lyrics.status === "not_found") {
    return (
      <Empty
        title={t("lyricsNotFound")}
        body={t("lyricsNotFoundBody")}
        action={t("openYouTube")}
        onAction={onOpenYouTube}
      />
    );
  }
  if (lyrics.status === "plain_only" && lyrics.plain) {
    return (
      <div className="flex h-full flex-col">
        <StageLabel />
        <PlainLyrics text={lyrics.plain} />
      </div>
    );
  }

  if (!isDom && ricsSource && !ricsUnavailable && lyrics.synced?.length) {
    return (
      <div className="flex h-full min-h-0 flex-col">
        <StageLabel />
        <div className="relative mt-4 min-h-0 flex-1">
          <RicsStage
            source={ricsSource}
            lyrics={braccatoLyrics}
            songKey={songKey}
            positionSec={positionSec}
            playing={Boolean(player.playing)}
            pausedPositionSec={getPosition()}
            offsetSec={offsetMs / 1000}
            immersive={immersive}
            reducedMotion={reducedMotion}
            onSeek={onSeek}
            onUnavailable={() => setRicsUnavailable(true)}
            onUserScroll={() => setFollowing(false)}
          />
          {!following && (
            <button
              onClick={() => setFollowing(true)}
              className="glass-strong absolute bottom-3 left-1/2 flex -translate-x-1/2 items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold"
            >
              <LocateFixed size={13} />
              {t("syncToLyric")}
            </button>
          )}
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
                  focus={following ? active : browseFocus}
                  browsing={!following}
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
            {t("syncToLyric")}
          </button>
        )}
      </div>
    </div>
  );
}

interface LyricRowProps {
  line: LyricLine;
  index: number;
  focus: number;
  browsing: boolean;
  onSelect: (index: number) => void;
  registerRef: (index: number, el: HTMLButtonElement | null) => void;
}

const LyricRow = memo(function LyricRow({ line, index, focus, browsing, onSelect, registerRef }: LyricRowProps) {
  const isFocus = index === focus;
  const dist = focus >= 0 ? Math.abs(index - focus) : index;
  const visible = browsing || dist <= 5;
  const blurPx = isFocus ? 0 : Math.min(4.5, dist * 1.15);
  const opacity = isFocus ? 1 : Math.max(0.12, 0.72 - dist * 0.14);
  const scale = isFocus ? 1 : Math.max(0.8, 0.96 - dist * 0.038);
  const lineColor = isFocus ? singerColor(line.singer ?? 0) : "var(--text-muted)";

  return (
    <button
      ref={(el) => registerRef(index, el)}
      onClick={() => onSelect(index)}
      dir="auto"
      className="lyric-row group relative block w-full text-center font-display tracking-[-0.02em] motion-reduce:transition-none"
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
      {line.text}
    </button>
  );
});

function singerColor(singer: number): string {
  return singer > 0 ? "var(--singer-2)" : "var(--text)";
}

// Unsynchronised lyrics scroll at a reading pace until the user takes over.
function PlainLyrics({ text }: { text: string }) {
  const { t } = useLanguage();
  const ref = useRef<HTMLDivElement | null>(null);
  const [auto, setAuto] = useState(true);

  useEffect(() => {
    if (!auto) return;
    const el = ref.current;
    if (!el) return;
    let resetTimer = 0;
    const id = window.setInterval(() => {
      const max = el.scrollHeight - el.clientHeight;
      if (max <= 0) return;
      if (el.scrollTop >= max - 4) {
        window.clearTimeout(resetTimer);
        resetTimer = window.setTimeout(() => el.scrollTo({ top: 0, behavior: "smooth" }), 2000);
        return;
      }
      el.scrollBy({ top: Math.max(24, el.clientHeight * 0.09), behavior: "smooth" });
    }, 4000);
    return () => {
      window.clearInterval(id);
      window.clearTimeout(resetTimer);
    };
  }, [auto, text]);

  return (
    <div className="relative mt-4 min-h-0 flex-1">
      <div
        ref={ref}
        onWheel={() => setAuto(false)}
        onTouchMove={() => setAuto(false)}
        className="h-full overflow-y-auto whitespace-pre-wrap pr-2 text-[15px] leading-relaxed"
        style={{ color: "var(--text-muted)" }}
      >
        {text}
      </div>
      <button
        onClick={() => setAuto((a) => !a)}
        className="glass-strong absolute bottom-2 right-2 rounded-full px-3 py-1 text-[11px] font-semibold"
      >
        {auto ? t("pauseAutoScroll") : t("resumeAutoScroll")}
      </button>
    </div>
  );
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
  const { t } = useLanguage();
  return (
    <div className="flex items-center gap-2">
      <Mic2 size={13} style={{ color: "var(--text-dim)" }} />
      <span className="label-xs">{t("syncedLyrics")}</span>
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
