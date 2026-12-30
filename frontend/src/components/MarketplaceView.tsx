import { useCallback, useEffect, useMemo, useState } from "react";
import { Check, Download, RefreshCw, Search, Store, Trash2, TriangleAlert } from "lucide-react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { CatalogTheme, InstallRecord } from "../types";
import { useLanguage } from "../i18n/LanguageContext";

export function MarketplaceView() {
  const { t } = useLanguage();
  const [catalog, setCatalog] = useState<CatalogTheme[]>([]);
  const [installed, setInstalled] = useState<InstallRecord[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(false);
  const [busyID, setBusyID] = useState<string | null>(null);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const [cat, inst] = await Promise.all([
        PlayerService.FetchMarketplace() as unknown as Promise<CatalogTheme[]>,
        PlayerService.MarketInstalled() as unknown as Promise<InstallRecord[]>,
      ]);
      setCatalog(cat ?? []);
      setInstalled(inst ?? []);
    } catch (err) {
      const message = String(err);
      // The official index only exists once the repo commits are pushed.
      // Show a friendly explanation instead of the raw runtime error.
      setError(message.includes("404") ? t("marketCatalogUnavailable") : message);
    } finally {
      setLoading(false);
    }
  }, [t]);

  useEffect(() => {
    void load();
    const off = Events.On("marketplace:changed", (ev: any) => {
      setInstalled(((ev?.data ?? ev) as InstallRecord[]) ?? []);
    });
    return off;
  }, [load]);

  const visible = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return catalog;
    return catalog.filter((c) => `${c.name} ${c.author ?? ""} ${c.id}`.toLowerCase().includes(q));
  }, [catalog, query]);

  const act = async (id: string, fn: () => Promise<unknown>) => {
    setBusyID(id);
    setError("");
    try {
      await fn();
      await load();
    } catch (err) {
      setError(String(err));
    } finally {
      setBusyID(null);
    }
  };

  return (
    <div className="glass flex h-full min-h-0 flex-col rounded-[28px] p-6">
      <div className="flex items-center justify-between gap-4">
        <div>
          <div className="label-xs flex items-center gap-1.5">
            <Store size={12} /> Marketplace
          </div>
          <h1 className="mt-1 font-display text-2xl font-extrabold tracking-tight">{t("marketTitle")}</h1>
        </div>
        <button
          onClick={() => void load()}
          disabled={loading}
          className="flex items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold transition hover:bg-white/10 disabled:opacity-50"
          style={{ border: "1px solid var(--border-strong)" }}
        >
          <RefreshCw size={14} className={loading ? "animate-spin" : ""} /> {t("marketReload")}
        </button>
      </div>

      <p className="mt-3 max-w-[560px] text-sm leading-relaxed" style={{ color: "var(--text-muted)" }}>
        {t("marketBody")}
      </p>

      <div className="mt-4 flex items-center gap-2">
        <div className="relative flex-1">
          <Search size={14} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2" style={{ color: "var(--text-dim)" }} />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t("marketSearchPlaceholder")}
            className="w-full rounded-full py-2.5 pl-9 pr-4 text-sm outline-none"
            style={{ background: "var(--glass-soft)", border: "1px solid var(--border)", color: "var(--text)" }}
          />
        </div>
      </div>

      {error && (
        <p className="mt-4 rounded-[14px] px-3 py-2 text-xs" style={{ background: "rgba(248,113,113,0.12)", color: "#fca5a5" }}>
          {error}
        </p>
      )}

      <div className="mt-5 min-h-0 flex-1 overflow-y-auto pr-1">
        {loading && catalog.length === 0 ? (
          <p className="text-sm" style={{ color: "var(--text-muted)" }}>
            {t("marketLoading")}
          </p>
        ) : visible.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center text-center">
            <div className="glass grid h-14 w-14 place-items-center rounded-full">
              <Store size={20} style={{ color: "var(--text-muted)" }} />
            </div>
            <p className="mt-4 max-w-[380px] text-sm leading-relaxed" style={{ color: "var(--text-muted)" }}>
              {query ? t("marketEmptyQuery") : t("marketEmpty")}
            </p>
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3">
            {visible.map((theme) => (
              <article
                key={theme.id}
                className="flex flex-col rounded-[20px] p-4"
                style={{ background: "var(--glass-soft)", border: "1px solid var(--border)" }}
              >
                <div className="flex items-start justify-between gap-2">
                  <h2 className="font-display text-base font-bold">{theme.name}</h2>
                  {theme.version && (
                    <span className="mono shrink-0 rounded-full px-2 py-0.5 text-[10px]" style={{ background: "var(--glass)" }}>
                      v{theme.version}
                    </span>
                  )}
                </div>
                <p className="mt-0.5 truncate text-xs" style={{ color: "var(--text-muted)" }}>
                  {theme.author || t("anonymous")}
                  {theme.license ? ` · ${theme.license}` : ""} · {theme.kind === "lyric" ? t("marketKindLyric") : t("marketKindApp")}
                  {theme.builtinIncluded ? ` · ${t("marketBuiltinLyric")}` : ""}
                </p>
                {theme.description && (
                  <p className="mt-2 line-clamp-3 text-xs leading-relaxed" style={{ color: "var(--text-muted)" }}>
                    {theme.description}
                  </p>
                )}
                {theme.removed && (
                  <p className="mt-2 flex items-start gap-1.5 rounded-[10px] px-2 py-1.5 text-[11px] leading-relaxed" style={{ background: "rgba(248,113,113,0.12)", color: "#fca5a5" }}>
                    <TriangleAlert size={12} className="mt-0.5 shrink-0" />
                    <span>{t("marketRemoved")}{theme.removeReason ? `: ${theme.removeReason}` : ""}.</span>
                  </p>
                )}

                <p className="mt-2 text-[11px]" style={{ color: "var(--text-dim)" }}>
                  {theme.kind === "lyric" ? t("marketActivateHint") : ""}
                </p>
                <div className="mt-auto pt-4">
                  {theme.removed ? (
                    <p className="text-[11px]" style={{ color: "var(--text-dim)" }}>
                      {t("marketRemovedSuffix")}
                    </p>
                  ) : theme.builtinIncluded ? (
                    <p className="flex items-center gap-1.5 text-[11px] font-medium" style={{ color: "var(--text-muted)" }}>
                      <Check size={12} /> {t("marketBuiltinLyric")}
                    </p>
                  ) : theme.installed ? (
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-[11px] font-medium" style={{ color: "var(--text-muted)" }}>
                        {t("marketInstalled")}{theme.installedVersion ? ` v${theme.installedVersion}` : ""}
                      </span>
                      {theme.updateAvailable && (
                        <button
                          disabled={busyID === theme.id}
                          onClick={() => void act(theme.id, () =>
                            theme.kind === "lyric"
                              ? PlayerService.UpdateMarketRicsTheme(theme.id)
                              : PlayerService.UpdateMarketTheme(theme.id),
                          )}
                          className="flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-semibold transition hover:opacity-90 disabled:opacity-40"
                          style={{ background: "var(--accent)", color: "var(--on-accent)" }}
                        >
                          <RefreshCw size={12} /> {t("marketUpdate")}
                        </button>
                      )}
                      <button
                        disabled={busyID === theme.id}
                        onClick={() => void act(theme.id, () =>
                          theme.kind === "lyric"
                            ? PlayerService.UninstallMarketRicsTheme(theme.id)
                            : PlayerService.UninstallMarketTheme(theme.id),
                        )}
                        className="flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-semibold transition hover:bg-white/10 disabled:opacity-40"
                        style={{ border: "1px solid var(--border-strong)" }}
                      >
                        <Trash2 size={12} /> {t("marketUninstall")}
                      </button>
                    </div>
                  ) : (
                    <button
                      disabled={busyID === theme.id}
                      onClick={() => void act(theme.id, () =>
                        theme.kind === "lyric"
                          ? PlayerService.InstallMarketRicsTheme(theme.id)
                          : PlayerService.InstallMarketTheme(theme.id),
                      )}
                      className="flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-semibold transition hover:opacity-90 disabled:opacity-40"
                      style={{ background: "var(--accent)", color: "var(--on-accent)" }}
                    >
                      <Download size={12} /> {busyID === theme.id ? t("marketInstalling") : t("marketInstall")}
                    </button>
                  )}
                </div>
              </article>
            ))}
          </div>
        )}
      </div>

      {installed.length > 0 && (
        <p className="mt-3 text-[11px]" style={{ color: "var(--text-dim)" }}>
          {installed.length} {t("marketInstalledNote")}
        </p>
      )}
    </div>
  );
}
