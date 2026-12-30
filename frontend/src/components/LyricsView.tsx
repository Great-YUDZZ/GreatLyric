import { useState } from "react";
import { ListMusic } from "lucide-react";
import type { LyricsResult, PlayerState, QueueSnapshot } from "../types";
import { AlbumCard } from "./AlbumCard";
import { LyricsStage } from "./LyricsStage";
import { PlayerDock } from "./PlayerDock";
import { QueuePanel } from "./QueuePanel";
import { useLanguage } from "../i18n/LanguageContext";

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
  onPlayPause: () => void;
  onNext: () => void;
  onPrevious: () => void;
  onOpenYouTube: () => void;
}

export function LyricsView(props: LyricsViewProps) {
  const { immersive, player, lyrics, positionSec, getPosition, offsetMs, queue, onChangeOffset, onSeek, onPlayQueueEntry, onRemoveQueueEntry, onReorderQueue, onResetQueue, onShuffleQueue, onPlayPause, onNext, onPrevious, onOpenYouTube } = props;
  const { t } = useLanguage();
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
      <section className="glass-stage relative min-h-0 rounded-[28px] p-7">
        <button
          onClick={() => setQueueOpen((open) => !open)}
          className="absolute right-5 top-5 z-10 flex items-center gap-1.5 rounded-full px-3 py-1.5 text-[11px] font-semibold transition hover:bg-white/10"
          style={{ border: "1px solid var(--border)" }}
        >
          <ListMusic size={12} />
          {t("queue")}
        </button>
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
