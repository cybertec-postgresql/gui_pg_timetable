import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../api";
import type { ChainDetail, ChainSpec, ParamSpec, TaskSpec } from "../types";
import { DOCS, DocLink } from "../lib/docs";
import { SqlEditor } from "./SqlEditor";

const BUILTINS = ["NoOp", "Sleep", "Log", "SendMail", "Download", "CopyFromFile", "CopyToFile", "CopyFromProgram", "CopyToProgram", "Shutdown"];
const KINDS = ["SQL", "PROGRAM", "BUILTIN"];

interface FormTask {
  task_name: string;
  kind: string;
  command: string;
  run_as: string;
  autonomous: boolean;
  ignore_error: boolean;
  timeout: number;
  paramText: string;
}
interface FormChain {
  chain_name: string;
  run_at: string;
  client_name: string;
  max_instances: string;
  timeout: number;
  live: boolean;
  self_destruct: boolean;
  exclusive_execution: boolean;
  on_error: string;
  tasks: FormTask[];
}

const emptyTask = (): FormTask => ({ task_name: "", kind: "SQL", command: "", run_as: "", autonomous: false, ignore_error: false, timeout: 0, paramText: "" });
const defaultForm = (): FormChain => ({ chain_name: "", run_at: "", client_name: "", max_instances: "", timeout: 0, live: false, self_destruct: false, exclusive_execution: false, on_error: "", tasks: [emptyTask()] });

function fromChain(c: ChainDetail): FormChain {
  return {
    chain_name: c.chain_name,
    run_at: c.run_at ?? "",
    client_name: c.client_name ?? "",
    max_instances: c.max_instances != null ? String(c.max_instances) : "",
    timeout: c.timeout,
    live: c.live,
    self_destruct: c.self_destruct,
    exclusive_execution: c.exclusive_execution,
    on_error: c.on_error ?? "",
    tasks: c.tasks.length
      ? c.tasks.map((t) => ({
          task_name: t.task_name ?? "",
          kind: t.kind,
          command: t.command,
          run_as: t.run_as ?? "",
          autonomous: t.autonomous,
          ignore_error: t.ignore_error,
          timeout: t.timeout,
          paramText: t.parameters.length ? JSON.stringify(t.parameters[0].value) : "",
        }))
      : [emptyTask()],
  };
}

function isValidJSON(s: string): boolean {
  try {
    JSON.parse(s);
    return true;
  } catch {
    return false;
  }
}

// Typed parameter schemas for the built-in tasks, so the builder shows real
// fields instead of raw JSON. Built-ins not listed (e.g. Copy*) fall back to a
// JSON editor; every typed form also has an "Edit as JSON" escape hatch.
type PField = { key: string; label: string; type: "text" | "password" | "number" | "textarea" | "csv" | "lines"; placeholder?: string };
type BParam =
  | { mode: "none" }
  | { mode: "scalar"; scalar: "number" | "text"; label: string; placeholder?: string }
  | { mode: "object"; fields: PField[] };

const BUILTIN_PARAMS: Record<string, BParam> = {
  NoOp: { mode: "none" },
  Shutdown: { mode: "none" },
  Sleep: { mode: "scalar", scalar: "number", label: "Seconds to sleep", placeholder: "5" },
  Log: { mode: "scalar", scalar: "text", label: "Message", placeholder: "message to log" },
  SendMail: {
    mode: "object",
    fields: [
      { key: "serverhost", label: "SMTP host", type: "text", placeholder: "smtp.example.com" },
      { key: "serverport", label: "Port", type: "number", placeholder: "587" },
      { key: "username", label: "Username", type: "text" },
      { key: "password", label: "Password", type: "password" },
      { key: "senderaddr", label: "From", type: "text", placeholder: "noreply@example.com" },
      { key: "toaddr", label: "To (comma-separated)", type: "csv", placeholder: "a@example.com, b@example.com" },
      { key: "subject", label: "Subject", type: "text" },
      { key: "msgbody", label: "Body", type: "textarea" },
    ],
  },
  Download: {
    mode: "object",
    fields: [
      { key: "fileurls", label: "File URLs (one per line)", type: "lines", placeholder: "https://example.com/file.csv" },
      { key: "destpath", label: "Destination path", type: "text", placeholder: "/tmp" },
      { key: "workersnum", label: "Parallel workers", type: "number", placeholder: "1" },
    ],
  },
};

const mono = { fontFamily: "var(--font-mono, monospace)" };

function BuiltinParamFields({ command, value, onChange }: { command: string; value: string; onChange: (s: string) => void }) {
  const def = BUILTIN_PARAMS[command];
  const [raw, setRaw] = useState(false);

  // No schema (e.g. CopyFromFile) or the user opted into raw → JSON editor.
  if (!def || raw) {
    return (
      <div className="grid" style={{ gap: 4 }}>
        <input className="input" style={mono} value={value} placeholder='JSON value, e.g. { … }' onChange={(e) => onChange(e.target.value)} />
        {value.trim() !== "" && !isValidJSON(value) && <small style={{ color: "var(--red)" }}>Not valid JSON.</small>}
        {def && (
          <button type="button" className="btn btn-sm" style={{ justifySelf: "start" }} onClick={() => setRaw(false)}>
            Use typed form
          </button>
        )}
      </div>
    );
  }
  if (def.mode === "none") return <span className="muted small">No parameters.</span>;

  let parsed: unknown;
  try {
    parsed = value.trim() ? JSON.parse(value) : undefined;
  } catch {
    /* keep parsed undefined */
  }

  if (def.mode === "scalar") {
    const cur = typeof parsed === (def.scalar === "number" ? "number" : "string") ? (parsed as number | string) : "";
    return (
      <label className="field" style={{ marginBottom: 0 }}>
        <span>{def.label}</span>
        <input
          className="input"
          type={def.scalar === "number" ? "number" : "text"}
          placeholder={def.placeholder}
          value={cur as string | number}
          onChange={(e) => {
            const v = e.target.value;
            onChange(v === "" ? "" : JSON.stringify(def.scalar === "number" ? Number(v) : v));
          }}
        />
      </label>
    );
  }

  const obj: Record<string, unknown> = parsed && typeof parsed === "object" && !Array.isArray(parsed) ? (parsed as Record<string, unknown>) : {};
  const setField = (key: string, val: unknown) => {
    const next = { ...obj };
    if (val === "" || val == null || (Array.isArray(val) && val.length === 0)) delete next[key];
    else next[key] = val;
    onChange(Object.keys(next).length ? JSON.stringify(next) : "");
  };
  return (
    <div className="grid" style={{ gap: 8 }}>
      {def.fields.map((fld) => {
        const cur = obj[fld.key];
        if (fld.type === "csv" || fld.type === "lines") {
          const disp = Array.isArray(cur) ? (cur as unknown[]).join(fld.type === "csv" ? ", " : "\n") : "";
          const split = (s: string) => s.split(fld.type === "csv" ? "," : "\n").map((x) => x.trim()).filter(Boolean);
          return (
            <label key={fld.key} className="field" style={{ marginBottom: 0 }}>
              <span>{fld.label}</span>
              {fld.type === "lines" ? (
                <textarea className="input" style={{ minHeight: 44, ...mono }} placeholder={fld.placeholder} value={disp} onChange={(e) => setField(fld.key, split(e.target.value))} />
              ) : (
                <input className="input" placeholder={fld.placeholder} value={disp} onChange={(e) => setField(fld.key, split(e.target.value))} />
              )}
            </label>
          );
        }
        if (fld.type === "textarea") {
          return (
            <label key={fld.key} className="field" style={{ marginBottom: 0 }}>
              <span>{fld.label}</span>
              <textarea className="input" style={{ minHeight: 44 }} placeholder={fld.placeholder} value={typeof cur === "string" ? cur : ""} onChange={(e) => setField(fld.key, e.target.value)} />
            </label>
          );
        }
        return (
          <label key={fld.key} className="field" style={{ marginBottom: 0 }}>
            <span>{fld.label}</span>
            <input
              className="input"
              type={fld.type === "number" ? "number" : fld.type === "password" ? "password" : "text"}
              placeholder={fld.placeholder}
              value={cur == null ? "" : String(cur)}
              onChange={(e) => {
                const v = e.target.value;
                setField(fld.key, fld.type === "number" ? (v === "" ? "" : Number(v)) : v);
              }}
            />
          </label>
        );
      })}
      <button type="button" className="btn btn-sm" style={{ justifySelf: "start" }} onClick={() => setRaw(true)}>
        Edit as JSON
      </button>
    </div>
  );
}

type CronState = { status: "idle" | "checking" | "valid" | "invalid"; kind?: string; next?: string; error?: string };

interface Props {
  instId: number;
  chainId: number | null;
  onClose: (savedId: number | null) => void;
}

export function ChainBuilder({ instId, chainId, onClose }: Props) {
  const qc = useQueryClient();
  const isEdit = chainId !== null;
  const existing = useQuery({ queryKey: ["chain", instId, chainId], queryFn: () => api.chain(instId, chainId as number), enabled: isEdit });
  const [form, setForm] = useState<FormChain | null>(isEdit ? null : defaultForm());
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [triedSave, setTriedSave] = useState(false);
  const [cron, setCron] = useState<CronState>({ status: "valid", kind: "on-demand" });

  useEffect(() => {
    if (isEdit && existing.data) setForm((f) => f ?? fromChain(existing.data));
  }, [isEdit, existing.data]);

  // Live, debounced schedule validation against the target's timetable.cron
  // domain — the same check the worker uses, so it can't disagree.
  const runAt = form?.run_at ?? "";
  useEffect(() => {
    const expr = runAt.trim();
    if (!expr) {
      setCron({ status: "valid", kind: "on-demand" });
      return;
    }
    setCron({ status: "checking" });
    const h = setTimeout(async () => {
      try {
        const r = await api.validateCron(instId, expr);
        if (r.valid) setCron({ status: "valid", kind: r.kind, next: r.next_runs?.[0] });
        else setCron({ status: "invalid", error: r.error ?? "rejected" });
      } catch (e) {
        setCron({ status: "invalid", error: (e as Error).message });
      }
    }, 450);
    return () => clearTimeout(h);
  }, [runAt, instId]);

  if (!form) return <div className="muted">Loading…</div>;
  const f = form;

  // --- runtime validation ---
  const nameValid = f.chain_name.trim() !== "";
  const maxInstStr = f.max_instances.trim();
  const maxInstValid = maxInstStr === "" || /^[1-9]\d*$/.test(maxInstStr);
  const timeoutValid = Number.isFinite(f.timeout) && f.timeout >= 0;
  const taskCmdMissing = (t: FormTask) => (t.kind === "BUILTIN" ? !BUILTINS.includes(t.command) : t.command.trim() === "");
  const taskParamInvalid = (t: FormTask) => t.paramText.trim() !== "" && !isValidJSON(t.paramText);
  const tasksValid = f.tasks.length > 0 && f.tasks.every((t) => !taskCmdMissing(t) && !taskParamInvalid(t));
  const canSave = !busy && nameValid && maxInstValid && timeoutValid && cron.status !== "invalid" && cron.status !== "checking" && tasksValid;

  const redIf = (bad: boolean) => (bad ? { borderColor: "var(--red)" } : undefined);
  const fieldErr = (msg: string) => <small style={{ color: "var(--red)", display: "block", marginTop: 3 }}>{msg}</small>;

  const set = (patch: Partial<FormChain>) => setForm({ ...f, ...patch });
  const setTask = (i: number, patch: Partial<FormTask>) => set({ tasks: f.tasks.map((t, idx) => (idx === i ? { ...t, ...patch } : t)) });
  const move = (i: number, d: number) => {
    const j = i + d;
    if (j < 0 || j >= f.tasks.length) return;
    const next = f.tasks.slice();
    [next[i], next[j]] = [next[j], next[i]];
    set({ tasks: next });
  };

  async function save() {
    setTriedSave(true);
    setErr("");
    if (!canSave) {
      setErr("Please fix the highlighted fields before saving.");
      return;
    }
    const tasks: TaskSpec[] = f.tasks.map((t) => ({
      task_name: t.task_name.trim() || null,
      kind: t.kind,
      command: t.command,
      run_as: t.run_as.trim() || null,
      database_connection: null,
      ignore_error: t.ignore_error,
      autonomous: t.autonomous,
      timeout: t.timeout,
      parameters: t.paramText.trim() ? ([{ value: JSON.parse(t.paramText) }] as ParamSpec[]) : [],
    }));
    const spec: ChainSpec = {
      chain_name: f.chain_name.trim(),
      run_at: f.run_at.trim() || null,
      max_instances: maxInstStr ? Number(maxInstStr) : null,
      timeout: f.timeout,
      live: f.live,
      self_destruct: f.self_destruct,
      exclusive_execution: f.exclusive_execution,
      client_name: f.client_name.trim() || null,
      on_error: f.on_error.trim() || null,
      tasks,
    };
    setBusy(true);
    try {
      qc.invalidateQueries({ queryKey: ["chains", instId] });
      if (isEdit) {
        await api.updateChain(instId, chainId as number, spec);
        onClose(chainId as number);
      } else {
        const r = await api.createChain(instId, spec);
        onClose(r.chain_id);
      }
    } catch (e) {
      setErr((e as Error).message);
      setBusy(false);
    }
  }

  const paramHint = (t: FormTask) =>
    t.kind === "SQL"
      ? 'JSON array of bind values, e.g. ["a", 2, true]'
      : t.kind === "PROGRAM"
        ? 'JSON array of arguments, e.g. ["--flag", "value"]'
        : 'JSON value (Sleep: 5 · Log: "msg" · SendMail: { … })';

  return (
    <div className="grid" style={{ gap: 16, maxWidth: 860 }}>
      <div className="row">
        <h1>{isEdit ? "Edit chain" : "New chain"}</h1>
        <span className="spacer" />
        <button className="btn btn-sm" disabled={busy} onClick={() => onClose(null)}>
          Cancel
        </button>
        <button className="btn btn-sm btn-primary" disabled={!canSave} title={canSave ? "" : "Fix the highlighted fields first"} onClick={save}>
          {isEdit ? "Save changes" : "Create chain"}
        </button>
      </div>
      {err && <div className="banner error">{err}</div>}

      <div className="card grid" style={{ gap: 10 }}>
        <h2>Chain settings</h2>
        <label className="field">
          <span>Name</span>
          <input className="input" style={redIf(triedSave && !nameValid)} value={f.chain_name} onChange={(e) => set({ chain_name: e.target.value })} />
          {triedSave && !nameValid && fieldErr("Name is required.")}
        </label>
        <label className="field">
          <span style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", gap: 12 }}>
            <span>Schedule (run_at) — empty means on-demand</span>
            <DocLink href={DOCS.gettingStarted}>cron &amp; schedule syntax</DocLink>
          </span>
          <input
            className="input"
            style={redIf(cron.status === "invalid")}
            placeholder="@every 5 minutes · 0 2 * * * · @reboot"
            value={f.run_at}
            onChange={(e) => set({ run_at: e.target.value })}
          />
          {cron.status === "invalid" && fieldErr("✗ Invalid schedule: " + (cron.error ?? "rejected"))}
          {cron.status === "checking" && <small style={{ color: "var(--muted)", display: "block", marginTop: 3 }}>checking…</small>}
          {cron.status === "valid" && (
            <small style={{ color: "var(--green)", display: "block", marginTop: 3 }}>
              ✓ {cron.kind}
              {cron.next ? ` · next ${new Date(cron.next).toLocaleString()}` : ""}
            </small>
          )}
        </label>
        <div className="row small" style={{ flexWrap: "wrap", gap: 6 }}>
          {["", "@every 5 minutes", "0 2 * * *", "@reboot"].map((p) => (
            <button key={p || "ondemand"} className="btn btn-sm" onClick={() => set({ run_at: p })}>
              {p === "" ? "on-demand" : p}
            </button>
          ))}
        </div>
        <div className="row" style={{ gap: 12, flexWrap: "wrap", alignItems: "flex-start" }}>
          <label className="field" style={{ marginBottom: 0 }}>
            <span>Worker (client_name)</span>
            <input className="input" style={{ width: 160 }} placeholder="any" value={f.client_name} onChange={(e) => set({ client_name: e.target.value })} />
          </label>
          <label className="field" style={{ marginBottom: 0 }}>
            <span>Max instances</span>
            <input className="input" style={{ width: 120, ...redIf(!maxInstValid) }} placeholder="∞" value={f.max_instances} onChange={(e) => set({ max_instances: e.target.value })} />
            {!maxInstValid && fieldErr("Positive integer.")}
          </label>
          <label className="field" style={{ marginBottom: 0 }}>
            <span>Timeout (ms)</span>
            <input className="input" type="number" min={0} style={{ width: 120, ...redIf(!timeoutValid) }} value={f.timeout} onChange={(e) => set({ timeout: Number(e.target.value) })} />
            {!timeoutValid && fieldErr("Must be ≥ 0.")}
          </label>
        </div>
        <div className="row small" style={{ gap: 16, flexWrap: "wrap" }}>
          <label className="row" style={{ gap: 6 }}>
            <input type="checkbox" checked={f.live} onChange={(e) => set({ live: e.target.checked })} /> live (active)
          </label>
          <label className="row" style={{ gap: 6 }}>
            <input type="checkbox" checked={f.exclusive_execution} onChange={(e) => set({ exclusive_execution: e.target.checked })} /> exclusive
          </label>
          <label className="row" style={{ gap: 6 }}>
            <input type="checkbox" checked={f.self_destruct} onChange={(e) => set({ self_destruct: e.target.checked })} /> self-destruct
          </label>
        </div>
        <label className="field" style={{ marginBottom: 0 }}>
          <span>on_error SQL (optional)</span>
          <SqlEditor value={f.on_error} onChange={(v) => set({ on_error: v })} placeholder="SQL to run if the chain fails" minHeight={120} />
        </label>
      </div>

      <div className="grid" style={{ gap: 10 }}>
        <div className="row">
          <h2>Tasks</h2>
          <span className="muted small" style={{ marginLeft: 8 }}>run top to bottom, one transaction</span>
        </div>
        {f.tasks.map((t, i) => {
          const cmdMissing = taskCmdMissing(t);
          const paramInvalid = taskParamInvalid(t);
          return (
            <div key={i} className="card grid" style={{ gap: 8 }}>
              <div className="row">
                <strong>Step {i + 1}</strong>
                <span className="spacer" />
                <button className="btn btn-sm" disabled={i === 0} onClick={() => move(i, -1)}>↑</button>
                <button className="btn btn-sm" disabled={i === f.tasks.length - 1} onClick={() => move(i, 1)}>↓</button>
                <button className="btn btn-sm btn-danger" disabled={f.tasks.length === 1} onClick={() => set({ tasks: f.tasks.filter((_, idx) => idx !== i) })}>Remove</button>
              </div>
              <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
                <div className="seg row" style={{ gap: 6 }}>
                  {KINDS.map((k) => (
                    <button key={k} className={"btn btn-sm" + (t.kind === k ? " btn-primary" : "")} onClick={() => setTask(i, { kind: k })}>
                      {k}
                    </button>
                  ))}
                </div>
                <input className="input" style={{ width: 160 }} placeholder="step name (optional)" value={t.task_name} onChange={(e) => setTask(i, { task_name: e.target.value })} />
              </div>
              {t.kind === "BUILTIN" ? (
                <>
                  <label className="field" style={{ marginBottom: 0 }}>
                    <span style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", gap: 12 }}>
                      <span>Built-in command</span>
                      <DocLink href={DOCS.builtinTasks}>built-in tasks</DocLink>
                    </span>
                    <select
                      className="input"
                      style={redIf(triedSave && cmdMissing)}
                      value={BUILTINS.includes(t.command) ? t.command : ""}
                      onChange={(e) => setTask(i, { command: e.target.value, paramText: "" })}
                    >
                      <option value="">choose…</option>
                      {BUILTINS.map((b) => (
                        <option key={b} value={b}>{b}</option>
                      ))}
                    </select>
                    {triedSave && cmdMissing && fieldErr("Choose a built-in command.")}
                  </label>
                  {t.command && (
                    <div>
                      <div className="muted small" style={{ marginBottom: 4 }}>Parameters</div>
                      <BuiltinParamFields command={t.command} value={t.paramText} onChange={(s) => setTask(i, { paramText: s })} />
                    </div>
                  )}
                </>
              ) : (
                <>
                  <label className="field" style={{ marginBottom: 0 }}>
                    <span>{t.kind === "SQL" ? "SQL command" : "Program / path"}</span>
                    {t.kind === "SQL" ? (
                      <SqlEditor value={t.command} onChange={(v) => setTask(i, { command: v })} placeholder="SELECT …" minHeight={200} invalid={triedSave && cmdMissing} />
                    ) : (
                      <textarea className="input" style={{ minHeight: 56, ...mono, ...redIf(triedSave && cmdMissing) }} value={t.command} onChange={(e) => setTask(i, { command: e.target.value })} />
                    )}
                    {triedSave && cmdMissing && fieldErr("Command is required.")}
                  </label>
                  <label className="field" style={{ marginBottom: 0 }}>
                    <span>Parameter (optional) — {paramHint(t)}</span>
                    <input className="input" style={{ ...mono, ...redIf(paramInvalid) }} value={t.paramText} onChange={(e) => setTask(i, { paramText: e.target.value })} />
                    {paramInvalid && fieldErr("Not valid JSON.")}
                  </label>
                </>
              )}
              <div className="row small" style={{ gap: 16, flexWrap: "wrap" }}>
                <label className="row" style={{ gap: 6 }}>
                  <input type="checkbox" checked={t.ignore_error} onChange={(e) => setTask(i, { ignore_error: e.target.checked })} /> ignore_error
                </label>
                <label className="row" style={{ gap: 6 }}>
                  <input type="checkbox" checked={t.autonomous} onChange={(e) => setTask(i, { autonomous: e.target.checked })} /> autonomous
                </label>
                <input className="input" style={{ width: 120 }} placeholder="run_as" value={t.run_as} onChange={(e) => setTask(i, { run_as: e.target.value })} />
              </div>
            </div>
          );
        })}
        <div>
          <button className="btn btn-sm" onClick={() => set({ tasks: [...f.tasks, emptyTask()] })}>+ Add task</button>
        </div>
      </div>
    </div>
  );
}
