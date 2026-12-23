import { useEffect, useMemo, useState } from "react";
import { Check, ExternalLink, Home, ListMusic, Mic2, Pencil, Plus, Settings, Trash2, UserRound, X } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import { usePlaylists } from "../hooks/usePlaylists";
import type { AccountPlaylist, Playlist } from "../types";

export type View = "home" | "lyrics" | "playlist" | "account" | "settings";

interface SidebarProps {
  view: View;
  onNavigate: (view: View) => void;
  onOpenPlaylist: (playlist: Playlist) => void;
  selectedID?: string | null;
}

const NAV = [
  { id: "home" as View, label: "Home", icon: Home },
  { id: "lyrics" as View, label: "Synced Lyrics", icon: Mic2 },
  { id: "account" as View, label: "Akun YouTube", icon: UserRound },
];

const inputClass = "w-full rounded-full px-3 py-1.5 text-xs outline-none";
const inputStyle = { background: "var(--glass-soft)", border: "1px solid var(--border-strong)", color: "var(--text)" };

interface MergedPlaylist {
  id: string;
  name: string;
  cover?: string;
  manual: boolean;
}

export function Sidebar({ view, onNavigate, onOpenPlaylist, selectedID }: SidebarProps) {
  const { playlists, add, rename, remove } = usePlaylists();
  const [adding, setAdding] = useState(false);
  const [name, setName] = useState("");
  const [link, setLink] = useState("");
  const [error, setError] = useState("");
  const [editingID, setEditingID] = useState<string | null>(null);
  const [editName, setEditName] = useState("");
  const [confirmID, setConfirmID] = useState<string | null>(null);
  const [accountPlaylists, setAccountPlaylists] = useState<AccountPlaylist[]>([]);

  useEffect(() => {
    let alive = true;
    PlayerService.GoogleStatus()
      .then((s) => {
        if (!alive || !s.authorized) return;
        return PlayerService.ListAccountPlaylists().then((list) => {
          if (alive) setAccountPlaylists((list ?? []) as AccountPlaylist[]);
        });
      })
      .catch(console.error);
    return () => {
      alive = false;
    };
  }, []);

  // Manual and account playlists share one list, deduplicated by ID.
  const merged = useMemo<MergedPlaylist[]>(() => {
    const map = new Map<string, MergedPlaylist>();
    for (const pl of playlists) {
      map.set(pl.id, { id: pl.id, name: pl.name, manual: true });
    }
    for (const pl of accountPlaylists) {
      const existing = map.get(pl.id);
      map.set(pl.id, {
        id: pl.id,
        name: existing?.name ?? pl.title,
        cover: pl.coverUrl || pl.itemCovers?.[0],
        manual: existing?.manual ?? false,
      });
    }
    return [...map.values()];
  }, [playlists, accountPlaylists]);

  const submitAdd = async () => {
    setError("");
    try {
      await add(name, link);
      setAdding(false);
      setName("");
      setLink("");
    } catch (err) {
      setError(String(err));
    }
  };

  const submitRename = async (id: string) => {
    setError("");
    try {
      await rename(id, editName);
      setEditingID(null);
    } catch (err) {
      setError(String(err));
    }
  };

  return (
    <aside className="glass flex h-full min-h-0 w-[240px] shrink-0 flex-col rounded-[28px] p-3">
      <button
        className="flex items-center justify-center gap-2 rounded-full border px-3 py-2 text-sm font-semibold transition hover:bg-white/10"
        style={{ borderColor: "var(--border-strong)" }}
        onClick={() => setAdding((open) => !open)}
      >
        <Plus size={14} />
        Add playlist
      </button>

      {adding && (
        <div className="mt-2 flex flex-col gap-2 px-1">
          <input className={inputClass} style={inputStyle} placeholder="Nama playlist" value={name} onChange={(e) => setName(e.target.value)} />
          <input
            className={inputClass}
            style={inputStyle}
            placeholder="Tempel link YouTube Music"
            value={link}
            onChange={(e) => setLink(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") void submitAdd();
            }}
          />
          <div className="flex gap-2">
            <button
              onClick={() => void submitAdd()}
              className="flex flex-1 items-center justify-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-semibold"
              style={{ background: "var(--accent)", color: "var(--on-accent)" }}
            >
              <Check size={12} /> Simpan
            </button>
            <button
              onClick={() => {
                setAdding(false);
                setError("");
              }}
              className="grid h-7 w-7 place-items-center rounded-full"
              style={{ border: "1px solid var(--border)" }}
              aria-label="Batal"
            >
              <X size={12} />
            </button>
          </div>
        </div>
      )}

      {error && (
        <p className="mt-2 px-1 text-[11px] leading-snug" style={{ color: "#fca5a5" }}>
          {error}
        </p>
      )}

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
      <div className="mt-3 flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto px-1 text-sm" style={{ color: "var(--text-muted)" }}>
        {merged.length === 0 && (
          <>
            <div className="flex items-center gap-2 px-2">
              <ListMusic size={14} />
              Belum ada playlist
            </div>
            <p className="px-2 text-xs leading-relaxed" style={{ color: "var(--text-dim)" }}>
              Tempel link playlist YouTube Music lewat tombol di atas, atau hubungkan akunmu di menu Akun YouTube.
            </p>
          </>
        )}

        {merged.map((pl) => (
          <div key={pl.id} className="group flex items-center gap-1 rounded-full px-2 py-1.5 transition hover:bg-white/5">            {editingID === pl.id ? (
              <>
                <input
                  autoFocus
                  className={inputClass}
                  style={inputStyle}
                  value={editName}
                  onChange={(e) => setEditName(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") void submitRename(pl.id);
                    if (e.key === "Escape") setEditingID(null);
                  }}
                />
                <IconButton label="Simpan" onClick={() => void submitRename(pl.id)}>
                  <Check size={12} />
                </IconButton>
              </>
            ) : confirmID === pl.id ? (
              <>
                <span className="flex-1 truncate px-1 text-xs">Hapus playlist ini?</span>
                <IconButton label="Hapus" onClick={() => void remove(pl.id).then(() => setConfirmID(null))}>
                  <Check size={12} />
                </IconButton>
                <IconButton label="Batal" onClick={() => setConfirmID(null)}>
                  <X size={12} />
                </IconButton>
              </>
            ) : (
              <>
                <button
                  onClick={() => onOpenPlaylist(pl)}
                  className="flex min-w-0 flex-1 items-center gap-2 text-left"
                  title="Buka playlist"
                >
                  <PlaylistThumb cover={pl.cover} />
                  <span className={`truncate ${selectedID === pl.id ? "font-semibold" : ""}`} style={selectedID === pl.id ? { color: "var(--text)" } : undefined}>
                    {pl.name}
                  </span>
                </button>
                {pl.manual && (
                  <div className="flex items-center gap-0.5 opacity-0 transition group-hover:opacity-100">
                  <IconButton
                    label="Ganti nama"
                    onClick={() => {
                      setEditingID(pl.id);
                      setEditName(pl.name);
                    }}
                  >
                    <Pencil size={11} />
                  </IconButton>
                  <IconButton label="Hapus" onClick={() => setConfirmID(pl.id)}>
                    <Trash2 size={11} />
                  </IconButton>
                </div>
                )}
              </>
            )}
          </div>
        ))}
      </div>

      <div className="mt-3 flex shrink-0 items-center gap-2">
        <button
          className="flex flex-1 items-center justify-center gap-2 rounded-full px-3 py-2.5 text-sm font-semibold transition hover:bg-white/10"
          style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}
          onClick={() => void PlayerService.ShowYouTubeMusic()}
        >
          <ExternalLink size={14} />
          Open YouTube Music
        </button>
        <button
          onClick={() => onNavigate("settings")}
          aria-label="Settings"
          className="grid h-9 w-9 shrink-0 place-items-center rounded-full transition hover:bg-white/10"
          style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}
        >
          <Settings size={15} />
        </button>
      </div>
    </aside>
  );
}

function IconButton({ children, label, onClick }: { children: React.ReactNode; label: string; onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      aria-label={label}
      className="grid h-6 w-6 shrink-0 place-items-center rounded-full transition hover:bg-white/10"
    >
      {children}
    </button>
  );
}

function PlaylistThumb({ cover }: { cover?: string }) {
  if (cover) {
    return <img src={cover} alt="" referrerPolicy="no-referrer" className="h-6 w-6 shrink-0 rounded-[6px] object-cover" />;
  }
  return (
    <span className="grid h-6 w-6 shrink-0 place-items-center rounded-[6px]" style={{ background: "var(--glass-soft)" }}>
      <ListMusic size={12} />
    </span>
  );
}
