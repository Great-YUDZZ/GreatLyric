import type { CSSProperties } from "react";
import { Minus, Music2, X } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";

function region(name: string): CSSProperties {
  return { "--wails-non-client-region": name } as CSSProperties;
}

interface TitleBarProps {
  title: string;
  artist: string;
}

export function TitleBar({ title, artist }: TitleBarProps) {
  return (
    <header className="relative z-10 flex h-12 shrink-0 items-center gap-3 px-4">
      <div className="flex h-full min-w-0 flex-1 items-center gap-2.5" style={region("caption")}>
        <Music2 size={16} className="shrink-0 opacity-80" />
        <span className="font-display text-sm font-extrabold tracking-tight">GreatLyric</span>
        <span className="truncate text-xs" style={{ color: "var(--text-muted)" }}>
          {title ? `${title} · ${artist}` : "Belum ada lagu"}
        </span>
      </div>
      <div className="flex items-center gap-1">
        <button
          className="grid h-8 w-8 place-items-center rounded-full transition hover:bg-white/10"
          onClick={() => void PlayerService.MinimiseWindow()}
          aria-label="Minimize"
        >
          <Minus size={14} />
        </button>
        <button
          className="grid h-8 w-8 place-items-center rounded-full transition hover:bg-red-500/70"
          onClick={() => void PlayerService.Quit()}
          aria-label="Close"
        >
          <X size={14} />
        </button>
      </div>
    </header>
  );
}
