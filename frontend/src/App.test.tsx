// 관리 콘솔의 로그인과 역할별 메뉴 및 반응형 내비게이션을 검증한다.
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import App from "./App";

const admin = {
  id: "u",
  username: "admin",
  role: "admin",
  is_active: true,
  created_at: "2026-10-23T00:00:00Z",
};
beforeEach(() => {
  vi.stubGlobal(
    "EventSource",
    class {
      addEventListener() {}
      close() {}
    },
  );
  vi.stubGlobal("matchMedia", () => ({
    matches: true,
    addEventListener() {},
    removeEventListener() {},
  }));
});
afterEach(() => vi.unstubAllGlobals());

it("MFA 로그인 대기에서는 콘솔을 열지 않고 코드를 요청한다", async () => {
  vi.stubGlobal("fetch", async (path: string) =>
    path.endsWith("/auth/login")
      ? Response.json(
          { mfa_required: true, expires_at: "2099-01-01T00:00:00Z" },
          { status: 202 },
        )
      : path.endsWith("/auth/options")
        ? Response.json({ passkey_available: false, passkey_reason: "" })
        : Response.json(
            { error: { code: "unauthorized", message: "로그인 필요" } },
            { status: 401 },
          ),
  );
  render(<App />);
  await userEvent.type(await screen.findByLabelText("사용자 이름"), "admin");
  await userEvent.type(screen.getByLabelText("비밀번호"), "password");
  await userEvent.click(screen.getByRole("button", { name: "로그인" }));
  expect(await screen.findByLabelText("인증 코드")).toBeTruthy();
  expect(screen.queryByRole("navigation")).toBeNull();
  expect(screen.queryByLabelText("비밀번호")).toBeNull();
});

function serve(
  role = "admin",
  reply?: (path: string, init?: RequestInit) => Response | undefined,
) {
  vi.stubGlobal("fetch", async (path: string, init?: RequestInit) => {
    const response = reply?.(path, init);
    if (response) return response;
    if (path.endsWith("/auth/me"))
      return Response.json({ user: { ...admin, role }, csrf_token: "csrf" });
    if (path.endsWith("/auth/security"))
      return Response.json({ totp_enabled: false, recovery_codes_remaining: 0, passkeys: [], passkey_available: false, passkey_reason: "" });
    if (path.endsWith("/status"))
      return Response.json({
        version: "dev",
        started_at: "2026-10-23T00:00:00Z",
        plugins_active: 0,
        runs_queued: 0,
        runs_running: 0,
        runs_succeeded: 0,
        runs_failed: 0,
      });
    return Response.json({ items: [], total: 0 });
  });
}
async function openSettingsTab(name: string) {
  await userEvent.click(await screen.findByRole("button", { name: "설정" }));
  await userEvent.click(await screen.findByRole("tab", { name }));
}
it("보안 변경 후 설정 화면에서 복구 코드를 저장하고 로그인을 유지한다", async () => {
  serve("admin", (path) =>
    path.endsWith("/auth/security")
      ? Response.json({
          totp_enabled: false,
          recovery_codes_remaining: 0,
          passkeys: [],
          passkey_available: false,
          passkey_reason: "",
        })
      : path.endsWith("/auth/reauth")
        ? Response.json({ proof: "p", expires_at: "2099-01-01T00:00:00Z" })
        : path.endsWith("/auth/totp/setup")
          ? Response.json({
              secret: "ABCDEF",
              qr_png: "data:image/png;base64,test",
              expires_at: "2099-01-01T00:00:00Z",
            })
          : path.endsWith("/auth/totp/confirm")
            ? Response.json({
                recovery_codes: ["ONE-TIME-RECOVERY"],
                csrf_token: "rotated-csrf",
                user: admin,
              })
            : undefined,
  );
  render(<App />);
  await openSettingsTab("계정 보안");
  await userEvent.click(
    await screen.findByRole("button", { name: "2FA 설정" }),
  );
  await userEvent.type(
    screen.getByLabelText("재인증 비밀번호"),
    "test-password",
  );
  await userEvent.click(screen.getByRole("button", { name: "인증 후 계속" }));
  await userEvent.type(await screen.findByLabelText("인증 코드"), "012345");
  await userEvent.click(screen.getByRole("button", { name: "인증 및 활성화" }));
  expect(await screen.findByText("ONE-TIME-RECOVERY")).toBeTruthy();
  expect(screen.getByRole("navigation", { name: "주 내비게이션" })).toBeTruthy();
  expect(localStorage.getItem("recovery_codes")).toBeNull();
  await userEvent.click(
    screen.getByLabelText("복구 코드를 안전한 곳에 저장했습니다."),
  );
  await userEvent.click(
    screen.getByRole("button", { name: "저장 확인 후 닫기" }),
  );
  expect(screen.getByRole("tab", { name: "계정 보안" }).getAttribute("aria-selected")).toBe("true");
  expect(screen.queryByText("ONE-TIME-RECOVERY")).toBeNull();
});
it("사이드바 접기 상태를 재접속에도 보존한다", async () => {
  serve();
  const view = render(<App />);
  await userEvent.click(
    await screen.findByRole("button", { name: "사이드바 접기" }),
  );
  expect(JSON.parse(localStorage.getItem("modudock-go-display:u")!).collapsed).toBe(true);
  view.unmount();
  render(<App />);
  expect(
    await screen.findByRole("button", { name: "사이드바 펼치기" }),
  ).toBeTruthy();
});
it("조회자에게 관리 기능을 노출하지 않는다", async () => {
  serve("viewer");
  render(<App />);
  await screen.findByRole("heading", { name: "개요" });
  await openSettingsTab("계정 보안");
  expect(screen.queryByRole("tab", { name: "사용자 계정" })).toBeNull();
  expect(screen.queryByRole("tab", { name: "API 토큰" })).toBeNull();
  expect(screen.getAllByRole("tab")).toHaveLength(1);
  expect(
    within(screen.getByRole("navigation", { name: "주 내비게이션" })).getByRole(
      "button",
      { name: "작업 이력" },
    ),
  ).toBeTruthy();
});
it("로그인 실패 사유를 표시한다", async () => {
  vi.stubGlobal("fetch", async (path: string) =>
    Response.json(
      {
        error: {
          code: "unauthorized",
          message: path.endsWith("login")
            ? "계정 정보를 확인해 주세요."
            : "로그인 필요",
        },
      },
      { status: 401 },
    ),
  );
  render(<App />);
  await userEvent.type(await screen.findByLabelText("사용자 이름"), "wrong");
  await userEvent.type(screen.getByLabelText("비밀번호"), "password");
  await userEvent.click(screen.getByRole("button", { name: "로그인" }));
  expect(await screen.findByRole("alert")).toHaveProperty(
    "textContent",
    "계정 정보를 확인해 주세요.",
  );
});
it("모바일 메뉴에서 이동하면 서랍이 닫힌다", async () => {
  serve();
  render(<App />);
  await screen.findByRole("heading", { name: "개요" });
  fireEvent.click(screen.getByRole("button", { name: "메뉴 열기" }));
  const dialog = await screen.findByRole("dialog");
  const history = [...dialog.querySelectorAll("button")].find((b) =>
    b.textContent?.includes("작업 이력"),
  )!;
  fireEvent.click(history);
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(
    screen.getByRole("heading", { name: "작업 이력", level: 1 }),
  ).toBeTruthy();
});

it("모바일 서랍의 계정 메뉴는 화면 안에 머물도록 위쪽에서 연다", async () => {
  serve();
  render(<App />);
  await screen.findByRole("heading", { name: "개요" });
  await userEvent.click(screen.getByRole("button", { name: "메뉴 열기" }));
  await userEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "사이드바 계정 메뉴" }));
  expect((await screen.findByRole("menu")).getAttribute("data-side")).toBe("top");
  await userEvent.keyboard("{Escape}");
  expect(screen.getByRole("dialog")).toBeTruthy();
  expect(document.activeElement).toBe(screen.getByRole("button", { name: "사이드바 계정 메뉴" }));
});

it.each(["admin", "operator"])(
  "%s는 메뉴 없는 플러그인 목록에서 작업 공간에 들어가 실행한다",
  async (role) => {
    const plugin = {
      id: "tasks-only",
      name: "작업 전용",
      version: "1.0.0",
      state: "active",
      repository_url: "https://github.com/example/tasks-only",
      active_release_id: "release-1",
      manifest: {
        id: "tasks-only",
        name: "작업 전용",
        version: "1.0.0",
        data_schema_version: 1,
        tasks: [
          {
            id: "sync",
            title: "동기화",
            input_schema: { type: "object" },
            timeout_seconds: 60,
            idempotent: true,
          },
        ],
      },
    };
    let submitted: unknown;
    serve(role, (path, init) => {
      if (path.includes("/plugins?"))
        return Response.json({ items: [plugin], total: 1 });
      if (path.endsWith("/plugins/tasks-only")) return Response.json(plugin);
      if (path.endsWith("/tasks/sync/runs")) {
        submitted = JSON.parse(String(init?.body));
        return Response.json({
          id: "run-1",
          plugin_id: plugin.id,
          release_id: "release-1",
          task_id: "sync",
          state: "queued",
          progress: 0,
          created_at: "2026-10-23T00:00:00Z",
          started_at: null,
          finished_at: null,
        });
      }
    });
    render(<App />);
    await openSettingsTab("플러그인");
    if (role === "operator") {
      expect(
        screen.queryByRole("heading", { name: "GitHub에서 설치" }),
      ).toBeNull();
      expect(screen.queryByRole("button", { name: "관리" })).toBeNull();
      expect(screen.queryByRole("button", { name: "비활성화" })).toBeNull();
    }
    await userEvent.click(
      await screen.findByRole("button", { name: "작업 공간" }),
    );
    await screen.findByRole("heading", { name: "동기화" });
    await userEvent.click(screen.getByRole("button", { name: "작업 실행" }));
    expect(await screen.findByText("run-1")).toBeTruthy();
    expect(submitted).toEqual({ input: {} });
  },
);

it("꺼진 플러그인 메뉴를 내비게이션에 되살리지 않는다", async () => {
  serve("admin", (path) =>
    path.endsWith("/menus")
      ? Response.json({
          items: [
            {
              plugin_id: "p",
              plugin_name: "숨김",
              id: "hidden",
              title: "숨긴 메뉴",
              icon: "puzzle",
              position: 0,
              enabled: false,
            },
          ],
          total: 1,
        })
      : undefined,
  );
  render(<App />);
  await screen.findByRole("heading", { name: "개요" });
  expect(
    within(
      screen.getByRole("navigation", { name: "주 내비게이션" }),
    ).queryByRole("button", { name: "숨긴 메뉴" }),
  ).toBeNull();
});

it("세션 요청이 401이면 다시 로그인할 수 있다", async () => {
  let expired = false;
  serve("admin", (path) =>
    expired && path.endsWith("/status")
      ? Response.json(
          { error: { code: "unauthorized", message: "세션 만료" } },
          { status: 401 },
        )
      : undefined,
  );
  render(<App />);
  await screen.findByRole("heading", { name: "개요" });
  expired = true;
  await userEvent.click(
    within(
      screen
        .getByRole("heading", { name: "개요", level: 1 })
        .closest("header")!,
    ).getByRole("button", { name: "새로고침" }),
  );
  expect(await screen.findByRole("button", { name: "로그인" })).toBeTruthy();
  expect(screen.queryByRole("navigation")).toBeNull();
});

it("권한 거부 403은 로그인 상태를 유지하고 오류를 표시한다", async () => {
  serve("admin", (path) =>
    path.endsWith("/users?offset=0")
      ? Response.json(
          { error: { code: "forbidden", message: "권한이 없습니다." } },
          { status: 403 },
        )
      : undefined,
  );
  render(<App />);
  await openSettingsTab("사용자 계정");
  expect(await screen.findByRole("alert")).toHaveProperty(
    "textContent",
    "권한이 없습니다.",
  );
  expect(screen.queryByRole("button", { name: "로그인" })).toBeNull();
});

it("이미 만료된 세션의 로그아웃 401도 로그인 화면으로 돌아간다", async () => {
  serve("admin", (path) =>
    path.endsWith("/auth/logout")
      ? Response.json(
          { error: { code: "unauthorized", message: "세션 만료" } },
          { status: 401 },
        )
      : undefined,
  );
  render(<App />);
  await userEvent.click(
    await screen.findByRole("button", { name: "상단 계정 메뉴" }),
  );
  await userEvent.click(await screen.findByRole("menuitem", { name: "로그아웃" }));
  expect(await screen.findByRole("button", { name: "로그인" })).toBeTruthy();
});

it.each(["사이드바 계정 메뉴", "상단 계정 메뉴"])("%s에서 비밀번호 화면으로 이동하며 로그인은 유지한다", async (name) => {
  serve();
  render(<App />);
  const trigger = await screen.findByRole("button", { name });
  trigger.focus();
  await userEvent.keyboard("{Enter}");
  await userEvent.click(await screen.findByRole("menuitem", { name: "비밀번호 변경" }));
  expect(await screen.findByRole("heading", { name: "비밀번호 변경", level: 1 })).toBeTruthy();
  expect(screen.getByLabelText("현재 비밀번호")).toBeTruthy();
  expect(screen.queryByRole("button", { name: "로그인" })).toBeNull();
});

it("계정 메뉴의 비밀번호 변경도 기존 세션 폐기 정책을 사용한다", async () => {
  let submitted: unknown;
  serve("admin", (path, init) => {
    if (path.endsWith("/auth/password")) {
      submitted = JSON.parse(String(init?.body));
      return Response.json({ ok: true });
    }
  });
  render(<App />);
  await userEvent.click(await screen.findByRole("button", { name: "상단 계정 메뉴" }));
  await userEvent.click(await screen.findByRole("menuitem", { name: "비밀번호 변경" }));
  await userEvent.type(screen.getByLabelText("현재 비밀번호"), "old-password");
  await userEvent.type(screen.getByLabelText("새 비밀번호", { exact: true }), "new-password-123");
  await userEvent.type(screen.getByLabelText("새 비밀번호 확인"), "new-password-123");
  await userEvent.click(screen.getByRole("button", { name: "비밀번호 변경" }));
  expect(await screen.findByRole("button", { name: "로그인" })).toBeTruthy();
  expect(submitted).toEqual({ current_password: "old-password", new_password: "new-password-123" });
});

it("표시 설정이 레이아웃에 반영되고 초기화하면 숨긴 메뉴를 복원한다", async () => {
  serve();
  render(<App />);
  await userEvent.click(await screen.findByRole("button", { name: "화면 설정" }));
  const panel = await screen.findByRole("dialog", { name: "표시 설정" });
  for (const label of ["다크", "전체 너비", "스크롤", "플로팅", "오프캔버스"])
    await userEvent.click(within(panel).getByRole("radio", { name: label }));
  const shell = document.querySelector(".app-shell") as HTMLElement;
  expect(document.documentElement.dataset.theme).toBe("dark");
  expect(shell.dataset).toMatchObject({ pageLayout: "full", navbar: "scroll", sidebarStyle: "floating", collapseMode: "offcanvas" });
  await userEvent.click(within(panel).getByRole("button", { name: "표시 설정 닫기" }));
  await userEvent.click(screen.getByRole("button", { name: "사이드바 접기" }));
  expect(screen.queryByRole("navigation", { name: "주 내비게이션" })).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "화면 설정" }));
  await userEvent.click(await screen.findByRole("button", { name: "기본값 복원" }));
  expect(shell.dataset).toMatchObject({ pageLayout: "centered", navbar: "sticky", sidebarStyle: "sidebar", collapseMode: "icon" });
  expect(screen.getByRole("navigation", { name: "주 내비게이션" })).toBeTruthy();
});

it("상단 테마 메뉴와 표시 설정은 같은 값을 사용하고 Escape로 포커스를 돌려준다", async () => {
  serve();
  render(<App />);
  const trigger = await screen.findByRole("button", { name: "테마 선택" });
  await userEvent.click(trigger);
  await userEvent.click(await screen.findByRole("menuitemradio", { name: "다크" }));
  expect(document.documentElement.dataset.theme).toBe("dark");
  await userEvent.click(screen.getByRole("button", { name: "화면 설정" }));
  expect((await screen.findByRole("radio", { name: "다크" })).getAttribute("aria-checked")).toBe("true");
  await userEvent.keyboard("{Escape}");
  await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "화면 설정" })));
});

it("사이드바 연결 표시를 제거하고 푸터에 라이선스·GitHub·서버 버전을 표시한다", async () => {
  serve();
  render(<App />);
  await screen.findByRole("heading", { name: "개요" });
  expect(screen.queryByText("연결됨")).toBeNull();
  const footer = screen.getByRole("contentinfo");
  expect(within(footer).getAllByRole("link").map(link => link.getAttribute("href"))).toEqual(["/third-party-notices.txt", "https://github.com/colaiuta77/modudock"]);
  expect(within(footer).getByRole("link", { name: "GitHub 소스 코드" })).toBeTruthy();
  expect(await within(footer).findByText("버전 dev")).toBeTruthy();
  expect(within(footer).queryByText("소스 코드")).toBeNull();
});

it("설정은 하위 메뉴 없이 가로 탭을 열고 키보드로 화면을 전환한다", async () => {
  serve();
  render(<App />);
  const nav = await screen.findByRole("navigation", { name: "주 내비게이션" });
  expect(within(nav).queryByRole("button", { name: "플러그인" })).toBeNull();
  await userEvent.click(within(nav).getByRole("button", { name: "설정" }));
  expect(await screen.findByRole("heading", { name: "설정", level: 1 })).toBeTruthy();
  const tabs = screen.getByRole("tablist", { name: "설정 메뉴" });
  const account = within(tabs).getByRole("tab", { name: "계정 보안" });
  expect(account.getAttribute("aria-selected")).toBe("true");
  expect(screen.getByRole("tabpanel", { name: "계정 보안" })).toBeTruthy();
  account.focus();
  await userEvent.keyboard("{ArrowRight}");
  expect(within(tabs).getByRole("tab", { name: "플러그인" }).getAttribute("aria-selected")).toBe("true");
  expect(await screen.findByRole("tabpanel", { name: "플러그인" })).toBeTruthy();
  expect(screen.queryByRole("tabpanel", { name: "계정 보안" })).toBeNull();
  expect(within(nav).getByRole("button", { name: "설정" }).getAttribute("aria-current")).toBe("page");
});

it("운영자는 계정 보안·플러그인·스케줄 탭만 사용할 수 있다", async () => {
  serve("operator");
  render(<App />);
  await openSettingsTab("계정 보안");
  expect(screen.getAllByRole("tab").map(tab => tab.textContent)).toEqual(["계정 보안", "플러그인", "스케줄"]);
});

it("모바일 설정 진입은 서랍을 닫고 페이지 탭을 표시한다", async () => {
  serve();
  render(<App />);
  await screen.findByRole("heading", { name: "개요" });
  await userEvent.click(screen.getByRole("button", { name: "메뉴 열기" }));
  await userEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "설정" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(screen.getByRole("tablist", { name: "설정 메뉴" })).toBeTruthy();
});

it("연결 표시가 없어도 서버 상태 조회 오류는 알린다", async () => {
  serve("admin", path => path.endsWith("/status") ? Response.json({ error: { code: "internal", message: "상태 조회 실패" } }, { status: 500 }) : undefined);
  render(<App />);
  expect(await screen.findByRole("alert")).toHaveProperty("textContent", "상태 조회 실패");
});

it("제공한 가로 로고를 쓰고 접으면 심볼로 바꾸며 Go 브랜드를 표시하지 않는다", async () => {
  serve();
  render(<App />);
  const brand = await screen.findByRole("button", { name: "ModuDock 개요" });
  expect(within(brand).getByRole("img", { name: "ModuDock" }).getAttribute("src")).toBe("/branding/modudock-logo.svg");
  expect(screen.queryByText("ModuDock Go")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "사이드바 접기" }));
  expect(within(brand).getByRole("img", { name: "ModuDock" }).getAttribute("src")).toBe("/branding/modudock-symbol.svg");
  await userEvent.click(screen.getByRole("button", { name: "메뉴 열기" }));
  const mobile = within(await screen.findByRole("dialog")).getByRole("button", { name: "ModuDock 개요" });
  expect(within(mobile).getByRole("img", { name: "ModuDock" }).getAttribute("src")).toBe("/branding/modudock-logo.svg");
});

it("로그인 화면에도 제공한 가로 로고와 ModuDock 이름을 사용한다", async () => {
  vi.stubGlobal("fetch", async () => Response.json({ error: { code: "unauthorized", message: "로그인 필요" } }, { status: 401 }));
  render(<App />);
  const heading = await screen.findByRole("heading", { name: "ModuDock", level: 1 });
  expect(within(heading).getByRole("img", { name: "ModuDock" }).getAttribute("src")).toBe("/branding/modudock-logo.svg");
  expect(screen.queryByText("Go")).toBeNull();
});
