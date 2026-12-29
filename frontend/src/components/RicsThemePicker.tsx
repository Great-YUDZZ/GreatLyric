/*
 * GreatLyric lyric-theme picker for Better Lyrics (.rics) themes.
 *
 * Copyright: GreatLyric contributors, GPL-3.0-only. Builtin .rics themes are
 * redistributed from Better Lyrics under GPL-3.0; see NOTICE and
 * third_party/braccato/README.md.
 */
import { Check, Paintbrush, Trash2, Upload } from "lucide-react";
import { useRicsTheme, DOM_RICS_ID } from "../hooks/useRicsTheme";
import { useLanguage } from "../i18n/LanguageContext";
import { useState } from "react";

export function RicsThemePicker() {
  const { t } = useLanguage();
  const { themes, activeID, activate, importTheme, removeTheme, error } = useRicsTheme();
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirmDeleteID, setConfirmDeleteID] = useState<string | null>(null);

  const choose = async (id: string) => {
    setMessage("");
    setBusy(true);
    try {
      await activate(id);
    } catch (err) {
      setMessage(String(err));
    } finally {
      setBusy(false);
    }
  };

  const onImport = async (file: File | undefined) => {
    if (!file) return;
    setMessage("");
    setBusy(true);
    try {
      const doc = await importTheme(file);
      setMessage(t("ricsThemeImported", { name: doc.name }));
    } catch (err) {
      setMessage(String(err));
    } finally {
      setBusy(false);
    }
  };

  const remove = async (id: string) => {
    setMessage("");
    setBusy(true);
    try {
      await removeTheme(id);
      setMessage(t("ricsThemeDeleted"));
      setConfirmDeleteID(null);
    } catch (err) {
      setMessage(String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="mt-8">
      <h2 className="flex items-center gap-2 font-display text-sm font-bold">
        <Paintbrush size={14} /> {t("lyricThemeTitle")}
      </h2>
      <p className="mt-1 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
        {t("lyricThemeBody")}
      </p>

      <div className="mt-3 flex flex-wrap gap-2" role="radiogroup" aria-label={t("lyricThemeTitle")}>
        <button
          role="radio"
          aria-checked={activeID === DOM_RICS_ID}
          disabled={busy}
          onClick={() => void choose(DOM_RICS_ID)}
          className="flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-semibold transition hover:bg-white/10 disabled:opacity-40"
          style={{
            border: `1px solid ${activeID === DOM_RICS_ID ? "var(--border-strong)" : "var(--border)"}`,
            background: activeID === DOM_RICS_ID ? "var(--glass-soft)" : "transparent",
          }}
        >
          {t("lyricThemeDom")}
          {activeID === DOM_RICS_ID && <Check size={12} />}
        </button>

        {themes.map((theme) => {
          const active = activeID === theme.id;
          return (
            <span
              key={theme.id}
              className="flex items-center gap-1 rounded-full px-1 py-1"
              style={{
                border: `1px solid ${active ? "var(--border-strong)" : "var(--border)"}`,
                background: active ? "var(--glass-soft)" : "transparent",
              }}
            >
              <button
                role="radio"
                aria-checked={active}
                disabled={busy}
                onClick={() => void choose(theme.id)}
                className="flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold transition hover:bg-white/10 disabled:opacity-40"
                title={[theme.author, theme.license].filter(Boolean).join(" · ")}
              >
                {theme.name}
                {theme.builtin && (
                  <span className="rounded-full px-1.5 py-0.5 text-[10px] leading-none" style={{ background: "var(--glass)" }}>
                    {t("builtin")}
                  </span>
                )}
                {active && <Check size={12} />}
              </button>
              {!theme.builtin && (
                <button
                  disabled={busy}
                  onClick={() => (confirmDeleteID === theme.id ? void remove(theme.id) : setConfirmDeleteID(theme.id))}
                  aria-label={confirmDeleteID === theme.id ? t("deleteTheme") : t("delete")}
                  title={confirmDeleteID === theme.id ? t("deleteTheme") : t("delete")}
                  className="grid h-6 w-6 place-items-center rounded-full transition hover:bg-white/15 disabled:opacity-40"
                  style={{ color: confirmDeleteID === theme.id ? "#f87171" : "var(--text-muted)" }}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </span>
          );
        })}

        <label
          className="flex cursor-pointer items-center gap-2 rounded-full px-3.5 py-1.5 text-xs font-semibold transition hover:bg-white/10"
          style={{ border: "1px solid var(--border-strong)" }}
        >
          <Upload size={13} /> {t("importRicsTheme")}
          <input
            type="file"
            accept=".rics,text/plain"
            className="hidden"
            disabled={busy}
            onChange={(e) => void onImport(e.target.files?.[0])}
          />
        </label>
      </div>

      {(message || error) && (
        <p className="mt-3 rounded-[14px] px-3 py-2 text-xs" style={{ background: "var(--glass-soft)", color: "var(--text-muted)" }}>
          {message || error}
        </p>
      )}

      <p className="mt-2 text-[11px] leading-relaxed" style={{ color: "var(--text-dim)" }}>
        Better Lyrics · GPL-3.0 — Braccato renderer/compiler · MIT/GPL-3.0 — lihat NOTICE.
      </p>
    </section>
  );
}
