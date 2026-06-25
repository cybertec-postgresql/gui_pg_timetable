import { useState, useEffect } from "react";
import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { api } from "../api";
import type { Run } from "../types";

const ellipsis = { maxWidth: 460, whiteSpace: "nowrap" as const, overflow: "hidden", textOverflow: "ellipsis" };
const ctrl = { height: 30, padding: "2px 8px" };

function StatusPill({ r }: { r: Run }) {
  if (r.finished === null) return <span className="pill warn">running</span>;
  if (r.return_code === 0 || r.return_code === null) return <span className="pill ok">ok</span>;
  return <span className="pill fail">rc {r.return_code}</span>;
}

export function Live({ instId }: { instId: number }) {
  const q = useQuery({ queryKey: ["live", instId], queryFn: () => api.live(instId), refetchInterval: 5000 });
  const [selected, setSelected] = useState<string | null>(null);
  const live = q.data;

  // Filters for the selected worker's recent executions — a busy worker can
  // have millions of rows, so we always cap (limit) and let the user narrow.
  const [wStatus, setWStatus] = useState("");
  const [wRange, setWRange] = useState("24h");
  const [wLimit, setWLimit] = useState(50);
  const [wTextInput, setWTextInput] = useState("");
  const [wText, setWText] = useState("");
  useEffect(() => {
    const id = setTimeout(() => setWText(wTextInput.trim()), 300);
    return () => clearTimeout(id);
  }, [wTextInput]);

  // Group sessions by worker — one worker process holds several session slots
  // (same pid, different start times), so collapse them into one row.
  const byName = new Map<string, { name: string; pids: Set<number>; count: number; oldest: string }>();
  for (const s of live?.sessions ?? []) {
    const w = byName.get(s.client_name) ?? { name: s.client_name, pids: new Set<number>(), count: 0, oldest: s.started_at };
    w.pids.add(s.client_pid);
    w.count++;
    if (new Date(s.started_at) < new Date(w.oldest)) w.oldest = s.started_at;
    byName.set(s.client_name, w);
  }
  const workers = [...byName.values()];
  const runningFor = (name: string) => (live?.active_chains ?? []).filter((a) => a.client_name === name);

  const wruns = useQuery({
    queryKey: ["worker-runs", instId, selected, wStatus, wRange, wText, wLimit],
    queryFn: () => {
      const p = new URLSearchParams({ client: selected as string, range: wRange, limit: String(wLimit) });
      if (wStatus) p.set("status", wStatus);
      if (wText) p.set("q", wText);
      return api.runs(instId, p.toString());
    },
    enabled: !!selected,
    refetchInterval: 5000,
    placeholderData: keepPreviousData,
  });
  const wlogs = useQuery({
    queryKey: ["worker-logs", instId, selected, wRange],
    queryFn: () => api.logs(instId, `client=${encodeURIComponent(selected as string)}&range=${wRange}&limit=20`),
    enabled: !!selected,
    refetchInterval: 5000,
    placeholderData: keepPreviousData,
  });

  const runRows = wruns.data ?? [];

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid" style={{ gap: 16, gridTemplateColumns: "1fr 1fr" }}>
        <div className="card">
          <h2>Workers</h2>
          {workers.length > 0 ? (
            workers.map((w) => {
              const running = runningFor(w.name).length;
              return (
                <div
                  key={w.name}
                  className="row clickable"
                  style={{ padding: "8px 0", borderBottom: "1px solid var(--border)", cursor: "pointer", background: selected === w.name ? "var(--accent-bg)" : undefined }}
                  onClick={() => setSelected(selected === w.name ? null : w.name)}
                >
                  <span className="dot" style={{ background: "var(--green)" }} />
                  <strong>{w.name}</strong>
                  {running > 0 && (
                    <span className="pill live" style={{ marginLeft: 8 }}>
                      running {running}
                    </span>
                  )}
                  <span className="spacer" />
                  <span className="muted small">
                    {w.count} session{w.count > 1 ? "s" : ""} · pid {[...w.pids].join(", ")} · since {new Date(w.oldest).toLocaleTimeString()}
                  </span>
                </div>
              );
            })
          ) : (
            <div className="muted small">No active workers.</div>
          )}
        </div>
        <div className="card">
          <h2>Running chains</h2>
          {live && live.active_chains.length > 0 ? (
            live.active_chains.map((a, i) => (
              <div
                key={i}
                className="row clickable"
                style={{ padding: "6px 0", borderBottom: "1px solid var(--border)", cursor: "pointer" }}
                onClick={() => setSelected(a.client_name)}
              >
                <strong>{a.chain_name ?? "#" + a.chain_id}</strong>
                <span className="spacer" />
                <span className="muted small">
                  {a.client_name} · {new Date(a.started_at).toLocaleTimeString()}
                </span>
              </div>
            ))
          ) : (
            <div className="muted small">Nothing running right now.</div>
          )}
        </div>
      </div>

      {selected && (
        <div className="card grid" style={{ gap: 14 }}>
          <div className="row">
            <h2 style={{ margin: 0 }}>{selected} · what it's doing</h2>
            <span className="spacer" />
            <button className="btn btn-sm" onClick={() => setSelected(null)}>
              Close
            </button>
          </div>

          <div>
            <div className="muted small" style={{ marginBottom: 4 }}>Running now</div>
            {runningFor(selected).length > 0 ? (
              runningFor(selected).map((a, i) => (
                <div key={i} className="row small" style={{ gap: 8, padding: "2px 0" }}>
                  <span className="pill live">running</span>
                  <strong>{a.chain_name ?? "#" + a.chain_id}</strong>
                  <span className="muted">since {new Date(a.started_at).toLocaleTimeString()}</span>
                </div>
              ))
            ) : (
              <span className="muted small">Idle — nothing running on this worker.</span>
            )}
          </div>

          <div>
            <div className="row" style={{ alignItems: "center", gap: 8, marginBottom: 6, flexWrap: "wrap" }}>
              <span className="muted small">Recent executions</span>
              <span className="muted small">
                · {runRows.length}
                {runRows.length === wLimit ? " (capped — filter to narrow)" : ""}
              </span>
              <span className="spacer" />
              <input
                className="input"
                style={{ ...ctrl, width: 180 }}
                placeholder="command / output…"
                value={wTextInput}
                onChange={(e) => setWTextInput(e.target.value)}
              />
              <select className="input" style={{ ...ctrl, width: 130 }} value={wStatus} onChange={(e) => setWStatus(e.target.value)}>
                <option value="">any status</option>
                <option value="ok">ok</option>
                <option value="failed">failed</option>
                <option value="running">running</option>
              </select>
              <select className="input" style={{ ...ctrl, width: 90 }} value={wRange} onChange={(e) => setWRange(e.target.value)}>
                <option value="24h">24h</option>
                <option value="7d">7d</option>
                <option value="30d">30d</option>
              </select>
              <select className="input" style={{ ...ctrl, width: 80 }} value={wLimit} onChange={(e) => setWLimit(Number(e.target.value))} title="Max rows">
                <option value={25}>25</option>
                <option value={50}>50</option>
                <option value={100}>100</option>
                <option value={200}>200</option>
              </select>
            </div>
            <table className="tbl">
              <thead>
                <tr>
                  <th>Time</th>
                  <th>Chain</th>
                  <th>Step</th>
                  <th>Status</th>
                  <th>Command</th>
                </tr>
              </thead>
              <tbody>
                {runRows.map((r, i) => (
                  <tr key={i}>
                    <td className="small">{new Date(r.last_run).toLocaleString()}</td>
                    <td>{r.chain_name ?? "#" + (r.chain_id ?? "?")}</td>
                    <td className="muted small">{r.task_name ?? "—"}</td>
                    <td>
                      <StatusPill r={r} />
                    </td>
                    <td className="mono muted" style={ellipsis}>
                      {r.command}
                    </td>
                  </tr>
                ))}
                {wruns.data && runRows.length === 0 && (
                  <tr>
                    <td colSpan={5} className="muted" style={{ padding: 12 }}>
                      No executions match these filters.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <div>
            <div className="muted small" style={{ marginBottom: 4 }}>Recent worker logs</div>
            {(wlogs.data ?? []).length > 0 ? (
              (wlogs.data ?? []).map((l, i) => (
                <div key={i} className="row small" style={{ gap: 8, padding: "2px 0" }}>
                  <span className="muted">{new Date(l.ts).toLocaleTimeString()}</span>
                  <span className={"pill " + (l.log_level === "ERROR" || l.log_level === "PANIC" ? "fail" : "dim")}>{l.log_level}</span>
                  <span className="mono muted" style={ellipsis}>{l.message}</span>
                </div>
              ))
            ) : (
              <span className="muted small">No recent logs.</span>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
