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

function readPreferences(key: string) {
  const preferences = { ...defaults };
  try {
    const raw = localStorage.getItem(key);
    if (raw === null) {
      const legacy = localStorage.getItem(legacyKey);
      preferences.collapsed = legacy === "true";
      return { preferences, migrate: legacy !== null, error: false };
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
      localStorage.setItem(key, JSON.stringify(preferences));
      if (initial.migrate) localStorage.removeItem(legacyKey);
      setStorageError(false);
    } catch { setStorageError(true); }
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
