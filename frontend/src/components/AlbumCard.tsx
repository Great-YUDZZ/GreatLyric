import { Music2 } from "lucide-react";
import { useLanguage } from "../i18n/LanguageContext";
import type { PlayerState } from "../types";
import { formatTime } from "../lib/format";

interface AlbumCardProps {
  player: PlayerState | null;
  positionSec: number;
  onSeek: (sec: number) => void;
}

export function AlbumCard({ player, positionSec, onSeek }: AlbumCardProps) {
  const { t } = useLanguage();
  const duration = player?.durationSec ?? 0;
  const pct = duration > 0 ? Math.min(100, (positionSec / duration) * 100) : 0;
  const remaining = duration > 0 ? Math.max(0, duration - positionSec) : 0;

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
          className="pointer-events-none absolute inset-x-8 top-0 h-[52%] rounded-[36px] opacity-50 blur-3xl"
          style={{ backgroundImage: `url(${player.cover})`, backgroundSize: "cover", backgroundPosition: "center" }}
          aria-hidden="true"
        />
      )}
      <div className="relative mx-auto aspect-square w-[82%] overflow-hidden rounded-[22px] shadow-2xl">
        {player?.cover ? (
          <img key={player.cover} src={player.cover} alt="" referrerPolicy="no-referrer" className="cover-enter h-full w-full object-cover" />
        ) : (
          <div className="grid h-full w-full place-items-center" style={{ background: "var(--glass-soft)" }}>
            <Music2 size={56} style={{ color: "var(--text-dim)" }} />
          </div>
        )}
      </div>

      <div key={player?.videoId || player?.title || "none"} className="title-enter mt-5 px-1">
        <div className="truncate font-display text-[22px] font-extrabold leading-tight">{player?.title || t("noSong")}</div>
        <div className="mt-0.5 truncate text-sm" style={{ color: "var(--text-muted)" }}>
          {player?.artist || t("artistFallbackOpen")}
        </div>
      </div>

      <div className="mt-3 px-1">
        <div
          className="group relative h-5 cursor-pointer"
          onClick={seek}
          role="slider"
          aria-label={t("songPosition")}
          aria-valuemin={0}
          aria-valuemax={duration}
          aria-valuenow={positionSec}
        >
          <div className="absolute inset-x-0 top-1/2 h-1 -translate-y-1/2 rounded-full" style={{ background: "var(--border)" }} />
          <div
            className="absolute left-0 top-1/2 h-1 -translate-y-1/2 rounded-full"
            style={{ width: `${pct}%`, background: "var(--text)", transition: "width 200ms linear" }}
          />
          <div
            className="absolute top-1/2 h-3 w-3 -translate-x-1/2 -translate-y-1/2 rounded-full bg-white shadow transition-opacity group-hover:opacity-100"
            style={{ left: `${pct}%`, opacity: pct > 0 ? 1 : 0.85, transition: "left 200ms linear" }}
          />
        </div>
        <div className="mono flex justify-between text-[11px]" style={{ color: "var(--text-muted)" }}>
          <span>{formatTime(positionSec)}</span>
          <span>{duration > 0 ? `-${formatTime(remaining)}` : "-:--"}</span>
        </div>
      </div>
    </div>
  );
}
