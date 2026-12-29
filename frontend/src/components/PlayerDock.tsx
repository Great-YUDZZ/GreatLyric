import { Minus, Pause, Play, Plus, SkipBack, SkipForward } from "lucide-react";
import type { PlayerState } from "../types";
import { formatOffset } from "../lib/format";
import { useLanguage } from "../i18n/LanguageContext";

interface PlayerDockProps {
  player: PlayerState | null;
  offsetMs: number;
  onChangeOffset: (deltaMs: number) => void;
  onPlayPause: () => void;
  onNext: () => void;
  onPrevious: () => void;
}

export function PlayerDock({ player, offsetMs, onChangeOffset, onPlayPause, onNext, onPrevious }: PlayerDockProps) {
  const { t } = useLanguage();
  return (
    <div className="flex flex-col items-center gap-3">
      <div className="glass-strong flex items-center gap-2 rounded-full px-3 py-2">
        <DockButton label="Previous" onClick={onPrevious}>
          <SkipBack size={16} />
        </DockButton>
        <button
          onClick={onPlayPause}
          className="grid h-11 w-11 place-items-center rounded-full transition hover:opacity-90"
          style={{ background: "var(--accent)", color: "var(--on-accent)" }}
          aria-label={player?.playing ? "Pause" : "Play"}
        >
          {player?.playing ? <Pause size={17} /> : <Play size={17} className="ml-0.5" />}
        </button>
        <DockButton label="Next" onClick={onNext}>
          <SkipForward size={16} />
        </DockButton>
      </div>

      <div className="flex items-center gap-2 text-[11px]" style={{ color: "var(--text-muted)" }}>
        <span className="mono">{t("off")} {formatOffset(offsetMs)}</span>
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
    </div>
  );
}

function DockButton({ children, label, onClick }: { children: React.ReactNode; label: string; onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      aria-label={label}
      className="grid h-9 w-9 place-items-center rounded-full transition hover:bg-white/10"
    >
      {children}
    </button>
  );
}
