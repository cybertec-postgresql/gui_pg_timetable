export type Role = "viewer" | "operator" | "admin";

export interface User {
  id: number;
  email: string;
  display_name?: string;
  role: Role;
  disabled?: boolean;
  ai_enabled?: boolean; // server has an AI assistant gateway configured
}

export interface Installation {
  id: number;
  name: string;
  slug: string;
  color?: string;
  tags: string[];
  schema_name: string;
  default_client_name?: string;
  worker_api_url?: string;
  read_only: boolean;
  is_prod: boolean;
  enabled: boolean;
  effective_role?: Role;
}

export interface Grant {
  installation_id: number;
  installation_name?: string;
  role: Role;
}

export interface ChainSchedule {
  chain_id: number;
  chain_name: string;
  run_at: string;
  live: boolean;
  kind: string; // cron | every | after | reboot | ondemand
  next_runs: string[];
  capped: boolean;
}

export interface SavedSearch {
  id: number;
  name: string;
  query: { source?: string; range?: string; text?: string; status?: string; level?: string };
  created_at: string;
}

export interface Overview {
  chains_live: number;
  chains_paused: number;
  chains_on_demand: number;
  runs_24h: number;
  failures_24h: number;
  workers_online: number;
}

export interface ChainListItem {
  chain_id: number;
  chain_name: string;
  run_at: string | null;
  max_instances: number | null;
  timeout: number;
  live: boolean;
  self_destruct: boolean;
  exclusive_execution: boolean;
  client_name: string | null;
  has_on_error: boolean;
  task_count: number;
  last_run: string | null;
  last_return_code: number | null;
}

export interface Param {
  order_id: number;
  value: unknown;
}

export interface Task {
  task_id: number;
  task_order: number;
  task_name: string | null;
  kind: string;
  command: string;
  run_as: string | null;
  database_connection: string | null;
  ignore_error: boolean;
  autonomous: boolean;
  timeout: number;
  parameters: Param[];
}

export interface ChainDetail {
  chain_id: number;
  chain_name: string;
  run_at: string | null;
  max_instances: number | null;
  timeout: number;
  live: boolean;
  self_destruct: boolean;
  exclusive_execution: boolean;
  client_name: string | null;
  on_error: string | null;
  tasks: Task[];
}

export interface Run {
  chain_id: number | null;
  task_id: number | null;
  txid: number;
  last_run: string;
  finished: string | null;
  return_code: number | null;
  ignore_error: boolean | null;
  kind: string | null;
  command: string | null;
  client_name: string;
  output: string | null;
  duration_ms: number | null;
  chain_name?: string | null;
  task_name?: string | null;
  installation_name?: string;
}

export interface Session {
  client_pid: number;
  server_pid: number;
  client_name: string;
  started_at: string;
}

export interface ActiveChain {
  chain_id: number;
  chain_name: string | null;
  client_name: string;
  started_at: string;
}

export interface Live {
  sessions: Session[];
  active_chains: ActiveChain[];
}

export interface LogEntry {
  ts: string;
  pid: number;
  log_level: string;
  client_name?: string | null;
  message?: string | null;
  message_data?: unknown;
  installation_name?: string;
}

export interface KindCount {
  kind: string;
  count: number;
}

export interface ExecBucket {
  bucket: string;
  ok: number;
  failed: number;
  running: number;
}

export interface FailingChain {
  chain_id: number;
  name: string;
  failures: number;
  total: number;
}

export interface AuditRow {
  id: number;
  ts: string;
  user_email?: string;
  action: string;
  target_kind?: string;
  target_id?: string;
  summary?: string;
}

export interface DoctorCheck {
  name: string;
  status: string; // pass | warn | fail | info
  detail: string;
}

export interface Diagnosis {
  chain_id: number;
  chain_name: string;
  verdict: string;
  ok: boolean;
  checks: DoctorCheck[];
}

export interface NextRunsResult {
  kind: string;
  expression: string;
  next_runs: string[] | null;
  error?: string;
}

export interface NewInstallation {
  name: string;
  dsn: string;
  schema_name?: string;
  is_prod?: boolean;
  worker_api_url?: string;
}

export interface ParamSpec {
  value: unknown;
}

export interface TaskSpec {
  task_name?: string | null;
  kind: string;
  command: string;
  run_as?: string | null;
  database_connection?: string | null;
  ignore_error: boolean;
  autonomous: boolean;
  timeout: number;
  parameters: ParamSpec[];
}

export interface ChainSpec {
  chain_name: string;
  run_at: string | null;
  max_instances: number | null;
  timeout: number;
  live: boolean;
  self_destruct: boolean;
  exclusive_execution: boolean;
  client_name: string | null;
  on_error: string | null;
  tasks: TaskSpec[];
}

export interface RunTask {
  task_id: number | null;
  task_name: string | null;
  kind: string | null;
  return_code: number | null;
  ignore_error: boolean | null;
  last_run: string;
  finished: string | null;
  duration_ms: number | null;
}

export interface ChainRun {
  txid: number;
  started: string;
  finished: string | null;
  tasks: RunTask[];
}

export interface AlertItem {
  id: number;
  installation_id: number;
  installation_name?: string;
  chain_id: number | null;
  chain_name: string | null;
  task_name: string | null;
  txid: number | null;
  return_code: number | null;
  occurred_at: string;
  message: string;
  delivered: boolean;
  created_at: string;
}

export interface AlertChannel {
  id: number;
  name: string;
  kind: string; // "webhook" | "slack"
  target: string;
  enabled: boolean;
  created_at: string;
}
