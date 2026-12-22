import { Film, Music2 } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { PlayerState } from "../types";
import { formatTime } from "../lib/format";

interface AlbumCardProps {
  player: PlayerState | null;
  positionSec: number;
  onSeek: (sec: number) => void;
}

export function AlbumCard({ player, positionSec, onSeek }: AlbumCardProps) {
  const duration = player?.durationSec ?? 0;
  const pct = duration > 0 ? Math.min(100, (positionSec / duration) * 100) : 0;
  const canVideo = Boolean(player?.videoId);

  const seek = (event: React.MouseEvent<HTMLDivElement>) => {
    if (!duration) return;
    const rect = event.currentTarget.getBoundingClientRect();
    const ratio = (event.clientX - rect.left) / rect.width;
    onSeek(Math.max(0, Math.min(1, ratio)) * duration);
  };

  return (
    <div className="relative">
      {player?.cover && (
        <div
          className="pointer-events-none absolute inset-x-6 top-3 h-[62%] rounded-[36px] opacity-50 blur-3xl"
          style={{ backgroundImage: `url(${player.cover})`, backgroundSize: "cover", backgroundPosition: "center" }}
          aria-hidden="true"
        />
      )}
      <div className="glass relative rounded-[24px] p-4">
        <div className="relative aspect-square overflow-hidden rounded-[20px]">
          {player?.cover ? (
            <img src={player.cover} alt="" referrerPolicy="no-referrer" className="h-full w-full object-cover" />
          ) : (
            <div className="grid h-full w-full place-items-center" style={{ background: "var(--glass-soft)" }}>
              <Music2 size={56} style={{ color: "var(--text-dim)" }} />
            </div>
          )}
          {canVideo && (
            <button
              onClick={() => player?.videoId && void PlayerService.OpenVideo(player.videoId)}
              className="glass-strong absolute right-2 top-2 grid h-8 w-8 place-items-center rounded-full"
              aria-label="Tampilkan video lagu"
            >
              <Film size={14} />
            </button>
          )}
        </div>

        <div className="mt-4 px-1 text-center">
          <div className="truncate font-display text-lg font-extrabold">{player?.title || "Belum ada lagu"}</div>
          <div className="truncate text-sm" style={{ color: "var(--text-muted)" }}>
            {player?.artist || "Buka YouTube Music untuk mulai"}
          </div>
        </div>

        <div className="mt-4 px-1">
          <div
            className="group relative h-1.5 cursor-pointer overflow-hidden rounded-full"
            style={{ background: "var(--border)" }}
            onClick={seek}
            role="slider"
            aria-label="Posisi lagu"
            aria-valuemin={0}
            aria-valuemax={duration}
            aria-valuenow={positionSec}
          >
            <div
              className="absolute inset-y-0 left-0 rounded-full"
              style={{ width: `${pct}%`, background: "var(--text)", transition: "width 200ms linear" }}
            />
          </div>
          <div className="mono mt-2 flex justify-between text-[11px]" style={{ color: "var(--text-muted)" }}>
            <span>{formatTime(positionSec)}</span>
            <span>{formatTime(duration)}</span>
          </div>
        </div>
      </div>
    </div>
  );
}
