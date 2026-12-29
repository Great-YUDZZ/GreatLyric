import { useCallback, useEffect, useState } from "react";
import { ArrowDown, ArrowUp, Check, ExternalLink, FileText, Trash2, Upload } from "lucide-react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { PlayerState, ThemeState } from "../types";
import { ThemeEditor } from "./ThemeEditor";
import { RicsThemePicker } from "./RicsThemePicker";
import { useLanguage } from "../i18n/LanguageContext";
import { LANG_LABELS, type Lang } from "../i18n/locales";

interface ProviderSetting {
  id: string;
  enabled: boolean;
}

interface Settings {
  providers: ProviderSetting[];
}

const PROVIDER_META: Record<string, { labelKey: "providerLocal" | "providerLRCLIB" | "providerYouTube"; descKey: "providerLocalDesc" | "providerLRCLIBDesc" | "providerYouTubeDesc" }> = {
  local: { labelKey: "providerLocal", descKey: "providerLocalDesc" },
  lrclib: { labelKey: "providerLRCLIB", descKey: "providerLRCLIBDesc" },
  youtube: { labelKey: "providerYouTube", descKey: "providerYouTubeDesc" },
};

export function SettingsView({ player, themeState }: { player: PlayerState | null; themeState: ThemeState }) {
  const { t, lang, setLang } = useLanguage();
  const [settings, setSettings] = useState<Settings | null>(null);
  const [hasLocal, setHasLocal] = useState(false);
  const [content, setContent] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    const s = (await PlayerService.GetSettings()) as Settings;
    setSettings(s);
    if (player?.title && player.artist) {
      const has = await PlayerService.HasLocalLRC(player.title, player.artist, player.durationSec);
      setHasLocal(has);
    } else {
      setHasLocal(false);
    }
  }, [player?.title, player?.artist, player?.durationSec]);

  useEffect(() => {
    void load();
  }, [load]);

  const move = async (id: string, delta: number) => {
    await PlayerService.MoveProvider(id, delta);
    await load();
  };

  const toggle = async (id: string, enabled: boolean) => {
    await PlayerService.SetProviderEnabled(id, enabled);
    await load();
  };

  const onFile = (file: File | undefined) => {
    if (!file) return;
    const reader = new FileReader();
    reader.onload = () => setContent(String(reader.result ?? ""));
    reader.readAsText(file);
  };

  const importLRC = async () => {
    if (!player?.title) return;
    setBusy(true);
    setMessage("");
    try {
      await PlayerService.ImportLocalLRC(player.title, player.artist, player.durationSec, content);
      await PlayerService.ReloadLyrics();
      setMessage(t("lrcSaved"));
      await load();
    } catch (err) {
      setMessage(String(err));
    } finally {
      setBusy(false);
    }
  };

  const deleteLRC = async () => {
    if (!player?.title) return;
    try {
      await PlayerService.DeleteLocalLRC(player.title, player.artist, player.durationSec);
      await PlayerService.ReloadLyrics();
      setContent("");
      setMessage(t("lrcDeleted"));
      await load();
    } catch (err) {
      setMessage(String(err));
    }
  };

  return (
    <div className="glass flex h-full min-h-0 flex-col overflow-y-auto rounded-[28px] p-6">
      <div className="label-xs">{t("settingsLabel")}</div>
      <h1 className="mt-1 font-display text-2xl font-extrabold tracking-tight">{t("settingsTitle")}</h1>

      <section className="mt-7">
        <h2 className="font-display text-sm font-bold">{t("languageTitle")}</h2>
        <p className="mt-1 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
          {t("languageBody")}
        </p>
        <div className="mt-3 flex gap-2" role="radiogroup" aria-label={t("languageTitle")}>
          {(Object.keys(LANG_LABELS) as Lang[]).map((code) => (
            <button
              key={code}
              role="radio"
              aria-checked={lang === code}
              onClick={() => setLang(code)}
              className="rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
              style={{
                border: `1px solid ${lang === code ? "var(--border-strong)" : "var(--border)"}`,
                background: lang === code ? "var(--glass-soft)" : "transparent",
              }}
            >
              {LANG_LABELS[code]}
            </button>
          ))}
        </div>
      </section>

      <section className="mt-7">
        <h2 className="font-display text-sm font-bold">{t("providerOrder")}</h2>
        <p className="mt-1 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
          {t("providerOrderHint")}
        </p>

        <div className="mt-3 flex flex-col gap-2">
          {settings?.providers.map((p, i, all) => {
            const meta = PROVIDER_META[p.id] ?? { labelKey: p.id as never, descKey: "" as never };
            const label = PROVIDER_META[p.id] ? t(meta.labelKey) : p.id;
            const desc = PROVIDER_META[p.id] ? t(meta.descKey) : "";
            return (
              <div
                key={p.id}
                className="flex items-center gap-3 rounded-[18px] px-3 py-2.5"
                style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}
              >
                <div className="min-w-0 flex-1">
                  <div className="truncate text-sm font-semibold">{label}</div>
                  <div className="truncate text-xs" style={{ color: "var(--text-muted)" }}>
                    {desc}
                  </div>
                </div>
                <IconButton label={t("moveProviderUp")} onClick={() => void move(p.id, -1)} disabled={i === 0}>
                  <ArrowUp size={13} />
                </IconButton>
                <IconButton label={t("moveProviderDown")} onClick={() => void move(p.id, 1)} disabled={i === all.length - 1}>
                  <ArrowDown size={13} />
                </IconButton>
                <button
                  onClick={() => void toggle(p.id, !p.enabled)}
                  role="switch"
                  aria-checked={p.enabled}
                  aria-label={t("enableProvider", { label })}
                  className="relative h-6 w-11 shrink-0 rounded-full transition"
                  style={{ background: p.enabled ? "var(--accent)" : "var(--border-strong)" }}
                >
                  <span
                    className="absolute top-0.5 grid h-5 w-5 place-items-center rounded-full transition-all"
                    style={{
                      left: p.enabled ? 22 : 2,
                      background: p.enabled ? "var(--on-accent)" : "var(--text-muted)",
                      color: p.enabled ? "var(--accent)" : "var(--glass-strong)",
                    }}
                  >
                    {p.enabled && <Check size={11} />}
                  </span>
                </button>
              </div>
            );
          })}
        </div>
      </section>

      <section className="mt-8">
        <h2 className="font-display text-sm font-bold">{t("ytPlayerTitle")}</h2>
        <p className="mt-1 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
          {t("ytPlayerBody")}
        </p>
        <div className="mt-3 flex flex-wrap gap-2">
          <button
            onClick={() => void PlayerService.ShowYouTubeMusic()}
            className="flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
            style={{ border: "1px solid var(--border-strong)" }}
          >
            <ExternalLink size={13} />
            {t("openYouTube")}
          </button>
          <button
            onClick={() => void PlayerService.HideYouTubeMusic()}
            className="rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
            style={{ border: "1px solid var(--border-strong)" }}
          >
            {t("hide")}
          </button>
        </div>
      </section>

      <ThemeEditor active={themeState} />

      <RicsThemePicker />

      <section className="mt-8">
        <h2 className="font-display text-sm font-bold">{t("localLrcTitle")}</h2>
        {player?.title ? (
          <>
            <p className="mt-1 text-xs" style={{ color: "var(--text-muted)" }}>
              {player.title} - {player.artist}
              {hasLocal ? ` · ${t("localExists")}` : ""}
            </p>

            <div className="mt-3 flex flex-wrap gap-2">
              <label
                className="flex cursor-pointer items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
                style={{ border: "1px solid var(--border-strong)" }}
              >
                <Upload size={13} />
                {t("chooseLrcFile")}
                <input type="file" accept=".lrc,.txt,text/plain" className="hidden" onChange={(e) => onFile(e.target.files?.[0])} />
              </label>
              {hasLocal && (
                <button
                  onClick={() => void deleteLRC()}
                  className="flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
                  style={{ border: "1px solid var(--border-strong)" }}
                >
                  <Trash2 size={13} />
                  {t("deleteLocalFile")}
                </button>
              )}
            </div>

            <textarea
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder={t("pasteLrcPlaceholder")}
              spellCheck={false}
              className="mt-3 h-40 w-full resize-none rounded-[16px] p-3 font-mono text-xs outline-none"
              style={{ background: "var(--glass-soft)", border: "1px solid var(--border)", color: "var(--text)" }}
            />

            <button
              onClick={() => void importLRC()}
              disabled={busy || !content.trim()}
              className="mt-2 flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:opacity-90 disabled:opacity-40"
              style={{ background: "var(--accent)", color: "var(--on-accent)" }}
            >
              <FileText size={13} />
              {busy ? t("saving") : t("saveAndReloadLyrics")}
            </button>
          </>
        ) : (
          <p className="mt-2 text-xs" style={{ color: "var(--text-muted)" }}>
            {t("playSongFirst")}
          </p>
        )}
        {message && (
          <p className="mt-3 rounded-[14px] px-3 py-2 text-xs" style={{ background: "var(--glass-soft)", color: "var(--text-muted)" }}>
            {message}
          </p>
        )}
      </section>
    </div>
  );
}

function IconButton({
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
      className="grid h-7 w-7 shrink-0 place-items-center rounded-full transition hover:bg-white/10 disabled:opacity-30"
    >
      {children}
    </button>
  );
}
