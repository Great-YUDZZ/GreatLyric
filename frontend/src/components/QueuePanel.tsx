import { useEffect, useRef, useState } from "react";
import { ListMusic, Menu, RotateCcw, Volume2, X } from "lucide-react";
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

function durLabel(entry: QueueEntry): string {
  return entry.durationSec > 0 ? formatTime(entry.durationSec) : "-:--";
}

export function QueuePanel({ open, onClose, queue, onPlayEntry, onRemoveEntry, onReorder, onReset }: QueuePanelProps) {
  const [draggedID, setDraggedID] = useState<string | null>(null);
  const [overID, setOverID] = useState<string | null>(null);
  const [openMenuID, setOpenMenuID] = useState<string | null>(null);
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

  useEffect(() => {
    if (!open) setOpenMenuID(null);
  }, [open]);

  const shift = (index: number, delta: number) => {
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
      className={`glass-strong absolute right-0 top-0 z-20 flex h-full w-[340px] max-w-[85%] flex-col rounded-[24px] p-4 transition-transform duration-300 ${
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
                    {durLabel(current)}
                  </span>
                </div>
              </>
            )}

            <div className="label-xs mt-4 flex items-baseline justify-between px-1">
              <span>Berikutnya</span>
              {upcoming.length > 0 && (
                <span className="mono normal-case tracking-normal" style={{ color: "var(--text-dim)" }}>
                  {upcomingSec > 0 ? formatTime(upcomingSec) : "-:--"}
                </span>
              )}
            </div>
            <p className="mt-1 px-1 text-[11px] leading-relaxed" style={{ color: "var(--text-dim)" }}>
              {hasCurrent
                ? "Urutan ini yang akan diputar. Geser baris untuk mengubah urutan, atau buka menu garis tiga untuk naik, turun, dan hapus."
                : "Belum ada lagu yang diputar dari antrean. Geser baris untuk mengubah urutan, atau buka menu garis tiga untuk naik, turun, dan hapus."}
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
                    className={`relative flex cursor-grab items-center gap-2.5 rounded-[14px] px-2 py-1.5 transition hover:bg-white/5 active:cursor-grabbing ${
                      draggedID === entry.id ? "opacity-40" : ""
                    } ${overID === entry.id && draggedID !== entry.id ? "ring-1 ring-white/40" : ""}`}
                    title="Geser untuk mengubah urutan, klik untuk memutar sekarang"
                  >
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
                      {durLabel(entry)}
                    </span>
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        setOpenMenuID((v) => (v === entry.id ? null : entry.id));
                      }}
                      aria-label="Opsi lagu"
                      aria-haspopup="menu"
                      aria-expanded={openMenuID === entry.id}
                      className="grid h-8 w-8 shrink-0 place-items-center rounded-full transition hover:bg-white/15"
                      style={{ color: "var(--text-muted)" }}
                    >
                      <Menu size={16} />
                    </button>

                    {openMenuID === entry.id && (
                      <>
                        <button
                          aria-hidden
                          tabIndex={-1}
                          className="fixed inset-0 z-20 cursor-default"
                          onClick={(e) => {
                            e.stopPropagation();
                            setOpenMenuID(null);
                          }}
                        />
                        <div
                          role="menu"
                          onClick={(e) => e.stopPropagation()}
                          className={`glass-strong absolute right-2 z-30 w-44 rounded-[14px] p-1 shadow-xl ${
                            i >= upcoming.length - 2 ? "bottom-10" : "top-10"
                          }`}
                        >
                          <MenuItem
                            label="Naik"
                            disabled={i === 0}
                            onClick={() => {
                              shift(i, -1);
                              setOpenMenuID(null);
                            }}
                          />
                          <MenuItem
                            label="Turun"
                            disabled={i === upcoming.length - 1}
                            onClick={() => {
                              shift(i, 1);
                              setOpenMenuID(null);
                            }}
                          />
                          <div className="mx-2 my-1 border-t" style={{ borderColor: "var(--border)" }} />
                          <MenuItem
                            label="Hapus dari antrean"
                            danger
                            onClick={() => {
                              onRemoveEntry(entry.id);
                              setOpenMenuID(null);
                            }}
                          />
                        </div>
                      </>
                    )}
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

function MenuItem({
  label,
  onClick,
  disabled,
  danger,
}: {
  label: string;
  onClick: () => void;
  disabled?: boolean;
  danger?: boolean;
}) {
  return (
    <button
      role="menuitem"
      onClick={onClick}
      disabled={disabled}
      className="w-full rounded-[10px] px-3 py-2 text-left text-xs font-medium transition hover:bg-white/10 disabled:opacity-35"
      style={danger ? { color: "#f87171" } : undefined}
    >
      {label}
    </button>
  );
}
