import { useCallback, useEffect, useMemo, useState } from "react";
import { Check, Download, Paintbrush, Trash2, Upload } from "lucide-react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { ThemeDocument, ThemeState, ThemeSummary } from "../types";
import { applyThemeVarsPreview } from "../hooks/useCustomTheme";
import { useLanguage } from "../i18n/LanguageContext";
import type { DictKey } from "../i18n/locales";

const VAR_LABELS: Record<string, DictKey> = {
  "--h": "varHue",
  "--s": "varSaturation",
  "--text": "varText",
  "--text-muted": "varTextMuted",
  "--text-dim": "varTextDim",
  "--glass": "varGlass",
  "--glass-strong": "varGlassStrong",
  "--glass-soft": "varGlassSoft",
  "--border": "varBorder",
  "--border-strong": "varBorderStrong",
  "--shadow": "varShadow",
  "--tint": "varTint",
  "--glow": "varGlow",
  "--accent": "varAccent",
  "--on-accent": "varOnAccent",
  "--singer-2": "varSinger2",
  "--radius-card": "varRadiusCard",
  "--radius-panel": "varRadiusPanel",
};

interface ThemeEditorProps {
  active: ThemeState;
}

export function ThemeEditor({ active }: ThemeEditorProps) {
  const { t } = useLanguage();
  const [themes, setThemes] = useState<ThemeSummary[]>([]);
  const [allowedVars, setAllowedVars] = useState<string[]>([]);
  const [selectedID, setSelectedID] = useState<string>("");
  const [draft, setDraft] = useState<ThemeDocument | null>(null);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  const loadList = useCallback(async () => {
    const list = (await PlayerService.ListThemes()) as unknown as ThemeSummary[];
    setThemes(list ?? []);
    return list ?? [];
  }, []);

  useEffect(() => {
    let alive = true;
    void loadList().then((list) => {
      if (alive && list.length > 0) setSelectedID((cur) => cur || list[0].id);
    });
    (PlayerService.ThemeAllowedVars() as unknown as Promise<string[]>)
      .then((vars) => alive && setAllowedVars(vars ?? []))
      .catch(console.error);
    const off = Events.On("theme:list", (ev: any) => {
      if (alive) setThemes(((ev?.data ?? ev) as ThemeSummary[]) ?? []);
    });
    return () => {
      alive = false;
      off();
    };
  }, [loadList]);

  const loadDoc = useCallback(async (id: string) => {
    if (!id) return;
    const doc = (await PlayerService.GetTheme(id)) as unknown as ThemeDocument;
    setDraft(doc);
  }, []);

  useEffect(() => {
    void loadDoc(selectedID);
  }, [selectedID, loadDoc]);

  // Live preview: apply draft vars while editing, restore on change/unmount.
  useEffect(() => {
    if (!draft) return;
    const restore = applyThemeVarsPreview(draft.vars ?? {});
    return restore;
  }, [draft?.vars]);

  const isBuiltin = Boolean(draft?.builtin || draft?.readOnly);
  const isActive = draft != null && active.active && active.id === draft.id;

  const updateVar = (key: string, value: string) => {
    setDraft((d) => (d ? { ...d, vars: { ...d.vars, [key]: value } } : d));
  };

  const save = async () => {
    if (!draft) return;
    setBusy(true);
    setMessage("");
    try {
      await PlayerService.SaveTheme(draft as never);
      setMessage(t("themeSaved"));
      await loadList();
    } catch (err) {
      setMessage(String(err));
    } finally {
      setBusy(false);
    }
  };

  const activate = async (id: string) => {
    setMessage("");
    try {
      await PlayerService.ActivateTheme(id);
      setMessage(id === "dynamic" ? t("themeDynamicActive") : t("themeActivated"));
    } catch (err) {
      setMessage(String(err));
    }
  };

  const remove = async (id: string) => {
    setMessage("");
    try {
      await PlayerService.DeleteTheme(id);
      setMessage(t("themeDeleted"));
      const list = await loadList();
      setSelectedID(list[0]?.id ?? "");
    } catch (err) {
      setMessage(String(err));
    }
  };

  const onImportFile = (file: File | undefined) => {
    if (!file) return;
    const reader = new FileReader();
    reader.onload = async () => {
      setMessage("");
      try {
        const doc = await PlayerService.ImportTheme(String(reader.result ?? ""));
        setMessage(t("themeImported", { name: doc.name }));
        await loadList();
        setSelectedID(doc.id);
      } catch (err) {
        setMessage(String(err));
      }
    };
    reader.readAsText(file);
  };

  const exportTheme = async (id: string) => {
    setMessage("");
    try {
      const content = await PlayerService.ExportTheme(id);
      const blob = new Blob([content], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${id}.gltheme`;
      a.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      setMessage(String(err));
    }
  };

  const newTheme = () => {
    const id = `theme-${Date.now().toString(36)}`;
    setDraft({
      format: 1,
      id,
      name: t("newThemeLabel"),
      author: "",
      version: "1.0.0",
      license: "GPL-3.0-only",
      vars: {},
    });
    setSelectedID("");
  };

  const varKeys = useMemo(() => {
    const fromDraft = draft ? Object.keys(draft.vars ?? {}) : [];
    return Array.from(new Set([...(allowedVars.length ? allowedVars : fromDraft), ...fromDraft]));
  }, [allowedVars, draft]);

  return (
    <section className="mt-8">
      <h2 className="flex items-center gap-2 font-display text-sm font-bold">
        <Paintbrush size={14} /> {t("themeTitle")}
      </h2>
      <p className="mt-1 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
        {t("themeBody")}
      </p>

      <div className="mt-3 flex flex-wrap gap-2">
        {themes.map((themeItem) => {
          const selected = draft?.id === themeItem.id && selectedID !== "";
          const isCurrent = active.active ? active.id === themeItem.id : themeItem.id === "dynamic";
          return (
            <button
              key={themeItem.id}
              onClick={() => setSelectedID(themeItem.id)}
              className="flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-semibold transition hover:bg-white/10"
              style={{
                border: `1px solid ${selected ? "var(--border-strong)" : "var(--border)"}`,
                background: selected ? "var(--glass-soft)" : "transparent",
              }}
            >
              {themeItem.name}
              {themeItem.builtin && (
                <span className="rounded-full px-1.5 py-0.5 text-[10px] leading-none" style={{ background: "var(--glass-soft)" }}>
                  {t("builtin")}
                </span>
              )}
              {isCurrent && <Check size={12} />}
            </button>
          );
        })}
        <button
          onClick={newTheme}
          className="rounded-full px-3.5 py-1.5 text-xs font-semibold transition hover:bg-white/10"
          style={{ border: "1px solid var(--border-strong)" }}
        >
          {t("newTheme")}
        </button>
      </div>

      {draft && (
        <div className="mt-4 rounded-[18px] p-4" style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}>
          <div className="grid grid-cols-2 gap-3">
            <label className="flex flex-col gap-1 text-xs font-medium">
              {t("themeName")}
              <input
                value={draft.name}
                disabled={isBuiltin}
                onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                className="rounded-[10px] px-3 py-2 text-sm outline-none disabled:opacity-50"
                style={{ background: "var(--glass)", border: "1px solid var(--border)", color: "var(--text)" }}
              />
            </label>
            <label className="flex flex-col gap-1 text-xs font-medium">
              {t("themeId")}
              <input
                value={draft.id}
                disabled={isBuiltin || themes.some((t) => t.id === draft.id)}
                onChange={(e) => setDraft({ ...draft, id: e.target.value })}
                className="rounded-[10px] px-3 py-2 font-mono text-sm outline-none disabled:opacity-50"
                style={{ background: "var(--glass)", border: "1px solid var(--border)", color: "var(--text)" }}
              />
            </label>
            <label className="flex flex-col gap-1 text-xs font-medium">
              {t("themeAuthor")}
              <input
                value={draft.author ?? ""}
                disabled={isBuiltin}
                onChange={(e) => setDraft({ ...draft, author: e.target.value })}
                className="rounded-[10px] px-3 py-2 text-sm outline-none disabled:opacity-50"
                style={{ background: "var(--glass)", border: "1px solid var(--border)", color: "var(--text)" }}
              />
            </label>
            <label className="flex flex-col gap-1 text-xs font-medium">
              {t("themeLicense")}
              <input
                value={draft.license ?? ""}
                disabled={isBuiltin}
                onChange={(e) => setDraft({ ...draft, license: e.target.value })}
                className="rounded-[10px] px-3 py-2 text-sm outline-none disabled:opacity-50"
                style={{ background: "var(--glass)", border: "1px solid var(--border)", color: "var(--text)" }}
              />
            </label>
          </div>

          <div className="mt-4 grid grid-cols-1 gap-2 md:grid-cols-2">
            {varKeys.map((key) => (
              <label key={key} className="flex items-center gap-2 text-xs">
                <span className="w-36 shrink-0 truncate" style={{ color: "var(--text-muted)" }} title={key}>
                  {VAR_LABELS[key] ? t(VAR_LABELS[key]) : key}
                </span>
                <input
                  value={draft.vars?.[key] ?? ""}
                  disabled={isBuiltin}
                  placeholder="(dinamis)"
                  onChange={(e) => updateVar(key, e.target.value)}
                  spellCheck={false}
                  className="min-w-0 flex-1 rounded-[10px] px-2.5 py-1.5 font-mono text-xs outline-none disabled:opacity-50"
                  style={{ background: "var(--glass)", border: "1px solid var(--border)", color: "var(--text)" }}
                />
              </label>
            ))}
          </div>
          <p className="mt-2 text-[11px]" style={{ color: "var(--text-dim)" }}>
            {t("themeHint")}
          </p>

          <div className="mt-4 flex flex-wrap gap-2">
            <button
              onClick={() => void activate(draft.id)}
              disabled={isActive}
              className="flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:opacity-90 disabled:opacity-40"
              style={{ background: "var(--accent)", color: "var(--on-accent)" }}
            >
              <Check size={13} /> {isActive ? t("themeActiveNow") : t("activateTheme")}
            </button>
            {!isBuiltin && (
              <>
                <button
                  onClick={() => void save()}
                  disabled={busy}
                  className="rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10 disabled:opacity-40"
                  style={{ border: "1px solid var(--border-strong)" }}
                >
                  {t("saveTheme")}
                </button>
                <button
                  onClick={() => void remove(draft.id)}
                  className="flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
                  style={{ border: "1px solid var(--border-strong)", color: "#f87171" }}
                >
                  <Trash2 size={13} /> {t("deleteTheme")}
                </button>
              </>
            )}
            <button
              onClick={() => void exportTheme(draft.id)}
              className="flex items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
              style={{ border: "1px solid var(--border-strong)" }}
            >
              <Download size={13} /> {t("exportTheme")}
            </button>
            <label
              className="flex cursor-pointer items-center gap-2 rounded-full px-4 py-2 text-xs font-semibold transition hover:bg-white/10"
              style={{ border: "1px solid var(--border-strong)" }}
            >
              <Upload size={13} /> {t("importTheme")}
              <input type="file" accept=".gltheme,.json,application/json" className="hidden" onChange={(e) => onImportFile(e.target.files?.[0])} />
            </label>
          </div>

          {message && (
            <p className="mt-3 rounded-[14px] px-3 py-2 text-xs" style={{ background: "var(--glass)", color: "var(--text-muted)" }}>
              {message}
            </p>
          )}
        </div>
      )}
    </section>
  );
}
