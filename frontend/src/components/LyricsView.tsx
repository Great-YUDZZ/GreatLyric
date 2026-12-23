import type { LyricsResult, PlayerState } from "../types";
import { AlbumCard } from "./AlbumCard";
import { LyricsStage } from "./LyricsStage";
import { PlayerDock } from "./PlayerDock";

interface LyricsViewProps {
  immersive: boolean;
  onExitImmersive: () => void;
  player: PlayerState | null;
  lyrics: LyricsResult | null;
  positionSec: number;
  getPosition: () => number;
  offsetMs: number;
  onChangeOffset: (deltaMs: number) => void;
  onSeek: (sec: number) => void;
  onPlayPause: () => void;
  onNext: () => void;
  onPrevious: () => void;
  onOpenYouTube: () => void;
}

export function LyricsView(props: LyricsViewProps) {
  const { immersive, onExitImmersive, player, lyrics, positionSec, getPosition, offsetMs, onChangeOffset, onSeek, onPlayPause, onNext, onPrevious, onOpenYouTube } = props;

  if (immersive) {
    return (
      <div className="relative h-full px-12 py-8">
        <LyricsStage
          lyrics={lyrics}
          player={player}
          getPosition={getPosition}
          offsetMs={offsetMs}
          onSeek={onSeek}
          onOpenYouTube={onOpenYouTube}
        />
        <button
          onClick={onExitImmersive}
          className="glass-strong absolute right-6 top-6 rounded-full px-4 py-2 text-xs font-semibold"
        >
          Keluar (Esc)
        </button>
      </div>
    );
  }

  return (
    <div className="grid h-full min-h-0 grid-cols-[minmax(320px,380px)_minmax(0,1fr)] gap-5">
      <section className="flex min-h-0 flex-col justify-center gap-5">
        <AlbumCard player={player} positionSec={positionSec} onSeek={onSeek} />
        <PlayerDock
          player={player}
          offsetMs={offsetMs}
          onChangeOffset={onChangeOffset}
          onPlayPause={onPlayPause}
          onNext={onNext}
          onPrevious={onPrevious}
        />
      </section>
      <section className="glass-stage min-h-0 rounded-[28px] p-7">
        <LyricsStage
          lyrics={lyrics}
          player={player}
          getPosition={getPosition}
          offsetMs={offsetMs}
          onSeek={onSeek}
          onOpenYouTube={onOpenYouTube}
        />
      </section>
    </div>
  );
}
