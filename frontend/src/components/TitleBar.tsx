import type { CSSProperties } from "react";
import { Maximize2, Minus, Music2, PanelLeft, X } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import { useLanguage } from "../i18n/LanguageContext";

function draggable(): CSSProperties {
  return { "--wails-draggable": "drag" } as CSSProperties;
}

interface TitleBarProps {
  title: string;
  artist: string;
  onToggleSidebar: () => void;
}

export function TitleBar({ title, artist, onToggleSidebar }: TitleBarProps) {
  const { t } = useLanguage();
  return (
    <header className="relative z-10 flex h-12 shrink-0 items-center gap-2 px-4">
      <button
        className="grid h-8 w-8 place-items-center rounded-full transition hover:bg-white/10"
        onClick={onToggleSidebar}
        aria-label={t("toggleSidebar")}
      >
        <PanelLeft size={15} />
      </button>
      <div className="flex h-full min-w-0 flex-1 items-center gap-2.5" style={draggable()}>
        <Music2 size={16} className="shrink-0 opacity-80" />
        <span className="font-display text-sm font-extrabold tracking-tight">GreatLyric</span>
        <span className="truncate text-xs" style={{ color: "var(--text-muted)" }}>
          {title ? `${title} · ${artist}` : t("noSong")}
        </span>
      </div>
      <div className="flex items-center gap-1">
        <button
          className="grid h-8 w-8 place-items-center rounded-full transition hover:bg-white/10"
          onClick={() => void PlayerService.ToggleFullscreen()}
          aria-label={t("maximize")}
        >
          <Maximize2 size={14} />
        </button>
        <button
          className="grid h-8 w-8 place-items-center rounded-full transition hover:bg-white/10"
          onClick={() => void PlayerService.MinimiseWindow()}
          aria-label={t("minimize")}
        >
          <Minus size={14} />
        </button>
        <button
          className="grid h-8 w-8 place-items-center rounded-full transition hover:bg-red-500/70"
          onClick={() => void PlayerService.Quit()}
          aria-label={t("close")}
        >
          <X size={14} />
        </button>
      </div>
    </header>
  );
}
