import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "../api";
import { kindColor } from "../lib/pipeline";
import type { ChainRun, Task } from "../types";

const isFail = (rc: number | null) => rc != null && rc !== 0;

function runStatus(run: ChainRun): "ok" | "failed" | "running" {
  if (run.tasks.some((t) => t.finished === null)) return "running";
  if (run.tasks.some((t) => isFail(t.return_code) && !t.ignore_error)) return "failed";
  return "ok";
}

interface Stat {
  ran: number;
  ok: number;
  fail: number;
  failIgnored: number;
  continued: number; // proceeded to the next step (ok + ignored failures)
  diverted: number; // failed and stopped the chain
}

interface Props {
  instId: number;
  chainId: number;
  tasks: Task[];
  onError: string | null;
}

export function RunHistory({ instId, chainId, tasks, onError }: Props) {
  const [range, setRange] = useState("7d");
  const [selTxid, setSelTxid] = useState<number | null>(null);

  const q = useQuery({
    queryKey: ["chain-runs", instId, chainId, range],
    queryFn: () => api.chainRuns(instId, chainId, range, 60),
    refetchInterval: 8000,
  });
  const runs = q.data?.runs ?? [];
  const total = runs.length;

  const stats = useMemo<Stat[]>(
    () =>
      tasks.map((tk) => {
        let ran = 0,
          ok = 0,
          fail = 0,
          failIgnored = 0;
        for (const run of runs) {
          const ex = run.tasks.find((rt) => rt.task_id === tk.task_id);
          if (!ex) continue;
          ran++;
          if (isFail(ex.return_code)) {
            fail++;
            if (ex.ignore_error || tk.ignore_error) failIgnored++;
          } else ok++;
        }
        return { ran, ok, fail, failIgnored, continued: ok + failIgnored, diverted: fail - failIgnored };
      }),
    [runs, tasks],
  );

  const successes = runs.filter((r) => runStatus(r) === "ok").length;
  const failures = runs.filter((r) => runStatus(r) === "failed").length;

  const sel = selTxid != null ? runs.find((r) => r.txid === selTxid) ?? null : null;
  const selExec = new Set<number>();
  let selFailIdx = -1;
  if (sel) {
    sel.tasks.forEach((rt) => rt.task_id != null && selExec.add(rt.task_id));
    for (let i = 0; i < tasks.length; i++) {
      const ex = sel.tasks.find((rt) => rt.task_id === tasks[i].task_id);
      if (ex && isFail(ex.return_code) && !ex.ignore_error) {
        selFailIdx = i;
        break;
      }
    }
  }
  const tookSuccess = (i: number) => (sel ? (selFailIdx === -1 ? selExec.has(tasks[i].task_id) : i < selFailIdx) : false);
  const tookFail = (i: number) => (sel ? selFailIdx === i : false);

  // ---- SVG geometry ----
  const N = tasks.length;
  const nodeX = 26,
    nodeW = 300,
    nodeH = 62,
    rowH = 108,
    topY = 46;
  const spineX = nodeX + nodeW / 2;
  const sinkX = 452,
    sinkW = 170;
  const svgW = 640;
  const svgH = topY + N * rowH + 70;
  const ny = (i: number) => topY + i * rowH;
  const cy = (i: number) => ny(i) + nodeH / 2;
  const sw = (n: number) => (n <= 0 || total === 0 ? 0 : Math.max(2.5, Math.min(16, (n / total) * 16)));
  const lastContinued = N > 0 ? stats[N - 1].continued : total;
  const anyDiverted = stats.some((s) => s.diverted > 0);

  return (
    <div className="card grid" style={{ gap: 14 }}>
      <div className="row" style={{ alignItems: "center", flexWrap: "wrap", gap: 10 }}>
        <h2 style={{ margin: 0 }}>Run history</h2>
        <span className="muted small">
          {total} runs · <span style={{ color: "var(--green)" }}>✓ {successes}</span> · <span style={{ color: "var(--red)" }}>✗ {failures}</span>
        </span>
        <span className="spacer" />
        <select className="input" style={{ width: "auto" }} value={range} onChange={(e) => { setRange(e.target.value); setSelTxid(null); }}>
          <option value="24h">24h</option>
          <option value="7d">7d</option>
          <option value="30d">30d</option>
        </select>
      </div>

      {total === 0 ? (
        <div className="muted small">No runs in this window.</div>
      ) : (
        <>
          <div>
            <div className="muted small" style={{ marginBottom: 5 }}>Recent runs (oldest → newest) — click one to trace its path</div>
            <div style={{ display: "flex", gap: 3, flexWrap: "wrap" }}>
              {[...runs].reverse().map((run) => {
                const st = runStatus(run);
                const c = st === "ok" ? "var(--green)" : st === "failed" ? "var(--red)" : "var(--amber)";
                const on = sel?.txid === run.txid;
                return (
                  <button
                    key={run.txid}
                    title={`${new Date(run.started).toLocaleString()} · ${st}`}
                    onClick={() => setSelTxid(on ? null : run.txid)}
                    style={{ width: 15, height: 26, borderRadius: 3, background: c, border: on ? "2px solid var(--text)" : "1px solid transparent", opacity: on || !sel ? 1 : 0.4, cursor: "pointer", padding: 0 }}
                  />
                );
              })}
            </div>
          </div>

          <div style={{ display: "flex", gap: 16, flexWrap: "wrap", alignItems: "flex-start" }}>
            <svg viewBox={`0 0 ${svgW} ${svgH}`} style={{ width: "100%", maxWidth: svgW, height: "auto" }}>
              {anyDiverted && (
                <>
                  <rect x={sinkX} y={topY - 10} width={sinkW} height={N * rowH + 6} rx={10} fill="var(--red-bg)" opacity={0.55} />
                  <text x={sinkX + sinkW / 2} y={topY + 8} textAnchor="middle" fontSize="11" fontWeight="600" fill="var(--red)">
                    {onError ? "on_error / stop" : "stopped"}
                  </text>
                </>
              )}

              <text x={spineX} y={18} textAnchor="middle" fontSize="11" fill="var(--muted)">▼ {total} runs enter</text>
              <line x1={spineX} y1={24} x2={spineX} y2={ny(0)} stroke="var(--green)" strokeWidth={sw(total)} opacity={sel ? 0.2 : 0.65} strokeLinecap="round" />

              {tasks.map((tk, i) => {
                const s = stats[i];
                const okPct = s.ran ? s.ok / s.ran : 0;
                const dim = !!sel && tk.task_id != null && !selExec.has(tk.task_id);
                const onPath = !!sel && tk.task_id != null && selExec.has(tk.task_id);
                const y1 = ny(i) + nodeH;
                const y2 = i < N - 1 ? ny(i + 1) : ny(i) + nodeH + 26;
                const succHL = tookSuccess(i);
                const failHL = tookFail(i);
                return (
                  <g key={tk.task_id ?? i} opacity={dim ? 0.4 : 1}>
                    {/* success edge from this node downward */}
                    {(s.continued > 0 || succHL) && (
                      <>
                        <line x1={spineX} y1={y1} x2={spineX} y2={y2} stroke="var(--green)" strokeLinecap="round" strokeWidth={succHL ? 3.5 : sw(s.continued)} opacity={sel ? (succHL ? 1 : 0.18) : 0.65} />
                        <text x={spineX + 9} y={(y1 + y2) / 2 + 3} fontSize="10" fill="var(--green)" opacity={sel && !succHL ? 0.4 : 1}>✓ {s.continued}</text>
                      </>
                    )}
                    {/* failure edge to the stop lane */}
                    {s.diverted > 0 && (
                      <>
                        <path d={`M ${nodeX + nodeW} ${cy(i)} C ${sinkX - 36} ${cy(i)}, ${sinkX - 36} ${cy(i)}, ${sinkX} ${cy(i)}`} fill="none" stroke="var(--red)" strokeLinecap="round" strokeWidth={failHL ? 3.5 : sw(s.diverted)} opacity={sel ? (failHL ? 1 : 0.18) : 0.8} />
                        <text x={nodeX + nodeW + 10} y={cy(i) - 5} fontSize="10" fill="var(--red)" opacity={sel && !failHL ? 0.4 : 1}>✗ {s.diverted}</text>
                      </>
                    )}
                    {/* node */}
                    <rect x={nodeX} y={ny(i)} width={nodeW} height={nodeH} rx={8} fill="var(--surface)" stroke={onPath ? "var(--accent)" : "var(--border-strong)"} strokeWidth={onPath ? 2 : 1} />
                    <rect x={nodeX} y={ny(i)} width={4} height={nodeH} rx={2} fill={kindColor(tk.kind)} />
                    <text x={nodeX + 16} y={ny(i) + 22} fontSize="13" fontWeight="600" fill="var(--text)">{(tk.task_name || `step ${i + 1}`).slice(0, 30)}</text>
                    <text x={nodeX + nodeW - 12} y={ny(i) + 22} textAnchor="end" fontSize="10" fill="var(--muted)">{tk.kind}</text>
                    <text x={nodeX + 16} y={ny(i) + 40} fontSize="11" fill="var(--muted)">
                      ran {s.ran} · <tspan fill="var(--green)">✓ {s.ok}</tspan>
                      {s.fail > 0 ? <tspan fill="var(--red)">{"   ✗ " + s.fail}</tspan> : null}
                      {s.failIgnored > 0 ? <tspan fill="var(--amber)">{"  (" + s.failIgnored + " ignored)"}</tspan> : null}
                    </text>
                    <rect x={nodeX + 16} y={ny(i) + 47} width={nodeW - 32} height={6} rx={3} fill="var(--red)" opacity={0.45} />
                    <rect x={nodeX + 16} y={ny(i) + 47} width={(nodeW - 32) * okPct} height={6} rx={3} fill="var(--green)" />
                  </g>
                );
              })}

              <rect x={spineX - 74} y={ny(N - 1) + nodeH + 26} width={148} height={26} rx={13} fill="var(--green-bg)" />
              <text x={spineX} y={ny(N - 1) + nodeH + 43} textAnchor="middle" fontSize="11" fontWeight="600" fill="var(--green)">✓ {lastContinued} completed</text>
            </svg>

            {sel && (
              <div className="card" style={{ minWidth: 220, flex: 1, background: "var(--surface-2)", padding: 12 }}>
                <div className="row" style={{ marginBottom: 6 }}>
                  <strong className="small">Run · {new Date(sel.started).toLocaleString()}</strong>
                  <span className="spacer" />
                  <button className="btn btn-sm" onClick={() => setSelTxid(null)}>Clear</button>
                </div>
                {sel.tasks.map((rt, i) => {
                  const failed = isFail(rt.return_code) && !rt.ignore_error;
                  const ignored = isFail(rt.return_code) && rt.ignore_error;
                  return (
                    <div key={i} className="row small" style={{ gap: 8, padding: "3px 0", borderBottom: "1px solid var(--border)" }}>
                      <span className={"pill " + (rt.finished === null ? "warn" : failed ? "fail" : ignored ? "warn" : "ok")}>
                        {rt.finished === null ? "running" : failed ? "rc " + rt.return_code : ignored ? "ignored" : "ok"}
                      </span>
                      <span>{rt.task_name ?? "—"}</span>
                      <span className="spacer" />
                      <span className="muted">{rt.duration_ms != null ? Math.round(rt.duration_ms) + " ms" : ""}</span>
                    </div>
                  );
                })}
                {selFailIdx >= 0 && <div className="small" style={{ color: "var(--red)", marginTop: 6 }}>Stopped at “{tasks[selFailIdx].task_name ?? "step " + (selFailIdx + 1)}”.</div>}
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
}
