import type { ChainDetail } from "../types";

// A pipeline step is a chain task with display-derived properties — the model
// behind the G1 visualization. This transform is pure and unit-tested.
export interface PipelineStep {
  taskId: number;
  order: number;
  name: string;
  kind: string;
  commandPreview: string;
  paramCount: number;
  autonomous: boolean;
  ignoreError: boolean;
  timeout: number;
  canRollback: boolean;
  onErrorLabel: string;
}

export interface PipelineModel {
  steps: PipelineStep[];
  hasOnError: boolean;
  scheduleLabel: string;
  scheduleKind: string;
}

export function kindColor(kind: string): string {
  switch (kind) {
    case "SQL":
      return "var(--sql)";
    case "PROGRAM":
      return "var(--program)";
    case "BUILTIN":
      return "var(--builtin)";
    default:
      return "var(--muted)";
  }
}

export function describeSchedule(runAt: string | null): { label: string; kind: string } {
  const s = (runAt ?? "").trim();
  if (s === "") return { label: "On demand", kind: "ondemand" };
  if (s === "@reboot") return { label: "At worker start", kind: "reboot" };
  if (s.startsWith("@every")) return { label: "Every " + s.slice("@every".length).trim(), kind: "every" };
  if (s.startsWith("@after")) return { label: "After start: " + s.slice("@after".length).trim(), kind: "after" };
  return { label: s, kind: "cron" };
}

function firstLine(cmd: string): string {
  const line = (cmd.split("\n")[0] ?? "").trim();
  return line.length > 60 ? line.slice(0, 57) + "…" : line;
}

export function buildPipeline(chain: ChainDetail): PipelineModel {
  const steps: PipelineStep[] = chain.tasks.map((t) => ({
    taskId: t.task_id,
    order: t.task_order,
    name: t.task_name ?? t.command,
    kind: t.kind,
    commandPreview: t.kind === "BUILTIN" ? t.command : firstLine(t.command),
    paramCount: t.parameters.length,
    autonomous: t.autonomous,
    ignoreError: t.ignore_error,
    timeout: t.timeout,
    canRollback: t.kind === "SQL" && !t.autonomous,
    onErrorLabel: t.ignore_error ? "continue on error" : "stop chain",
  }));
  const schedule = describeSchedule(chain.run_at);
  return {
    steps,
    hasOnError: !!(chain.on_error && chain.on_error.trim() !== ""),
    scheduleLabel: schedule.label,
    scheduleKind: schedule.kind,
  };
}
