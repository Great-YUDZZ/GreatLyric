import { ListMusic, Minus, Pause, Play, Plus, Repeat, Shuffle, SkipBack, SkipForward } from "lucide-react";
import type { PlayerState } from "../types";
import { formatOffset } from "../lib/format";
import { useLanguage } from "../i18n/LanguageContext";

interface PlayerDockProps {
  player: PlayerState | null;
  offsetMs: number;
  /** Repeat mode: 0 off, 1 repeat playlist, 2 repeat one song. */
  repeat: number;
  queueOpen: boolean;
  onChangeOffset: (deltaMs: number) => void;
  onPlayPause: () => void;
  onNext: () => void;
  onPrevious: () => void;
  onShuffle: () => void;
  onCycleRepeat: () => void;
  onToggleQueue: () => void;
}

export function PlayerDock({
  player,
  offsetMs,
  repeat,
  queueOpen,
  onChangeOffset,
  onPlayPause,
  onNext,
  onPrevious,
  onShuffle,
  onCycleRepeat,
  onToggleQueue,
}: PlayerDockProps) {
  const { t } = useLanguage();
  const repeatActive = repeat !== 0;
  const repeatLabel = repeat === 2 ? t("repeatOne") : repeat === 1 ? t("repeatAll") : t("repeatOff");

  return (
    <div className="mt-5 flex flex-col gap-4">
      <div className="flex items-center justify-between px-1">
        <button
          onClick={onShuffle}
          aria-label={t("shuffleQueue")}
          title={t("shuffleQueueHint")}
          className="grid h-9 w-9 place-items-center rounded-full transition hover:bg-white/10"
          style={{ color: "var(--text-muted)" }}
        >
          <Shuffle size={17} />
        </button>
        <button
          onClick={onPrevious}
          aria-label="Previous"
          className="grid h-11 w-11 place-items-center rounded-full transition hover:bg-white/10"
          style={{ color: "var(--text)" }}
        >
          <SkipBack size={22} />
        </button>
        <button
          onClick={onPlayPause}
          className="grid h-14 w-14 place-items-center rounded-full shadow-lg transition hover:opacity-90"
          style={{ background: "var(--accent)", color: "var(--on-accent)" }}
          aria-label={player?.playing ? "Pause" : "Play"}
        >
          {player?.playing ? <Pause size={22} /> : <Play size={22} className="ml-0.5" />}
        </button>
        <button
          onClick={onNext}
          aria-label="Next"
          className="grid h-11 w-11 place-items-center rounded-full transition hover:bg-white/10"
          style={{ color: "var(--text)" }}
        >
          <SkipForward size={22} />
        </button>
        <button
          onClick={onCycleRepeat}
          aria-label={repeatLabel}
          title={repeatLabel}
          aria-pressed={repeatActive}
          className="relative grid h-9 w-9 place-items-center rounded-full transition hover:bg-white/10"
          style={repeatActive ? { color: "var(--accent)" } : { color: "var(--text-muted)" }}
        >
          <Repeat size={17} />
          {repeat === 2 && (
            <span className="absolute -right-0.5 -top-0.5 grid h-3.5 w-3.5 place-items-center rounded-full text-[8px] font-bold" style={{ background: "var(--accent)", color: "var(--on-accent)" }}>
              1
            </span>
          )}
        </button>
      </div>

      <div className="flex items-center justify-between px-1">
        <div className="flex items-center gap-1.5 text-[11px]" style={{ color: "var(--text-muted)" }}>
          <span className="mono mr-0.5">{t("off")} {formatOffset(offsetMs)}</span>
          <button
            onClick={() => onChangeOffset(-100)}
            className="grid h-6 w-6 place-items-center rounded-full transition hover:bg-white/10"
            style={{ border: "1px solid var(--border)" }}
            aria-label="Offset minus 100 ms"
          >
            <Minus size={11} />
          </button>
          <button
            onClick={() => onChangeOffset(100)}
            className="grid h-6 w-6 place-items-center rounded-full transition hover:bg-white/10"
            style={{ border: "1px solid var(--border)" }}
            aria-label="Offset plus 100 ms"
          >
            <Plus size={11} />
          </button>
        </div>
        <button
          onClick={onToggleQueue}
          aria-label={t("queue")}
          title={t("queue")}
          aria-expanded={queueOpen}
          className="grid h-8 w-8 place-items-center rounded-full transition hover:bg-white/10"
          style={queueOpen ? { background: "color-mix(in srgb, var(--accent) 16%, transparent)", color: "var(--accent)" } : { color: "var(--text-muted)" }}
        >
          <ListMusic size={17} />
        </button>
      </div>
    </div>
  );
}
