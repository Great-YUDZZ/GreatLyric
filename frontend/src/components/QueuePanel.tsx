import { useEffect, useRef, useState } from "react";
import { ChevronDown, ChevronUp, GripVertical, ListMusic, RotateCcw, Volume2, X } from "lucide-react";
import type { QueueEntry, QueueSnapshot } from "../types";
import { formatTime } from "../lib/format";
import { videoThumb } from "./PlaylistView";

interface QueuePanelProps {
  open: boolean;
  onClose: () => void;
  queue: QueueSnapshot;
  onPlayEntry: (entryID: string) => void;
  onRemoveEntry: (entryID: string) => void;
  onReorder: (entryIDs: string[]) => void;
  onReset: () => void;
}

export function QueuePanel({ open, onClose, queue, onPlayEntry, onRemoveEntry, onReorder, onReset }: QueuePanelProps) {
  const [draggedID, setDraggedID] = useState<string | null>(null);
  const [overID, setOverID] = useState<string | null>(null);
  const currentRef = useRef<HTMLDivElement | null>(null);

  const hasCurrent = queue.currentIndex >= 0 && queue.currentIndex < queue.entries.length;
  const current = hasCurrent ? queue.entries[queue.currentIndex] : undefined;
  const upcoming = hasCurrent ? queue.entries.slice(queue.currentIndex + 1) : queue.entries;
  const upcomingSec = upcoming.reduce((sum, e) => sum + (e.durationSec || 0), 0);
  const empty = !queue.active || queue.entries.length === 0;

  useEffect(() => {
    if (open && current) {
      currentRef.current?.scrollIntoView({ block: "nearest" });
    }
  }, [open, current?.id]);

  const move = (index: number, delta: number) => {
    const ids = upcoming.map((e) => e.id);
    const target = index + delta;
    if (target < 0 || target >= ids.length) return;
    [ids[index], ids[target]] = [ids[target], ids[index]];
    onReorder(ids);
  };

  const dropOn = (targetID: string) => {
    if (!draggedID || draggedID === targetID) return;
    const ids = upcoming.map((e) => e.id).filter((id) => id !== draggedID);
    const at = ids.indexOf(targetID);
    if (at < 0) return;
    ids.splice(at, 0, draggedID);
    onReorder(ids);
  };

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
          {!empty && (
            <span className="mono text-[11px]" style={{ color: "var(--text-dim)" }}>
              {upcoming.length} berikutnya
            </span>
          )}
        </div>
        <button onClick={onClose} aria-label="Sembunyikan antrean" className="grid h-7 w-7 place-items-center rounded-full transition hover:bg-white/10">
          <X size={14} />
        </button>
      </div>

      <div className="mt-3 min-h-0 flex-1 overflow-y-auto pr-1">
        {empty ? (
          <p className="mt-6 px-2 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
            Belum ada antrean. Putar playlist dari sidebar, lalu lagu-lagu berikutnya akan muncul di sini dan bisa kamu susun ulang.
          </p>
        ) : (
          <>
            {current && (
              <>
                <div className="label-xs px-1">Sedang diputar</div>
                <div ref={currentRef} className="mt-1.5 flex items-center gap-2.5 rounded-[14px] bg-white/10 px-2 py-1.5">
                  <Volume2 size={14} className="shrink-0 animate-pulse" />
                  <Thumb entry={current} />
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-xs font-semibold">{current.title || "Tanpa judul"}</div>
                    <div className="truncate text-[11px]" style={{ color: "var(--text-dim)" }}>
                      {current.artist}
                    </div>
                  </div>
                  <span className="mono shrink-0 text-[11px]" style={{ color: "var(--text-dim)" }}>
                    {formatTime(current.durationSec)}
                  </span>
                </div>
              </>
            )}

            <div className="label-xs mt-4 flex items-baseline justify-between px-1">
              <span>Berikutnya</span>
              {upcoming.length > 0 && (
                <span className="mono normal-case tracking-normal" style={{ color: "var(--text-dim)" }}>
                  {formatTime(upcomingSec)}
                </span>
              )}
            </div>
            <p className="mt-1 px-1 text-[11px] leading-relaxed" style={{ color: "var(--text-dim)" }}>
              {hasCurrent
                ? "Urutan ini yang akan diputar. Geser grip untuk mengubah urutan, X menghapus dari antrean sesi ini."
                : "Belum ada lagu yang diputar dari antrean. Geser grip untuk mengubah urutan, X menghapus dari antrean sesi ini."}
            </p>

            <div className="mt-2 flex flex-col gap-0.5">
              {upcoming.length === 0 ? (
                <p className="px-2 py-3 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
                  Tidak ada lagu berikutnya. Antrean selesai setelah lagu ini.
                </p>
              ) : (
                upcoming.map((entry, i) => (
                  <div
                    key={entry.id}
                    draggable
                    onDragStart={(e) => {
                      setDraggedID(entry.id);
                      e.dataTransfer.effectAllowed = "move";
                      e.dataTransfer.setData("text/plain", entry.id);
                    }}
                    onDragEnd={() => {
                      setDraggedID(null);
                      setOverID(null);
                    }}
                    onDragOver={(e) => {
                      e.preventDefault();
                      e.dataTransfer.dropEffect = "move";
                      setOverID(entry.id);
                    }}
                    onDragLeave={() => setOverID((v) => (v === entry.id ? null : v))}
                    onDrop={(e) => {
                      e.preventDefault();
                      dropOn(entry.id);
                      setDraggedID(null);
                      setOverID(null);
                    }}
                    onClick={() => onPlayEntry(entry.id)}
                    className={`flex cursor-pointer items-center gap-1.5 rounded-[14px] px-1.5 py-1.5 transition hover:bg-white/5 ${
                      draggedID === entry.id ? "opacity-40" : ""
                    } ${overID === entry.id && draggedID !== entry.id ? "ring-1 ring-white/40" : ""}`}
                  >
                    <span className="mono w-5 shrink-0 text-right text-[11px]" style={{ color: "var(--text-dim)" }}>
                      {i + 1}
                    </span>
                    <span
                      className="grid h-7 w-5 shrink-0 cursor-grab place-items-center active:cursor-grabbing"
                      style={{ color: "var(--text-dim)" }}
                      aria-label="Geser untuk mengubah urutan"
                      title="Geser untuk mengubah urutan"
                    >
                      <GripVertical size={14} />
                    </span>
                    <Thumb entry={entry} />
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-xs font-semibold" style={{ color: "var(--text-muted)" }}>
                        {entry.title || "Tanpa judul"}
                      </div>
                      <div className="truncate text-[11px]" style={{ color: "var(--text-dim)" }}>
                        {entry.artist}
                      </div>
                    </div>
                    <span className="mono shrink-0 text-[11px]" style={{ color: "var(--text-dim)" }}>
                      {formatTime(entry.durationSec)}
                    </span>
                    <span className="flex shrink-0 items-center" onClick={(e) => e.stopPropagation()}>
                      <ActionButton label="Geser ke atas" disabled={i === 0} onClick={() => move(i, -1)}>
                        <ChevronUp size={13} />
                      </ActionButton>
                      <ActionButton label="Geser ke bawah" disabled={i === upcoming.length - 1} onClick={() => move(i, 1)}>
                        <ChevronDown size={13} />
                      </ActionButton>
                      <ActionButton label="Hapus dari antrean" onClick={() => onRemoveEntry(entry.id)}>
                        <X size={13} />
                      </ActionButton>
                    </span>
                  </div>
                ))
              )}
            </div>
          </>
        )}
      </div>

      {queue.edited && (
        <div className="mt-3 flex items-center justify-between gap-2 border-t pt-3" style={{ borderColor: "var(--border)" }}>
          <p className="text-[11px] leading-relaxed" style={{ color: "var(--text-dim)" }}>
            Urutan hanya untuk sesi ini, playlist asli tidak berubah.
          </p>
          <button
            onClick={onReset}
            className="flex shrink-0 items-center gap-1.5 rounded-full px-3 py-1.5 text-[11px] font-semibold transition hover:bg-white/10"
            style={{ border: "1px solid var(--border-strong)" }}
          >
            <RotateCcw size={12} />
            Atur ulang
          </button>
        </div>
      )}
    </div>
  );
}

function Thumb({ entry }: { entry: QueueEntry }) {
  return entry.videoId ? (
    <img src={videoThumb(entry.videoId)} alt="" loading="lazy" className="h-8 w-14 shrink-0 rounded-[6px] object-cover" />
  ) : (
    <div className="h-8 w-14 shrink-0 rounded-[6px]" style={{ background: "var(--glass-soft)" }} />
  );
}

function ActionButton({
  children,
  label,
  onClick,
  disabled,
}: {
  children: React.ReactNode;
  label: string;
  onClick: () => void;
  disabled?: boolean;
}) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      aria-label={label}
      title={label}
      className="grid h-6 w-6 place-items-center rounded-full transition hover:bg-white/15 disabled:opacity-30"
      style={{ color: "var(--text-muted)" }}
    >
      {children}
    </button>
  );
}
