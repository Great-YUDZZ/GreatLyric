import { ExternalLink, Home, ListMusic, Mic2, Plus } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";

export type View = "home" | "lyrics";

interface SidebarProps {
  view: View;
  onNavigate: (view: View) => void;
}

const NAV = [
  { id: "home" as View, label: "Home", icon: Home },
  { id: "lyrics" as View, label: "Synced Lyrics", icon: Mic2 },
];

export function Sidebar({ view, onNavigate }: SidebarProps) {
  return (
    <aside className="glass flex h-full min-h-0 w-[240px] shrink-0 flex-col rounded-[28px] p-3">
      <button
        className="flex items-center justify-center gap-2 rounded-full border px-3 py-2 text-sm font-semibold transition hover:bg-white/10"
        style={{ borderColor: "var(--border-strong)" }}
        onClick={() => void PlayerService.ShowYouTubeMusic()}
      >
        <Plus size={14} />
        Add playlist
      </button>

      <nav className="mt-3 flex flex-col gap-1">
        {NAV.map(({ id, label, icon: Icon }) => (
          <button
            key={id}
            onClick={() => onNavigate(id)}
            className={`flex items-center gap-2.5 rounded-full px-3 py-2 text-left text-sm transition ${
              view === id ? "bg-white/10 font-semibold" : "hover:bg-white/5"
            }`}
          >
            <Icon size={15} className="opacity-80" />
            {label}
          </button>
        ))}
      </nav>

      <div className="mt-6 px-3 label-xs">Playlists</div>
      <div className="mt-3 flex min-h-0 flex-1 flex-col items-start gap-2 overflow-y-auto px-3 text-sm" style={{ color: "var(--text-muted)" }}>
        <div className="flex items-center gap-2">
          <ListMusic size={14} />
          Belum ada playlist
        </div>
        <p className="text-xs leading-relaxed" style={{ color: "var(--text-dim)" }}>
          Playlist dari link YouTube Music masuk di fase berikutnya.
        </p>
      </div>

      <button
        className="mt-3 flex shrink-0 items-center justify-center gap-2 rounded-full px-3 py-2.5 text-sm font-semibold transition hover:bg-white/10"
        style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}
        onClick={() => void PlayerService.ShowYouTubeMusic()}
      >
        <ExternalLink size={14} />
        Open YouTube Music
      </button>
    </aside>
  );
}
