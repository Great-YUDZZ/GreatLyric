import { useCallback, useEffect, useMemo, useState } from "react";
import { ChevronDown, ListMusic, LogIn, Play, RefreshCw, UserRound } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { AccountPlaylist } from "../types";
import { useLanguage } from "../i18n/LanguageContext";

interface GoogleStatus {
  configured: boolean;
  authorized: boolean;
}

interface AccountViewProps {
  onOpenPlaylist: (id: string, name: string) => void;
}

const FILTERS = ["Playlist", "Podcast", "Lagu", "Album", "Artis", "Profil"];

type SortKey = "recent" | "name" | "count";

export function AccountView({ onOpenPlaylist }: AccountViewProps) {
  const { t } = useLanguage();
  const [status, setStatus] = useState<GoogleStatus | null>(null);
  const [playlists, setPlaylists] = useState<AccountPlaylist[]>([]);
  const [filter, setFilter] = useState("Playlist");
  const [sort, setSort] = useState<SortKey>("recent");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const loadPlaylists = useCallback(async () => {
    setBusy(true);
    setError("");
    try {
      const list = await PlayerService.ListAccountPlaylists();
      setPlaylists((list ?? []) as AccountPlaylist[]);
    } catch (err) {
      setError(String(err));
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    PlayerService.GoogleStatus()
      .then((s) => {
        setStatus(s as GoogleStatus);
        if (s.authorized) void loadPlaylists();
      })
      .catch((err) => setError(String(err)));
  }, [loadPlaylists]);

  const connect = async () => {
    setBusy(true);
    setError("");
    try {
      await PlayerService.ConnectGoogle();
      const s = (await PlayerService.GoogleStatus()) as GoogleStatus;
      setStatus(s);
      if (s.authorized) await loadPlaylists();
    } catch (err) {
      setError(String(err));
    } finally {
      setBusy(false);
    }
  };

  const sorted = useMemo(() => {
    const copy = [...playlists];
    if (sort === "name") copy.sort((a, b) => a.title.localeCompare(b.title));
    if (sort === "count") copy.sort((a, b) => b.itemCount - a.itemCount);
    return copy;
  }, [playlists, sort]);

  return (
    <div className="glass flex h-full min-h-0 flex-col rounded-[28px] p-6">
      <div className="flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <div className="grid h-10 w-10 place-items-center rounded-full" style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}>
            <UserRound size={18} />
          </div>
          <div>
            <div className="label-xs">{t("accountLabel")}</div>
            <div className="text-sm font-semibold" style={{ color: "var(--text-muted)" }}>
              {status?.authorized ? t("connected") : status?.configured ? t("notConnected") : t("noCredentials")}
            </div>
          </div>
        </div>
        {status?.authorized ? (
          <button
            onClick={() => void loadPlaylists()}
            disabled={busy}
            className="flex items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold transition hover:bg-white/10 disabled:opacity-50"
            style={{ border: "1px solid var(--border-strong)" }}
          >
            <RefreshCw size={14} className={busy ? "animate-spin" : ""} />
            {t("reload")}
          </button>
        ) : (
          <button
            onClick={() => void connect()}
            disabled={busy || !status?.configured}
            className="flex items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold transition hover:opacity-90 disabled:opacity-40"
            style={{ background: "var(--accent)", color: "var(--on-accent)" }}
          >
            <LogIn size={14} />
            {busy ? t("connectingGoogle") : t("connectGoogle")}
          </button>
        )}
      </div>

      <div className="mt-5 flex gap-6 text-sm font-semibold" style={{ borderBottom: "1px solid var(--border)" }}>
        <button className="pb-2.5" style={{ borderBottom: "2px solid var(--text)" }}>
          {t("collection")}
        </button>
        <button className="pb-2.5" disabled style={{ color: "var(--text-dim)" }}>
          {t("downloads")}
        </button>
      </div>

      <div className="mt-4 flex flex-wrap items-center gap-2">
        {FILTERS.map((f) => {
          const isActive = f === filter;
          const enabled = f === "Playlist";
          return (
            <button
              key={f}
              disabled={!enabled}
              onClick={() => enabled && setFilter(f)}
              className="rounded-full px-3.5 py-1.5 text-xs font-semibold transition disabled:opacity-40 hover:enabled:bg-white/10"
              style={{
                border: `1px solid ${isActive ? "var(--border-strong)" : "var(--border)"}`,
                background: isActive ? "var(--glass-soft)" : "transparent",
              }}
            >
              {f}
            </button>
          );
        })}
        <div className="ml-auto relative">
          <select
            value={sort}
            onChange={(e) => setSort(e.target.value as SortKey)}
            className="appearance-none rounded-full py-1.5 pl-3.5 pr-8 text-xs font-semibold outline-none"
            style={{ background: "var(--glass-soft)", border: "1px solid var(--border-strong)", color: "var(--text)" }}
          >
            <option value="recent">{t("sortRecent")}</option>
            <option value="name">{t("sortName")}</option>
            <option value="count">{t("sortCount")}</option>
          </select>
          <ChevronDown size={13} className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2" />
        </div>
      </div>

      {error && (
        <p className="mt-4 rounded-[14px] px-3 py-2 text-xs" style={{ background: "rgba(248,113,113,0.12)", color: "#fca5a5" }}>
          {error}
        </p>
      )}

      <div className="mt-5 min-h-0 flex-1 overflow-y-auto pr-1">
        {sorted.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center text-center">
            <div className="glass grid h-14 w-14 place-items-center rounded-full">
              <ListMusic size={20} style={{ color: "var(--text-muted)" }} />
            </div>
            <p className="mt-4 max-w-[380px] text-sm leading-relaxed" style={{ color: "var(--text-muted)" }}>
              {status?.authorized
                ? busy
                  ? t("loadingAccountPlaylists")
                  : t("noAccountPlaylists")
                : t("connectAccountHint")}
            </p>
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-x-5 gap-y-6 md:grid-cols-3 xl:grid-cols-4">
            {sorted.map((pl) => (
              <button key={pl.id} onClick={() => onOpenPlaylist(pl.id, pl.title)} className="group text-left">
                <div className="relative aspect-square overflow-hidden rounded-[16px]" style={{ background: "var(--glass-soft)" }}>
                  <PlaylistMosaic playlist={pl} />
                  <div className="absolute inset-0 grid place-items-center bg-black/0 opacity-0 transition group-hover:bg-black/25 group-hover:opacity-100">
                    <span className="grid h-10 w-10 place-items-center rounded-full bg-white text-[#160f29] shadow-lg">
                      <Play size={16} className="ml-0.5" />
                    </span>
                  </div>
                </div>
                <div className="mt-2.5 px-0.5">
                  <div className="truncate text-sm font-semibold">{pl.title}</div>
                  <div className="truncate text-xs" style={{ color: "var(--text-muted)" }}>
                    {t("playlistLabel")} · {t("songCount", { count: pl.itemCount })}
                  </div>
                </div>
              </button>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

function PlaylistMosaic({ playlist }: { playlist: AccountPlaylist }) {
  const covers = (playlist.itemCovers ?? []).filter(Boolean).slice(0, 4);
  if (covers.length >= 2) {
    return (
      <div className="grid h-full w-full grid-cols-2">
        {[0, 1, 2, 3].map((i) =>
          covers[i] ? (
            <img key={i} src={covers[i]} alt="" loading="lazy" className="h-full w-full object-cover" />
          ) : (
            <div key={i} style={{ background: "var(--glass-soft)" }} />
          ),
        )}
      </div>
    );
  }
  if (playlist.coverUrl) {
    return (
      <img
        src={playlist.coverUrl}
        alt=""
        referrerPolicy="no-referrer"
        loading="lazy"
        className="h-full w-full object-cover transition duration-300 group-hover:scale-[1.03]"
      />
    );
  }
  return (
    <div className="grid h-full w-full place-items-center">
      <ListMusic size={28} style={{ color: "var(--text-dim)" }} />
    </div>
  );
}
