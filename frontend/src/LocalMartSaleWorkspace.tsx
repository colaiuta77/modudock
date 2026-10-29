// 세일 원문 작성·게시 이력·알림 설정을 현재 플랫폼의 작업 큐에 연결한다.
import { useEffect, useState, type ReactNode } from "react";
import {
  Bell,
  History,
  Pencil,
  Plus,
  Send,
  Upload,
  RefreshCw,
  Trash2,
} from "lucide-react";
import { body, id, request, type Plugin, type Run } from "./api";
import {
  ErrorBox,
  Field,
  Panel,
  date,
  useAction,
  type PageProps,
} from "./common";
import { Button } from "./components/ui/button";
import { Input } from "./components/ui/input";
import { Textarea } from "./components/ui/textarea";
import { Badge } from "./components/ui/badge";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "./components/ui/tabs";

type Sale = {
  id: string;
  store_id: string;
  sale_date: string;
  title: string;
  raw_text: string;
  status: "draft" | "published" | "expired";
  version: number;
  updated_at: string;
  published_at: string | null;
  push_status?: string;
  push_error?: string;
};
type Envelope<T> = { status: number; data: T & { detail?: string } };
const base = "/plugins/local-mart-sale/resources/sales";
const labels = { draft: "초안", published: "게시됨", expired: "종료됨" };
const pushLabels: Record<string, string> = {
  pending: "알림 대기",
  sent: "발송 완료",
  failed: "발송 실패",
  skipped: "발송 안 함",
  sending: "발송 중 / 확인 필요",
  unknown: "수신 여부 확인 필요",
};
const blank = (): Sale => ({
  id: "",
  store_id: "",
  sale_date: new Intl.DateTimeFormat("sv-SE", {
    timeZone: "Asia/Seoul",
  }).format(new Date()),
  title: "오늘의 할인",
  raw_text: "",
  status: "draft",
  version: 0,
  updated_at: "",
  published_at: null,
});
const fingerprint = (sale: Sale) =>
  JSON.stringify([sale.sale_date, sale.title, sale.raw_text]);
async function sales<T>(path = base, options: RequestInit = {}): Promise<T> {
  const r = await request<Envelope<T>>(path, options);
  if (r.status !== 200)
    throw new Error(r.data?.detail || "세일 요청에 실패했습니다.");
  return r.data;
}

export async function readSaleFile(file: File) {
  if (!file.name.toLowerCase().endsWith(".txt"))
    throw new Error("TXT 파일만 선택할 수 있습니다.");
  if (file.size > 300000)
    throw new Error("TXT 파일은 300KB 이하로 선택해 주세요.");
  const buffer = await file.arrayBuffer();
  let value: string;
  try {
    value = new TextDecoder("utf-8", { fatal: true }).decode(buffer);
  } catch {
    value = new TextDecoder("euc-kr", { fatal: true }).decode(buffer);
  }
  value = value.replace(/^\uFEFF/, "").replace(/\r\n?/g, "\n");
  if (Array.from(value).length > 50000)
    throw new Error("세일 원문은 50,000자 이하로 입력해 주세요.");
  return value;
}

export function LocalMartSaleWorkspace({
  user,
  plugin,
  notify,
  changed,
  settingsPanel,
}: PageProps & { plugin: Plugin; settingsPanel: ReactNode }) {
  const manage = user.role !== "viewer",
    enabled = plugin.state === "active";
  const [tab, setTab] = useState(manage ? "editor" : "history"),
    [draft, setDraft] = useState(blank),
    [saved, setSaved] = useState(""),
    [rows, setRows] = useState<Sale[]>([]),
    [total, setTotal] = useState(0),
    [offset, setOffset] = useState(0),
    [revision, setRevision] = useState(0),
    [error, setError] = useState(""),
    [detail, setDetail] = useState<Sale | null>(null),
    [refreshDraftID, setRefreshDraftID] = useState<string | null>(null),
    [jobId, setJobId] = useState<string | null>(null),
    [job, setJob] = useState<Run | null>(null);
  const { busy, perform } = useAction(notify);
  const locked = busy || !!jobId || !enabled;
  const dirty = fingerprint(draft) !== saved;
  const reload = () => setRevision((n) => n + 1);
  useEffect(() => {
    const c = new AbortController();
    setError("");
    if (enabled)
      void sales<{ items: Sale[]; total: number }>(`${base}?offset=${offset}`, {
        signal: c.signal,
      })
        .then((r) => {
          setRows(r.items);
          setTotal(r.total);
        })
        .catch((e) => {
          if (!c.signal.aborted) setError(e.message);
        });
    return () => c.abort();
  }, [offset, revision, enabled]);
  useEffect(() => {
    const refresh = () => setRevision((n) => n + 1);
    window.addEventListener("modudock:refresh", refresh);
    return () => window.removeEventListener("modudock:refresh", refresh);
  }, []);
  useEffect(() => {
    if (!jobId) return;
    const c = new AbortController();
    let timer: ReturnType<typeof setTimeout>;
    const poll = async () => {
      try {
        const next = await request<Run>(`/runs/${id(jobId)}`, {
          signal: c.signal,
        });
        setJob(next);
        if (next.state === "queued" || next.state === "running") {
          timer = setTimeout(poll, 1500);
        } else {
          if (refreshDraftID) {
            const value = await sales<Sale>(
              `${base}?id=${id(refreshDraftID)}`,
              {
                signal: c.signal,
              },
            );
            setDraft(value);
            setSaved(fingerprint(value));
          }
          setJobId(null);
          setRevision((n) => n + 1);
          setTab("history");
          changed();
        }
      } catch (e) {
        if (!c.signal.aborted) {
          setError(
            e instanceof Error ? e.message : "작업 상태를 확인하지 못했습니다.",
          );
          timer = setTimeout(poll, 5000);
        }
      }
    };
    void poll();
    return () => {
      c.abort();
      clearTimeout(timer);
    };
  }, [jobId, changed, refreshDraftID]);
  function newDraft() {
    if (
      draft.raw_text &&
      dirty &&
      !confirm("저장하지 않은 내용을 버리고 새 글을 작성할까요?")
    )
      return;
    setDraft(blank());
    setSaved("");
    setTab("editor");
    setDetail(null);
  }
  async function open(row: Sale) {
    if (
      manage &&
      draft.raw_text &&
      dirty &&
      !confirm("저장하지 않은 내용을 버리고 선택한 글을 열까요?")
    )
      return;
    await perform(async () => {
      const value = await sales<Sale>(`${base}?id=${id(row.id)}`);
      if (manage && value.status !== "expired") {
        setDraft(value);
        setSaved(fingerprint(value));
        setTab("editor");
      } else setDetail(value);
    }, "");
  }
  async function queue(task: string, input: Record<string, unknown>) {
    await perform(async () => {
      const run = await request<Run>(
        `/plugins/local-mart-sale/tasks/${task}/runs`,
        { method: "POST", body: body({ input }) },
      );
      setJob(run);
      setRefreshDraftID(
        task === "publish" ? String(input.sale_batch_id) : null,
      );
      setJobId(run.id);
      setError("");
    }, "작업을 대기열에 추가했습니다.");
  }
  return (
    <Panel
      title="동네마트 당일 세일"
      description="세일 원문을 작성하고 게시 이력과 푸시 알림을 관리합니다."
      actions={<Badge>{enabled ? "활성" : "비활성"}</Badge>}
    >
      <div className="stack sale-workspace">
        <ErrorBox
          message={
            error ||
            (!enabled ? "비활성 플러그인입니다. 설정에서 활성화해 주세요." : "")
          }
        />
        {job && (
          <div className="notice" role="status">
            최근 게시·알림 작업 ·{" "}
            {job.state === "succeeded"
              ? "완료"
              : job.state === "queued"
                ? "대기 중"
                : job.state === "running"
                  ? "실행 중"
                  : "실패 또는 중단 — 게시 이력과 작업 로그를 확인하세요."}
            {jobId && " 페이지를 닫아도 서버에서 계속 처리합니다."}
          </div>
        )}
        <Tabs value={tab} onValueChange={setTab}>
          <TabsList className="sale-tabs">
            {manage && (
              <TabsTrigger value="editor">
                <Pencil />
                세일 작성
              </TabsTrigger>
            )}
            <TabsTrigger value="history">
              <History />
              게시 이력
            </TabsTrigger>
            {user.role === "admin" && (
              <TabsTrigger value="settings">
                <Bell />
                매장·알림 설정
              </TabsTrigger>
            )}
          </TabsList>
          {manage && (
            <TabsContent value="editor">
              <form
                className="stack"
                onSubmit={(e) => {
                  e.preventDefault();
                  if (Array.from(draft.raw_text).length > 50000) {
                    notify("세일 원문은 50,000자 이하로 입력해 주세요.", true);
                    return;
                  }
                  void perform(async () => {
                    const input = {
                      sale_date: draft.sale_date,
                      title: draft.title,
                      raw_text: draft.raw_text,
                      ...(draft.store_id ? { store_id: draft.store_id } : {}),
                      ...(draft.id
                        ? {
                            id: draft.id,
                            version: draft.version,
                            updated_at: draft.updated_at,
                          }
                        : {}),
                    };
                    const value = await sales<Sale>(base, {
                      method: draft.id ? "PUT" : "POST",
                      body: body(input),
                    });
                    setDraft(value);
                    setSaved(fingerprint(value));
                    reload();
                  }, "초안을 저장했습니다.");
                }}
              >
                <div className="actions">
                  <Button
                    type="button"
                    variant="outline"
                    disabled={locked}
                    onClick={newDraft}
                  >
                    <Plus />새 글 작성
                  </Button>
                  <span className="muted small">
                    행사일은 진열 날짜입니다. 게시 및 알림은 버튼을 누른 뒤 즉시
                    처리됩니다.
                  </span>
                </div>
                <div className="form-grid">
                  <Field label="행사 날짜">
                    <Input
                      aria-label="행사 날짜"
                      type="date"
                      required
                      value={draft.sale_date}
                      disabled={locked}
                      onChange={(e) =>
                        setDraft({ ...draft, sale_date: e.target.value })
                      }
                    />
                  </Field>
                  <Field label="제목">
                    <Input
                      aria-label="제목"
                      required
                      maxLength={160}
                      value={draft.title}
                      disabled={locked}
                      onChange={(e) =>
                        setDraft({ ...draft, title: e.target.value })
                      }
                    />
                  </Field>
                </div>
                <Field label="TXT 파일 불러오기">
                  <Input
                    aria-label="TXT 파일 불러오기"
                    type="file"
                    accept=".txt,text/plain"
                    disabled={locked}
                    onChange={(e) => {
                      const file = e.target.files?.[0];
                      e.target.value = "";
                      if (file)
                        void perform(async () => {
                          const value = await readSaleFile(file);
                          setDraft((current) => ({
                            ...current,
                            raw_text: value,
                          }));
                        }, "TXT 원문을 불러왔습니다.");
                    }}
                  />
                </Field>
                <Field label="세일 원문">
                  <Textarea
                    aria-label="세일 원문"
                    required
                    rows={16}
                    value={draft.raw_text}
                    disabled={locked}
                    placeholder={
                      "★우리동네마트 특급세일★\n\n○야채\n- 파프리카 3개  3,980"
                    }
                    onChange={(e) =>
                      setDraft({ ...draft, raw_text: e.target.value })
                    }
                  />
                </Field>
                <p className="muted small">
                  <Upload size={14} className="inline" /> UTF-8·EUC-KR TXT 지원
                  · {Array.from(draft.raw_text).length.toLocaleString()} /
                  50,000자 · 줄바꿈과 기호를 그대로 저장합니다.
                </p>
                {draft.id && dirty && (
                  <p className="notice">
                    변경한 내용을 초안으로 저장한 뒤 게시해 주세요.
                  </p>
                )}
                <div className="actions">
                  <Button variant="outline" disabled={locked || !dirty}>
                    초안 저장
                  </Button>
                  <Button
                    type="button"
                    disabled={
                      locked || !draft.id || dirty || draft.status !== "draft"
                    }
                    onClick={() => {
                      if (
                        confirm(
                          "저장된 원문을 게시하고 푸시 알림을 처리할까요?",
                        )
                      )
                        void queue("publish", {
                          sale_batch_id: draft.id,
                          version: draft.version,
                          updated_at: draft.updated_at,
                        });
                    }}
                  >
                    <Send />
                    게시 및 알림
                  </Button>
                </div>
              </form>
            </TabsContent>
          )}
          <TabsContent value="history">
            <div className="stack">
              <div className="actions">
                <Button variant="outline" disabled={busy} onClick={reload}>
                  <RefreshCw />
                  새로고침
                </Button>
                {manage && (
                  <Button disabled={locked} onClick={newDraft}>
                    <Plus />새 글 작성
                  </Button>
                )}
                <span className="muted">총 {total}건</span>
              </div>
              <div className="table-scroll">
                <table>
                  <thead>
                    <tr>
                      <th>행사일</th>
                      <th>제목</th>
                      <th>상태</th>
                      <th>버전</th>
                      <th>알림</th>
                      <th>게시 시각</th>
                      <th>관리</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((row) => (
                      <tr key={row.id}>
                        <td>{row.sale_date}</td>
                        <td>{row.title}</td>
                        <td>
                          <Badge>{labels[row.status]}</Badge>
                        </td>
                        <td>{row.version}</td>
                        <td>
                          {pushLabels[row.push_status || ""] || "-"}
                          {row.push_error && <small>{row.push_error}</small>}
                        </td>
                        <td>
                          {row.published_at ? date(row.published_at) : "-"}
                        </td>
                        <td>
                          <div className="actions">
                            <Button
                              variant="outline"
                              size="sm"
                              disabled={locked}
                              onClick={() => void open(row)}
                            >
                              열기
                            </Button>
                            {manage && row.status === "draft" && (
                              <Button
                                variant="outline"
                                size="sm"
                                disabled={locked}
                                aria-label={`${row.title} 초안 삭제`}
                                onClick={() => {
                                  if (confirm("이 초안을 삭제할까요?"))
                                    void perform(async () => {
                                      await sales(base, {
                                        method: "DELETE",
                                        body: body({ id: row.id }),
                                      });
                                      if (draft.id === row.id) {
                                        setDraft(blank());
                                        setSaved("");
                                      }
                                      reload();
                                    }, "초안을 삭제했습니다.");
                                }}
                              >
                                <Trash2 />
                              </Button>
                            )}
                            {manage &&
                              row.status === "published" &&
                              ["pending", "failed", "skipped"].includes(
                                row.push_status || "",
                              ) && (
                                <Button
                                  variant="outline"
                                  size="sm"
                                  disabled={locked}
                                  onClick={() => {
                                    if (
                                      confirm(
                                        "이 게시 버전의 알림을 다시 요청할까요?",
                                      )
                                    )
                                      void queue("send-notification", {
                                        sale_batch_id: row.id,
                                        version: row.version,
                                      });
                                  }}
                                >
                                  알림 재시도
                                </Button>
                              )}
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              {!rows.length && <p className="empty">저장된 세일이 없습니다.</p>}
              <div className="actions">
                <Button
                  variant="outline"
                  disabled={offset === 0}
                  onClick={() => setOffset(Math.max(0, offset - 50))}
                >
                  이전
                </Button>
                <Button
                  variant="outline"
                  disabled={offset + 50 >= total}
                  onClick={() => setOffset(offset + 50)}
                >
                  다음
                </Button>
              </div>
              {detail && (
                <section className="edit-panel stack">
                  <h3>
                    {detail.title} · {detail.sale_date}
                  </h3>
                  <pre className="sale-text">{detail.raw_text}</pre>
                  <Button variant="outline" onClick={() => setDetail(null)}>
                    닫기
                  </Button>
                </section>
              )}
            </div>
          </TabsContent>
          {user.role === "admin" && (
            <TabsContent value="settings">
              <div className="stack">
                <p className="notice">
                  서비스 계정 JSON은 서버의 읽기 가능한 파일 경로로 지정하세요.
                  앱은 기존 FCM 주제를 그대로 구독하며, 원문은 공개 API에서
                  조회합니다.
                </p>
                {settingsPanel}
              </div>
            </TabsContent>
          )}
        </Tabs>
      </div>
    </Panel>
  );
}
