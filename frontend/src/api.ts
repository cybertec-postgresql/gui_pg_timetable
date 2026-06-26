import type {
  AlertChannel, AlertItem, AuditRow, ChainDetail, ChainListItem, ChainRun, ChainSchedule, ChainSpec, Diagnosis, ExecBucket, FailingChain, Grant, Installation,
  KindCount, Live, LogEntry, NewInstallation, NextRunsResult, Overview, Run, SavedSearch, User,
} from "./types";

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

const jsonHeaders = { "Content-Type": "application/json" };

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, { credentials: "include", ...init });
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      const body = await res.json();
      if (body && typeof body.error === "string") msg = body.error;
    } catch {
      /* non-JSON error body */
    }
    throw new ApiError(res.status, msg);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

async function reqText(path: string): Promise<string> {
  const res = await fetch(path, { credentials: "include" });
  if (!res.ok) throw new ApiError(res.status, `HTTP ${res.status}`);
  return res.text();
}

export const api = {
  me: () => req<User>("/api/me"),
  login: (email: string, password: string) =>
    req<User>("/api/auth/login", { method: "POST", headers: jsonHeaders, body: JSON.stringify({ email, password }) }),
  logout: () => req<void>("/api/auth/logout", { method: "POST" }),

  installations: () => req<Installation[]>("/api/installations"),
  createInstallation: (body: NewInstallation) =>
    req<Installation>("/api/installations", { method: "POST", headers: jsonHeaders, body: JSON.stringify(body) }),
  deleteInstallation: (id: number) => req<void>(`/api/installations/${id}`, { method: "DELETE" }),
  testInstallation: (id: number) => req<TestResult>(`/api/installations/${id}/test`, { method: "POST" }),

  users: () => req<User[]>("/api/users"),
  createUser: (body: { email: string; display_name?: string; role: string; password: string }) =>
    req<{ id: number }>("/api/users", { method: "POST", headers: jsonHeaders, body: JSON.stringify(body) }),
  updateUser: (id: number, body: { role?: string; disabled?: boolean }) =>
    req<{ ok: boolean }>(`/api/users/${id}`, { method: "PATCH", headers: jsonHeaders, body: JSON.stringify(body) }),
  revokeUserSessions: (id: number) => req<{ revoked: number }>(`/api/users/${id}/logout`, { method: "POST" }),
  userGrants: (uid: number) => req<Grant[]>(`/api/users/${uid}/grants`),
  setGrant: (uid: number, instId: number, role: string) =>
    req<{ ok: boolean }>(`/api/users/${uid}/grants/${instId}`, { method: "PUT", headers: jsonHeaders, body: JSON.stringify({ role }) }),
  deleteGrant: (uid: number, instId: number) => req<void>(`/api/users/${uid}/grants/${instId}`, { method: "DELETE" }),

  overview: (id: number) => req<Overview>(`/api/installations/${id}/overview`),
  chains: (id: number, q = "", offset = 0, limit = 50) =>
    req<{ chains: ChainListItem[]; total: number; limit: number; offset: number }>(
      `/api/installations/${id}/chains?` + new URLSearchParams({ q, offset: String(offset), limit: String(limit) }).toString(),
    ),
  chain: (id: number, cid: number) => req<ChainDetail>(`/api/installations/${id}/chains/${cid}`),
  nextRuns: (id: number, cid: number, n = 5) =>
    req<NextRunsResult>(`/api/installations/${id}/chains/${cid}/next-runs?n=${n}`),
  doctor: (id: number, cid: number) => req<Diagnosis>(`/api/installations/${id}/chains/${cid}/doctor`),
  chainRuns: (id: number, cid: number, range = "7d", limit = 50) =>
    req<{ runs: ChainRun[] }>(`/api/installations/${id}/chains/${cid}/runs?range=${range}&limit=${limit}`),
  exportChain: (id: number, cid: number) => req<ChainSpec>(`/api/installations/${id}/chains/${cid}/export`),
  exportChainSQL: (id: number, cid: number) => reqText(`/api/installations/${id}/chains/${cid}/export?format=sql`),
  schedule: (id: number, hours = 24) =>
    req<{ hours: number; chains: ChainSchedule[] }>(`/api/installations/${id}/schedule?hours=${hours}`),

  savedSearches: () => req<SavedSearch[]>("/api/saved-searches"),
  createSavedSearch: (name: string, query: unknown) =>
    req<{ id: number }>("/api/saved-searches", { method: "POST", headers: jsonHeaders, body: JSON.stringify({ name, query }) }),
  deleteSavedSearch: (id: number) => req<void>(`/api/saved-searches/${id}`, { method: "DELETE" }),
  searchExecutions: (params: string) => req<{ results: Run[]; skipped: string[] }>(`/api/search/executions?${params}`),
  searchLogs: (params: string) => req<{ results: LogEntry[]; skipped: string[] }>(`/api/search/logs?${params}`),
  runs: (id: number, query = "") => req<Run[]>(`/api/installations/${id}/runs?${query}`),
  logs: (id: number, query = "") => req<LogEntry[]>(`/api/installations/${id}/logs?${query}`),
  audit: (id: number, query = "") => req<AuditRow[]>(`/api/installations/${id}/audit?${query}`),
  live: (id: number) => req<Live>(`/api/installations/${id}/live`),
  tasksByKind: (id: number) => req<KindCount[]>(`/api/installations/${id}/analytics/tasks`),
  executions: (id: number, range = "24h", bucket = "hour") =>
    req<ExecBucket[]>(`/api/installations/${id}/analytics/executions?range=${range}&bucket=${bucket}`),
  topFailing: (id: number, range = "7d") =>
    req<FailingChain[]>(`/api/installations/${id}/analytics/top-failing?range=${range}`),

  runChain: (id: number, cid: number, worker?: string) =>
    req<{ ok: boolean; worker?: string }>(`/api/installations/${id}/chains/${cid}/run`, {
      method: "POST",
      headers: jsonHeaders,
      body: JSON.stringify(worker ? { worker } : {}),
    }),
  stopChain: (id: number, cid: number) =>
    req<{ ok: boolean }>(`/api/installations/${id}/chains/${cid}/stop`, { method: "POST" }),
  setChainLive: (id: number, cid: number, live: boolean) =>
    req<{ ok: boolean; live: boolean }>(`/api/installations/${id}/chains/${cid}/live`, {
      method: "POST",
      headers: jsonHeaders,
      body: JSON.stringify({ live }),
    }),

  validateCron: (id: number, expr: string) =>
    req<{ valid: boolean; kind?: string; next_runs?: string[]; error?: string }>(
      `/api/installations/${id}/cron/validate`,
      { method: "POST", headers: jsonHeaders, body: JSON.stringify({ expr }) },
    ),
  createChain: (id: number, spec: ChainSpec) =>
    req<{ chain_id: number }>(`/api/installations/${id}/chains`, { method: "POST", headers: jsonHeaders, body: JSON.stringify(spec) }),
  updateChain: (id: number, cid: number, spec: ChainSpec) =>
    req<{ ok: boolean }>(`/api/installations/${id}/chains/${cid}`, { method: "PUT", headers: jsonHeaders, body: JSON.stringify(spec) }),
  deleteChain: (id: number, cid: number) =>
    req<void>(`/api/installations/${id}/chains/${cid}`, { method: "DELETE" }),

  alerts: () => req<AlertItem[]>("/api/alerts"),
  alertChannels: () => req<AlertChannel[]>("/api/alert-channels"),
  createAlertChannel: (body: { name: string; kind: string; target: string }) =>
    req<AlertChannel>("/api/alert-channels", { method: "POST", headers: jsonHeaders, body: JSON.stringify(body) }),
  updateAlertChannel: (id: number, enabled: boolean) =>
    req<{ ok: boolean }>(`/api/alert-channels/${id}`, { method: "PATCH", headers: jsonHeaders, body: JSON.stringify({ enabled }) }),
  deleteAlertChannel: (id: number) => req<void>(`/api/alert-channels/${id}`, { method: "DELETE" }),
  testAlertChannel: (id: number) => req<{ ok: boolean; error?: string }>(`/api/alert-channels/${id}/test`, { method: "POST" }),

  explainRun: (id: number, run: { chain_id: number | null; task_id: number | null; txid: number }) =>
    req<{ explanation: string; model: string }>(`/api/installations/${id}/ai/explain-run`, {
      method: "POST",
      headers: jsonHeaders,
      body: JSON.stringify({ chain_id: run.chain_id, task_id: run.task_id, txid: run.txid }),
    }),
};

export interface TestResult {
  ok: boolean;
  error?: string;
  installation: Installation;
  schema?: {
    postgres_version: string;
    schema_present: boolean;
    chains: number;
    tasks: number;
    workers: number;
  };
  worker?: { configured: boolean; reachable: boolean; live: boolean; ready: boolean };
}
