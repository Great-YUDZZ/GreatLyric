import { useEffect, useRef, useState } from "react";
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
  const lineRefs = useRef<(HTMLParagraphElement | null)[]>([]);
  const [shift, setShift] = useState(0);

  const lines = lyrics?.synced ?? [];
  const active = findActiveLine(lines, positionSec + offsetMs / 1000);

  useEffect(() => {
    const el = lineRefs.current[active];
    const viewport = viewportRef.current;
    if (!el || !viewport) {
      setShift(0);
      return;
    }
    const target = el.offsetTop + el.offsetHeight / 2 - viewport.clientHeight / 2;
    setShift(-target);
  }, [active, lines.length]);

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
            <p
              key={`${line.timeSec}-${i}`}
              ref={(el) => {
                lineRefs.current[i] = el;
              }}
              onClick={() => onSeek(line.timeSec - offsetMs / 1000)}
              className={`lyric-line cursor-pointer ${i === active ? "active" : i < active ? "past" : ""}`}
            >
              {line.text}
            </p>
          ))}
        </div>
      </div>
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
