// 계정별 표시 설정의 저장·복원과 시스템 테마 전환을 검증한다.
import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useDisplayPreferences } from "./display-preferences";

let dark = false;
const listeners = new Set<() => void>();
beforeEach(() => {
  dark = false;
  listeners.clear();
  vi.stubGlobal("matchMedia", () => ({
    get matches() { return dark; },
    addEventListener: (_: string, fn: () => void) => listeners.add(fn),
    removeEventListener: (_: string, fn: () => void) => listeners.delete(fn),
  }));
});
afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); });

it("계정 설정을 복원하며 다른 계정에는 기본값을 사용한다", () => {
  const first = renderHook(() => useDisplayPreferences("a"));
  act(() => first.result.current.update({ theme: "dark", collapsed: true, pageLayout: "full" }));
  expect(document.documentElement.dataset.theme).toBe("dark");
  first.unmount();
  const second = renderHook(() => useDisplayPreferences("b"));
  expect(second.result.current.preferences.collapsed).toBe(false);
  expect(second.result.current.preferences.theme).toBe("system");
  second.unmount();
  const restored = renderHook(() => useDisplayPreferences("a"));
  expect(restored.result.current.preferences).toMatchObject({ theme: "dark", collapsed: true, pageLayout: "full" });
});

it("전역 접기 값을 첫 계정에만 한 번 이전한다", () => {
  localStorage.setItem("modudock-go-sidebar-collapsed", "true");
  const first = renderHook(() => useDisplayPreferences("a"));
  expect(first.result.current.preferences.collapsed).toBe(true);
  expect(localStorage.getItem("modudock-go-sidebar-collapsed")).toBeNull();
  first.unmount();
  const second = renderHook(() => useDisplayPreferences("b"));
  expect(second.result.current.preferences.collapsed).toBe(false);
});

it.each(["not json", "null", "[]", '{"theme":"wrong","collapsed":"true","navbar":"fixed"}'])(
  "손상되거나 허용하지 않은 저장값을 기본값으로 처리한다. %s", (value) => {
    localStorage.setItem("modudock-go-display:a", value);
    const { result } = renderHook(() => useDisplayPreferences("a"));
    expect(result.current.preferences).toEqual({ theme: "system", pageLayout: "centered", navbar: "sticky", sidebarStyle: "sidebar", collapseMode: "icon", collapsed: false });
  },
);

it("저장소 읽기와 쓰기가 차단돼도 현재 탭에서 설정을 바꾼다", () => {
  vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => { throw new Error("blocked"); });
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => { throw new Error("blocked"); });
  const { result } = renderHook(() => useDisplayPreferences("a"));
  act(() => result.current.update({ theme: "dark" }));
  expect(result.current.preferences.theme).toBe("dark");
  expect(result.current.storageError).toBe(true);
  expect(document.documentElement.dataset.theme).toBe("dark");
});

it("설정 저장과 이전 key 제거가 모두 실패해도 다른 계정에 접기 값을 넘기지 않는다", () => {
  localStorage.setItem("modudock-go-sidebar-collapsed", "true");
  const storage = new Proxy(localStorage, {
    get(target, key) {
      if (key === "setItem" || key === "removeItem") return () => { throw new Error("storage blocked"); };
      const value = Reflect.get(target, key, target);
      return typeof value === "function" ? value.bind(target) : value;
    },
  });
  vi.stubGlobal("localStorage", storage);
  const first = renderHook(() => useDisplayPreferences("quota-a"));
  expect(first.result.current.preferences.collapsed).toBe(true);
  first.unmount();
  const second = renderHook(() => useDisplayPreferences("quota-b"));
  expect(second.result.current.preferences.collapsed).toBe(false);
  expect(second.result.current.storageError).toBe(true);
});

it("시스템 테마 변경을 따르고 명시적 테마에서는 무시한다", () => {
  const { result, unmount } = renderHook(() => useDisplayPreferences("a"));
  expect(document.documentElement.dataset.theme).toBe("light");
  act(() => { dark = true; listeners.forEach(fn => fn()); });
  expect(document.documentElement.dataset.theme).toBe("dark");
  act(() => result.current.update({ theme: "light" }));
  act(() => listeners.forEach(fn => fn()));
  expect(document.documentElement.dataset.theme).toBe("light");
  unmount();
  expect(listeners.size).toBe(0);
});

it("초기화는 현재 계정만 바꾸고 다른 계정의 설정은 보존한다", () => {
  localStorage.setItem("modudock-go-display:b", '{"theme":"dark"}');
  const { result } = renderHook(() => useDisplayPreferences("a"));
  act(() => result.current.update({ theme: "dark", collapseMode: "offcanvas", collapsed: true }));
  act(() => result.current.reset());
  expect(result.current.preferences).toMatchObject({ theme: "system", collapseMode: "icon", collapsed: false });
  expect(JSON.parse(localStorage.getItem("modudock-go-display:a")!).collapsed).toBe(false);
  expect(localStorage.getItem("modudock-go-display:b")).toBe('{"theme":"dark"}');
});
