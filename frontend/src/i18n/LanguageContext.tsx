import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import { normalizeLang, translate, type DictKey, type Lang } from "./locales";

interface LanguageCtx {
  lang: Lang;
  setLang: (lang: Lang) => void;
  t: (key: DictKey, params?: Record<string, string | number>) => string;
}

const Ctx = createContext<LanguageCtx>({
  lang: "id",
  setLang: () => {},
  t: (key) => key,
});

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [lang, setLangState] = useState<Lang>(() => normalizeLang(window.localStorage.getItem("gl-lang")));

  useEffect(() => {
    let alive = true;
    (PlayerService.GetLanguage() as unknown as Promise<string>)
      .then((saved) => {
        if (!alive) return;
        const normalized = normalizeLang(saved);
        setLangState(normalized);
        window.localStorage.setItem("gl-lang", normalized);
        document.documentElement.lang = normalized;
      })
      .catch(console.error);
    return () => {
      alive = false;
    };
  }, []);

  const setLang = useCallback((next: Lang) => {
    setLangState(next);
    window.localStorage.setItem("gl-lang", next);
    document.documentElement.lang = next;
    void (PlayerService.SetLanguage(next) as unknown as Promise<unknown>).catch(console.error);
  }, []);

  const value = useMemo<LanguageCtx>(
    () => ({
      lang,
      setLang,
      t: (key, params) => translate(lang, key, params),
    }),
    [lang, setLang],
  );

  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

export function useLanguage(): LanguageCtx {
  return useContext(Ctx);
}
