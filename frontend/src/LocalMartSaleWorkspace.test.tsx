// 세일 원문 편집의 저장·게시 경계와 읽기 전용 권한을 검증한다.
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { LocalMartSaleWorkspace, readSaleFile } from "./LocalMartSaleWorkspace";
import type { Plugin, User } from "./api";

afterEach(() => vi.unstubAllGlobals());
const plugin: Plugin = {
  id: "local-mart-sale",
  name: "오늘의 세일",
  version: "1.0.0",
  state: "active",
  repository_url: "",
  active_release_id: "r",
  manifest: {
    id: "local-mart-sale",
    name: "오늘의 세일",
    version: "1.0.0",
    data_schema_version: 1,
  },
};
const user: User = {
  id: "u",
  username: "tester",
  role: "admin",
  is_active: true,
  created_at: "",
};
const saved = {
  id: "b1",
  store_id: "main",
  sale_date: "2026-10-30",
  title: "내일 할인",
  raw_text: "사과 1,000",
  status: "draft",
  version: 2,
  updated_at: "stamp",
  published_at: null,
};
it("게시 후 대기 상태의 알림만 별도로 재시도할 수 있다", async () => {
  const requests: string[] = [];
  vi.stubGlobal("fetch", async (path: string) => {
    requests.push(path);
    if (path.includes("/tasks/send-notification/"))
      return Response.json({ id: "retry1", state: "queued" });
    if (path.includes("/runs/"))
      return Response.json({ id: "retry1", state: "succeeded" });
    return Response.json({
      status: 200,
      data: {
        items: [{ ...saved, status: "published", push_status: "pending" }],
        total: 1,
      },
    });
  });
  vi.spyOn(window, "confirm").mockReturnValue(true);
  await act(async () => {
    render(
      <LocalMartSaleWorkspace
        {...{ user, plugin }}
        notify={() => {}}
        changed={() => {}}
        settingsPanel={null}
      />,
    );
  });
  await userEvent.click(screen.getByRole("tab", { name: /게시 이력/ }));
  await userEvent.click(
    await screen.findByRole("button", { name: "알림 재시도" }),
  );
  await waitFor(() =>
    expect(
      requests.some((p) => p.includes("/tasks/send-notification/runs")),
    ).toBe(true),
  );
});
it("저장한 버전만 게시하고 미저장 수정은 게시하지 않는다", async () => {
  const submissions: Record<string, unknown>[] = [];
  const updates: Record<string, unknown>[] = [];
  vi.stubGlobal("fetch", async (path: string, opts?: RequestInit) => {
    if (path.includes("/tasks/publish/")) {
      submissions.push(JSON.parse(String(opts?.body)));
      return Response.json({ id: "run1", state: "queued" });
    }
    if (path.includes("/runs/run1"))
      return Response.json({ id: "run1", state: "succeeded" });
    if (path.includes("?id=b1"))
      return Response.json({
        status: 200,
        data: {
          ...saved,
          status: "published",
          version: 3,
          updated_at: "published-stamp",
        },
      });
    if (opts?.method === "PUT") updates.push(JSON.parse(String(opts.body)));
    if (opts?.method === "POST" || opts?.method === "PUT")
      return Response.json({
        status: 200,
        data: { ...saved, ...JSON.parse(String(opts.body)) },
      });
    return Response.json({ status: 200, data: { items: [], total: 0 } });
  });
  vi.spyOn(window, "confirm").mockReturnValue(true);
  await act(async () => {
    render(
      <LocalMartSaleWorkspace
        {...{ user, plugin }}
        notify={() => {}}
        changed={() => {}}
        settingsPanel={<div>설정 화면</div>}
      />,
    );
  });
  const publish = screen.getByRole("button", {
    name: "게시 및 알림",
  }) as HTMLButtonElement;
  expect(publish.disabled).toBe(true);
  await userEvent.type(screen.getByLabelText("세일 원문"), "사과 1,000");
  await userEvent.click(screen.getByRole("button", { name: "초안 저장" }));
  await waitFor(() => expect(publish.disabled).toBe(false));
  await userEvent.type(screen.getByLabelText("세일 원문"), "\n배 2,000");
  expect(publish.disabled).toBe(true);
  await userEvent.click(screen.getByRole("button", { name: "초안 저장" }));
  await waitFor(() => expect(publish.disabled).toBe(false));
  await userEvent.click(publish);
  await waitFor(() =>
    expect(submissions).toEqual([
      { input: { sale_batch_id: "b1", version: 2, updated_at: "stamp" } },
    ]),
  );
  expect(updates[0]).toMatchObject({
    id: "b1",
    version: 2,
    updated_at: "stamp",
  });
  await waitFor(() =>
    expect(
      screen
        .getByRole("tab", { name: /게시 이력/ })
        .getAttribute("aria-selected"),
    ).toBe("true"),
  );
  await userEvent.click(screen.getByRole("tab", { name: /세일 작성/ }));
  expect(
    (screen.getByRole("button", { name: "게시 및 알림" }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  expect(
    (screen.getByRole("button", { name: "초안 저장" }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
});
it("viewer에게 작성과 설정을 노출하지 않고 게시 이력만 제공한다", async () => {
  vi.stubGlobal("fetch", async () =>
    Response.json({ status: 200, data: { items: [saved], total: 1 } }),
  );
  await act(async () => {
    render(
      <LocalMartSaleWorkspace
        user={{ ...user, role: "viewer" }}
        plugin={plugin}
        notify={() => {}}
        changed={() => {}}
        settingsPanel={null}
      />,
    );
  });
  expect(await screen.findByText("내일 할인")).toBeTruthy();
  expect(screen.queryByRole("tab", { name: /세일 작성/ })).toBeNull();
  expect(screen.queryByRole("tab", { name: /매장·알림 설정/ })).toBeNull();
  expect(screen.queryByRole("button", { name: "게시 및 알림" })).toBeNull();
});
it("다른 글의 알림 재시도는 미저장 편집을 덮어쓰지 않는다", async () => {
  const changed = vi.fn();
  vi.stubGlobal("fetch", async (path: string) => {
    if (path.includes("/tasks/send-notification/"))
      return Response.json({ id: "retry2", state: "queued" });
    if (path.includes("/runs/"))
      return Response.json({ id: "retry2", state: "succeeded" });
    if (path.includes("?id=b1"))
      return Response.json({ status: 200, data: saved });
    return Response.json({
      status: 200,
      data: {
        items: [
          saved,
          {
            ...saved,
            id: "b2",
            title: "다른 글",
            status: "published",
            push_status: "pending",
          },
        ],
        total: 2,
      },
    });
  });
  vi.spyOn(window, "confirm").mockReturnValue(true);
  await act(async () => {
    render(
      <LocalMartSaleWorkspace
        {...{ user, plugin, changed }}
        notify={() => {}}
        settingsPanel={null}
      />,
    );
  });
  await userEvent.click(screen.getByRole("tab", { name: /게시 이력/ }));
  await userEvent.click(screen.getAllByRole("button", { name: "열기" })[0]);
  await userEvent.type(
    await screen.findByLabelText("세일 원문"),
    "\n미저장 수정",
  );
  await userEvent.click(screen.getByRole("tab", { name: /게시 이력/ }));
  await userEvent.click(screen.getByRole("button", { name: "알림 재시도" }));
  await waitFor(() => expect(changed).toHaveBeenCalled());
  await userEvent.click(screen.getByRole("tab", { name: /세일 작성/ }));
  expect(
    (screen.getByLabelText("세일 원문") as HTMLTextAreaElement).value,
  ).toBe("사과 1,000\n미저장 수정");
});
it("TXT는 UTF-8과 EUC-KR을 읽고 크기와 문자 수를 제한한다", async () => {
  const file = (bytes: Uint8Array, name = "sale.txt") =>
    ({
      name,
      size: bytes.length,
      arrayBuffer: async () => bytes.buffer,
    }) as File;
  expect(
    await readSaleFile(file(new TextEncoder().encode("\uFEFF사과\r\n1,000"))),
  ).toBe("사과\n1,000");
  expect(
    await readSaleFile(file(new Uint8Array([0xbb, 0xe7, 0xb0, 0xfa]))),
  ).toBe("사과");
  await expect(
    readSaleFile(file(new TextEncoder().encode("가".repeat(50001)))),
  ).rejects.toThrow("50,000");
  await expect(readSaleFile(file(new Uint8Array(400000)))).rejects.toThrow();
  await expect(
    readSaleFile(file(new Uint8Array(), "sale.html")),
  ).rejects.toThrow("TXT");
});
