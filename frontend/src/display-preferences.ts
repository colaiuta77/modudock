// 계정별 브라우저 표시 설정과 문서 테마를 관리한다.
import { useEffect, useLayoutEffect, useState } from "react";

export type DisplayPreferences = {
  theme: "light" | "dark" | "system";
  pageLayout: "centered" | "full";
  navbar: "sticky" | "scroll";
  sidebarStyle: "inset" | "sidebar" | "floating";
  collapseMode: "icon" | "offcanvas";
  collapsed: boolean;
};
const defaults: DisplayPreferences = {
  theme: "system", pageLayout: "centered", navbar: "sticky",
  sidebarStyle: "sidebar", collapseMode: "icon", collapsed: false,
};
const choices = {
  theme: ["light", "dark", "system"], pageLayout: ["centered", "full"],
  navbar: ["sticky", "scroll"], sidebarStyle: ["inset", "sidebar", "floating"],
  collapseMode: ["icon", "offcanvas"],
};
const legacyKey = "modudock-go-sidebar-collapsed";
// 저장소 삭제까지 차단되면 현재 탭에서만 중복 이전을 막는다.
const consumedLegacy = new WeakSet<Storage>();

function readPreferences(key: string) {
  const preferences = { ...defaults };
  try {
    const raw = localStorage.getItem(key);
    if (raw === null) {
      const legacy = localStorage.getItem(legacyKey);
      const migrate = legacy !== null && !consumedLegacy.has(localStorage);
      preferences.collapsed = migrate && legacy === "true";
      return { preferences, migrate, error: false };
    }
    const value: unknown = JSON.parse(raw);
    if (value && typeof value === "object" && !Array.isArray(value)) {
      const saved = value as Record<string, unknown>;
      for (const name of Object.keys(choices) as (keyof typeof choices)[]) {
        if ((choices[name] as readonly unknown[]).includes(saved[name]))
          Object.assign(preferences, { [name]: saved[name] });
      }
      if (typeof saved.collapsed === "boolean") preferences.collapsed = saved.collapsed;
    }
    return { preferences, migrate: false, error: false };
  } catch {
    return { preferences, migrate: false, error: true };
  }
}

export function useDisplayPreferences(userId: string) {
  const key = `modudock-go-display:${userId}`;
  const [initial] = useState(() => readPreferences(key));
  const [preferences, setPreferences] = useState(initial.preferences);
  const [storageError, setStorageError] = useState(initial.error);
  useEffect(() => {
    try {
      if (initial.migrate) consumedLegacy.add(localStorage);
      localStorage.setItem(key, JSON.stringify(preferences));
      setStorageError(false);
    } catch { setStorageError(true); }
    try {
      if (consumedLegacy.has(localStorage)) localStorage.removeItem(legacyKey);
    } catch { /* 설정 저장 여부와 무관하게 이전 값 제거를 시도한다. */ }
  }, [key, preferences, initial.migrate]);
  useLayoutEffect(() => {
    const media = window.matchMedia?.("(prefers-color-scheme: dark)");
    const apply = () => {
      document.documentElement.dataset.theme = preferences.theme === "system"
        ? media?.matches ? "dark" : "light"
        : preferences.theme;
    };
    apply();
    media?.addEventListener("change", apply);
    return () => media?.removeEventListener("change", apply);
  }, [preferences.theme]);
  return {
    preferences, storageError,
    update: (patch: Partial<DisplayPreferences>) => setPreferences(current => ({ ...current, ...patch })),
    reset: () => setPreferences({ ...defaults }),
  };
}
