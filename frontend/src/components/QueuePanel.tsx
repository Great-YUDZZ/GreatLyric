import { ListMusic, X } from "lucide-react";
import type { PlaylistContents, PlayerState } from "../types";
import { formatTime } from "../lib/format";
import { videoThumb } from "./PlaylistView";

interface QueuePanelProps {
  open: boolean;
  onClose: () => void;
  contents: PlaylistContents | null;
  player: PlayerState | null;
  onPlayItem: (videoID: string) => void;
}

export function QueuePanel({ open, onClose, contents, player, onPlayItem }: QueuePanelProps) {
  const items = contents?.items ?? [];

  return (
    <div
      aria-hidden={!open}
      className={`glass-strong absolute right-0 top-0 z-20 flex h-full w-[360px] max-w-[85%] flex-col rounded-[24px] p-4 transition-transform duration-300 ${
        open ? "translate-x-0" : "translate-x-[calc(100%+16px)]"
      }`}
    >
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <ListMusic size={15} />
          <span className="font-display text-sm font-bold">Antrean</span>
          {items.length > 0 && (
            <span className="mono text-[11px]" style={{ color: "var(--text-dim)" }}>
              {items.length}
            </span>
          )}
        </div>
        <button onClick={onClose} aria-label="Tutup antrean" className="grid h-7 w-7 place-items-center rounded-full transition hover:bg-white/10">
          <X size={14} />
        </button>
      </div>

      <div className="mt-3 min-h-0 flex-1 overflow-y-auto pr-1">
        {items.length === 0 ? (
          <p className="mt-6 px-2 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
            Belum ada antrean. Buka playlist dari sidebar supaya daftar lagunya muncul di sini.
          </p>
        ) : (
          items.map((item, i) => {
            const isCurrent = Boolean(item.videoId) && item.videoId === player?.videoId;
            return (
              <button
                key={`${item.videoId}-${i}`}
                disabled={!item.videoId}
                onClick={() => item.videoId && onPlayItem(item.videoId)}
                className={`flex w-full items-center gap-2.5 rounded-[14px] px-2 py-1.5 text-left transition hover:bg-white/5 disabled:opacity-40 ${
                  isCurrent ? "bg-white/10" : ""
                }`}
              >
                <span className="mono w-5 shrink-0 text-right text-[11px]" style={{ color: "var(--text-dim)" }}>
                  {i + 1}
                </span>
                {item.videoId ? (
                  <img src={videoThumb(item.videoId)} alt="" loading="lazy" className="h-8 w-14 shrink-0 rounded-[6px] object-cover" />
                ) : (
                  <div className="h-8 w-14 shrink-0 rounded-[6px]" style={{ background: "var(--glass-soft)" }} />
                )}
                <div className="min-w-0 flex-1">
                  <div className="truncate text-xs font-semibold" style={isCurrent ? undefined : { color: "var(--text-muted)" }}>
                    {item.title || "Tanpa judul"}
                  </div>
                  <div className="truncate text-[11px]" style={{ color: "var(--text-dim)" }}>
                    {item.artist}
                  </div>
                </div>
                <span className="mono shrink-0 text-[11px]" style={{ color: "var(--text-dim)" }}>
                  {formatTime(item.durationSec)}
                </span>
              </button>
            );
          })
        )}
      </div>
    </div>
  );
}
