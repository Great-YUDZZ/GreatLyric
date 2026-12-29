import { ExternalLink, Mic2, Music2, Play } from "lucide-react";
import type { LyricsResult, PlayerState } from "../types";
import { useLanguage } from "../i18n/LanguageContext";

interface HomeViewProps {
  player: PlayerState | null;
  lyrics: LyricsResult | null;
  onOpenYouTube: () => void;
  onShowLyrics: () => void;
  onPlayPause: () => void;
}

export function HomeView({ player, lyrics, onOpenYouTube, onShowLyrics, onPlayPause }: HomeViewProps) {
  const { t } = useLanguage();
  const hasSong = Boolean(player?.title);
  const preview = lyrics?.synced?.slice(0, 4) ?? [];

  return (
    <div className="grid h-full grid-cols-[minmax(0,1fr)_320px] gap-5">
      <section className="glass flex flex-col justify-between rounded-[28px] p-8">
        <div>
          <div className="label-xs">{t("welcome")}</div>
          <h1 className="mt-4 max-w-[540px] font-display text-4xl font-extrabold leading-[1.12] tracking-tight">
            {t("heroTitle")}
          </h1>
          <p className="mt-4 max-w-[470px] text-sm leading-relaxed" style={{ color: "var(--text-muted)" }}>
            {t("heroBody")}
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <button
              onClick={onOpenYouTube}
              className="flex items-center gap-2 rounded-full px-5 py-2.5 text-sm font-semibold transition hover:opacity-90"
              style={{ background: "var(--accent)", color: "var(--on-accent)" }}
            >
              <ExternalLink size={15} />
              {t("openYouTube")}
            </button>
            {hasSong && (
              <button
                onClick={onShowLyrics}
                className="flex items-center gap-2 rounded-full px-5 py-2.5 text-sm font-semibold transition hover:bg-white/10"
                style={{ border: "1px solid var(--border-strong)" }}
              >
                <Mic2 size={15} />
                {t("viewLyrics")}
              </button>
            )}
          </div>
        </div>

        {hasSong ? (
          <div
            className="mt-10 flex items-center gap-4 rounded-[20px] p-4"
            style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}
          >
            <Cover url={player?.cover} size={56} />
            <div className="min-w-0 flex-1">
              <div className="truncate font-display text-sm font-bold">{player?.title}</div>
              <div className="truncate text-xs" style={{ color: "var(--text-muted)" }}>
                {player?.artist}
              </div>
            </div>
            <button
              onClick={onPlayPause}
              className="grid h-10 w-10 shrink-0 place-items-center rounded-full transition hover:opacity-90"
              style={{ background: "var(--accent)", color: "var(--on-accent)" }}
              aria-label={t("playOrPause")}
            >
              <Play size={16} />
            </button>
          </div>
        ) : (
          <div className="mt-10 flex items-center gap-3 text-sm" style={{ color: "var(--text-dim)" }}>
            <Music2 size={16} />
            {t("noSongStartHint")}
          </div>
        )}
      </section>

      <aside className="flex min-h-0 flex-col gap-5">
        <div className="glass rounded-[24px] p-5">
          <div className="label-xs">{t("lastPlayed")}</div>
          {hasSong ? (
            <div className="mt-3 flex items-center gap-3">
              <Cover url={player?.cover} size={44} />
              <div className="min-w-0">
                <div className="truncate text-sm font-semibold">{player?.title}</div>
                <div className="truncate text-xs" style={{ color: "var(--text-muted)" }}>
                  {player?.artist}
                </div>
              </div>
            </div>
          ) : (
            <p className="mt-3 text-sm" style={{ color: "var(--text-muted)" }}>
              {t("noSongPlayed")}
            </p>
          )}
        </div>

        <div className="glass flex min-h-0 flex-1 flex-col rounded-[24px] p-5">
          <div className="label-xs">{t("lyricsPreview")}</div>
          {preview.length > 0 ? (
            <div className="mt-3 space-y-2 overflow-hidden">
              {preview.map((line) => (
                <p key={`${line.timeSec}-${line.text}`} className="truncate font-display text-sm font-semibold" style={{ color: "var(--text-muted)" }}>
                  {line.text}
                </p>
              ))}
            </div>
          ) : (
            <p className="mt-3 text-sm" style={{ color: "var(--text-muted)" }}>
              {t("lyricsAppearSoon")}
            </p>
          )}
        </div>
      </aside>
    </div>
  );
}

export function Cover({ url, size }: { url?: string; size: number }) {
  if (!url) {
    return (
      <div
        className="grid shrink-0 place-items-center rounded-[14px]"
        style={{ width: size, height: size, background: "var(--glass-soft)", border: "1px solid var(--border)" }}
      >
        <Music2 size={size / 3} style={{ color: "var(--text-dim)" }} />
      </div>
    );
  }
  return (
    <img
      src={url}
      alt=""
      width={size}
      height={size}
      referrerPolicy="no-referrer"
      className="shrink-0 rounded-[14px] object-cover"
      style={{ width: size, height: size }}
    />
  );
}
