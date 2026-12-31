import { useState } from "react";
import type { LyricsResult, PlayerState, QueueSnapshot } from "../types";
import { AlbumCard } from "./AlbumCard";
import { LyricsStage } from "./LyricsStage";
import { PlayerDock } from "./PlayerDock";
import { QueuePanel } from "./QueuePanel";

interface LyricsViewProps {
  immersive: boolean;
  onExitImmersive: () => void;
  player: PlayerState | null;
  lyrics: LyricsResult | null;
  positionSec: number;
  getPosition: () => number;
  offsetMs: number;
  queue: QueueSnapshot;
  onChangeOffset: (deltaMs: number) => void;
  onSeek: (sec: number) => void;
  onPlayQueueEntry: (entryID: string) => void;
  onRemoveQueueEntry: (entryID: string) => void;
  onReorderQueue: (entryIDs: string[]) => void;
  onResetQueue: () => void;
  onShuffleQueue: () => void;
  onCycleRepeat: () => void;
  onPlayPause: () => void;
  onNext: () => void;
  onPrevious: () => void;
  onOpenYouTube: () => void;
}

export function LyricsView(props: LyricsViewProps) {
  const { immersive, player, lyrics, positionSec, getPosition, offsetMs, queue, onChangeOffset, onSeek, onPlayQueueEntry, onRemoveQueueEntry, onReorderQueue, onResetQueue, onShuffleQueue, onCycleRepeat, onPlayPause, onNext, onPrevious, onOpenYouTube } = props;
  const [queueOpen, setQueueOpen] = useState(false);

  if (immersive) {
    return (
      <div className="relative h-full px-12 py-8">
        <LyricsStage
          lyrics={lyrics}
          player={player}
          getPosition={getPosition}
          offsetMs={offsetMs}
          positionSec={positionSec}
          immersive={immersive}
          onSeek={onSeek}
          onOpenYouTube={onOpenYouTube}
        />
      </div>
    );
  }

  return (
    <div className="grid h-full min-h-0 grid-cols-[minmax(320px,380px)_minmax(0,1fr)] gap-5">
      <section className="flex min-h-0 flex-col justify-center">
        <div className="glass rounded-[32px] p-5">
          <AlbumCard player={player} positionSec={positionSec} onSeek={onSeek} />
          <PlayerDock
            player={player}
            offsetMs={offsetMs}
            repeat={queue.repeat || 0}
            queueOpen={queueOpen}
            onChangeOffset={onChangeOffset}
            onPlayPause={onPlayPause}
            onNext={onNext}
            onPrevious={onPrevious}
            onShuffle={onShuffleQueue}
            onCycleRepeat={onCycleRepeat}
            onToggleQueue={() => setQueueOpen((open) => !open)}
          />
        </div>
      </section>
      <section className="glass-stage relative min-h-0 rounded-[28px] p-7">
        <LyricsStage
          lyrics={lyrics}
          player={player}
          getPosition={getPosition}
          offsetMs={offsetMs}
          positionSec={positionSec}
          immersive={immersive}
          onSeek={onSeek}
          onOpenYouTube={onOpenYouTube}
        />
        <QueuePanel
          open={queueOpen}
          onClose={() => setQueueOpen(false)}
          queue={queue}
          onPlayEntry={onPlayQueueEntry}
          onRemoveEntry={onRemoveQueueEntry}
          onReorder={onReorderQueue}
          onReset={onResetQueue}
          onShuffle={onShuffleQueue}
        />
      </section>
    </div>
  );
}
