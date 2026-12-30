import { ListMusic, Play, RotateCcw, Shuffle } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { Playlist, PlaylistContents, PlayerState } from "../types";
import { formatTime } from "../lib/format";
import { useLanguage } from "../i18n/LanguageContext";

interface PlaylistViewProps {
  playlist: Playlist | null;
  contents: PlaylistContents | null;
  player: PlayerState | null;
  onPlayAll: () => void;
  onPlayShuffled: () => void;
  onPlayItem: (videoID: string) => void;
}

export function videoThumb(videoID: string): string {
  return `https://i.ytimg.com/vi/${videoID}/mqdefault.jpg`;
}

export function PlaylistView({ playlist, contents, player, onPlayAll, onPlayShuffled, onPlayItem }: PlaylistViewProps) {
  const { t } = useLanguage();
  const items = contents?.items ?? [];

  return (
    <div className="glass flex h-full min-h-0 flex-col rounded-[28px] p-6">
      <div className="flex items-center gap-5">
        <PlaylistCover videoIDs={items.map((item) => item.videoId)} size={120} />
        <div className="min-w-0 flex-1">
          <div className="label-xs">{t("playlistLabel")}</div>
          <h1 className="mt-1 truncate font-display text-3xl font-extrabold tracking-tight">{playlist?.name ?? "Playlist"}</h1>
          <div className="mt-1 text-sm" style={{ color: "var(--text-muted)" }}>
            {items.length > 0 ? t("songCount", { count: items.length }) : t("loadingPlaylist")}
          </div>
          <div className="mt-4 flex gap-2">
            <button
              onClick={onPlayAll}
              className="flex items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold transition hover:opacity-90"
              style={{ background: "var(--accent)", color: "var(--on-accent)" }}
            >
              <Play size={14} className="ml-0.5" />
              {t("playAll")}
            </button>
            <button
              onClick={onPlayShuffled}
              className="flex items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold transition hover:bg-white/10"
              style={{ border: "1px solid var(--border-strong)" }}
            >
              <Shuffle size={14} />
              {t("shufflePlay")}
            </button>
            <button
              onClick={() => void PlayerService.ShowYouTubeMusic()}
              className="rounded-full px-4 py-2 text-sm font-semibold transition hover:bg-white/10"
              style={{ border: "1px solid var(--border-strong)" }}
            >
              {t("openInYT")}
            </button>
            {playlist && (
              <button
                onClick={() => void PlayerService.RefreshPlaylist(playlist.id).catch(console.error)}
                title={t("reloadContentsTitle")}
                className="flex items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold transition hover:bg-white/10"
                style={{ border: "1px solid var(--border-strong)" }}
              >
                <RotateCcw size={14} />
                {t("reloadContents")}
              </button>
            )}
          </div>
        </div>
      </div>

      <div className="mt-6 min-h-0 flex-1 overflow-y-auto pr-1">
        {items.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center text-center">
            <div className="glass grid h-14 w-14 place-items-center rounded-full">
              <ListMusic size={20} style={{ color: "var(--text-muted)" }} />
            </div>
            <p className="mt-4 max-w-[340px] text-sm leading-relaxed" style={{ color: "var(--text-muted)" }}>
              {t("playlistEmptyBody")}
            </p>
          </div>
        ) : (
          items.map((item, i) => {
            const isCurrent = Boolean(item.videoId) && item.videoId === player?.videoId;
            return (
              <button
                key={`${item.videoId}-${i}`}
                disabled={!item.videoId}
                onClick={() => item.videoId && onPlayItem(item.videoId)}
                className={`flex w-full items-center gap-3 rounded-[16px] px-3 py-2 text-left transition hover:bg-white/5 disabled:opacity-40 ${
                  isCurrent ? "bg-white/10" : ""
                }`}
              >
                <span className="mono w-6 shrink-0 text-right text-xs" style={{ color: "var(--text-dim)" }}>
                  {i + 1}
                </span>
                {item.videoId ? (
                  <img src={videoThumb(item.videoId)} alt="" loading="lazy" className="h-10 w-16 shrink-0 rounded-[8px] object-cover" />
                ) : (
                  <div className="h-10 w-16 shrink-0 rounded-[8px]" style={{ background: "var(--glass-soft)" }} />
                )}
                <div className="min-w-0 flex-1">
                  <div className="truncate text-sm font-semibold" style={isCurrent ? undefined : { color: "var(--text-muted)" }}>
                    {item.title || t("untitled")}
                  </div>
                  <div className="truncate text-xs" style={{ color: "var(--text-dim)" }}>
                    {item.artist}
                  </div>
                </div>
                <span className="mono shrink-0 text-xs" style={{ color: "var(--text-muted)" }}>
                  {item.durationSec > 0 ? formatTime(item.durationSec) : "-:--"}
                </span>
              </button>
            );
          })
        )}
      </div>
    </div>
  );
}

function PlaylistCover({ videoIDs, size }: { videoIDs: string[]; size: number }) {
  const thumbs = videoIDs.filter(Boolean).slice(0, 4);
  if (thumbs.length === 0) {
    return (
      <div
        className="grid shrink-0 place-items-center rounded-[20px]"
        style={{ width: size, height: size, background: "var(--glass-soft)", border: "1px solid var(--border)" }}
      >
        <ListMusic size={36} style={{ color: "var(--text-dim)" }} />
      </div>
    );
  }
  if (thumbs.length === 1) {
    return <img src={videoThumb(thumbs[0])} alt="" className="shrink-0 rounded-[20px] object-cover" style={{ width: size, height: size }} />;
  }
  return (
    <div className="grid shrink-0 grid-cols-2 gap-0.5 overflow-hidden rounded-[20px]" style={{ width: size, height: size }}>
      {[0, 1, 2, 3].map((i) => (thumbs[i] ? (
        <img key={i} src={videoThumb(thumbs[i])} alt="" className="h-full w-full object-cover" />
      ) : (
        <div key={i} style={{ background: "var(--glass-soft)" }} />
      )))}
    </div>
  );
}
