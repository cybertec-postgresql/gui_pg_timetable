import { useState, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../api";
import { useI18n } from "../i18n";
import type { AuditRow, LogEntry, Run, SavedSearch } from "../types";

type Source = "exec" | "logs" | "audit";

const ellipsis = { maxWidth: 380, whiteSpace: "nowrap" as const, overflow: "hidden", textOverflow: "ellipsis" };

function csvEscape(v: string) {
  return `"${(v ?? "").replace(/"/g, '""')}"`;
}
function downloadCsv(name: string, headers: string[], rows: string[][]) {
  const csv = [headers, ...rows].map((r) => r.map(csvEscape).join(",")).join("\n");
  const url = URL.createObjectURL(new Blob([csv], { type: "text/csv" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  URL.revokeObjectURL(url);
}

function ResultTable({ head, empty, children }: { head: string[]; empty: boolean; children: ReactNode }) {
  const { t } = useI18n();
  return (
    <div className="card" style={{ padding: 0 }}>
      <table className="tbl">
        <thead>
          <tr>{head.map((h) => <th key={h}>{h}</th>)}</tr>
        </thead>
        <tbody>
          {children}
          {empty && (
            <tr>
              <td colSpan={head.length} className="muted" style={{ padding: 16 }}>
                {t("noResults")}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}

export function Search({ instId }: { instId: number }) {
  const { t } = useI18n();
  const [source, setSource] = useState<Source>("exec");
  const [range, setRange] = useState("7d");
  const [text, setText] = useState("");
  const [committed, setCommitted] = useState("");
  const [status, setStatus] = useState("");
  const [level, setLevel] = useState("");
  const [allInst, setAllInst] = useState(false);
  const qc = useQueryClient();
  const saved = useQuery({ queryKey: ["saved-searches"], queryFn: api.savedSearches });

  const q = useQuery<{ results: Run[] | LogEntry[] | AuditRow[]; skipped: string[] }>({
    queryKey: ["search", source, instId, range, committed, status, level, allInst],
    queryFn: async () => {
      const p = new URLSearchParams({ range, limit: "200" });
      if (committed) p.set("q", committed);
      if (source === "exec" && status) p.set("status", status);
      if (source === "logs" && level) p.set("level", level);
      if (allInst && source !== "audit") {
        return source === "exec" ? api.searchExecutions(p.toString()) : api.searchLogs(p.toString());
      }
      const got =
        source === "exec"
          ? await api.runs(instId, p.toString())
          : source === "logs"
            ? await api.logs(instId, p.toString())
            : await api.audit(instId, p.toString());
      return { results: got, skipped: [] as string[] };
    },
  });

  const rows = q.data?.results ?? [];
  const skipped = q.data?.skipped ?? [];

  const submit = () => setCommitted(text);

  async function saveCurrent() {
    const name = window.prompt("Name this search:");
    if (!name) return;
    await api.createSavedSearch(name, { source, range, text, status, level });
    qc.invalidateQueries({ queryKey: ["saved-searches"] });
  }
  function loadSearch(ss: SavedSearch) {
    const p = ss.query || {};
    if (p.source) setSource(p.source as Source);
    setRange(p.range || "7d");
    setText(p.text || "");
    setStatus(p.status || "");
    setLevel(p.level || "");
    setCommitted(p.text || "");
  }
  async function deleteSearch(id: number) {
    await api.deleteSavedSearch(id);
    qc.invalidateQueries({ queryKey: ["saved-searches"] });
  }

  function exportCurrent() {
    const inst = allInst ? ["installation"] : [];
    if (source === "exec") {
      const data = rows as Run[];
      downloadCsv("executions.csv", [...inst, "time", "status", "kind", "client", "command"],
        data.map((r) => [...(allInst ? [r.installation_name ?? ""] : []), r.last_run, r.finished === null ? "running" : String(r.return_code ?? ""), r.kind ?? "", r.client_name, r.command ?? ""]));
    } else if (source === "logs") {
      const data = rows as LogEntry[];
      downloadCsv("worker_logs.csv", [...inst, "ts", "level", "client", "message"],
        data.map((r) => [...(allInst ? [r.installation_name ?? ""] : []), r.ts, r.log_level, r.client_name ?? "", r.message ?? ""]));
    } else {
      const data = rows as AuditRow[];
      downloadCsv("gui_audit.csv", ["ts", "user", "action", "target", "summary"],
        data.map((r) => [r.ts, r.user_email ?? "", r.action, [r.target_kind, r.target_id].filter(Boolean).join(" "), r.summary ?? ""]));
    }
  }

  const seg = (v: Source, label: string) => (
    <button className={"btn btn-sm" + (source === v ? " btn-primary" : "")} onClick={() => setSource(v)}>
      {label}
    </button>
  );

  const empty = rows.length === 0;

  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
        <div className="seg row" style={{ gap: 6 }}>
          {seg("exec", t("executions"))}
          {seg("logs", t("workerLogs"))}
          {seg("audit", t("guiAudit"))}
        </div>
        {source !== "audit" && (
          <label className="row small" style={{ gap: 6, alignItems: "center" }} title="Search every installation at once">
            <input type="checkbox" checked={allInst} onChange={(e) => setAllInst(e.target.checked)} /> {t("allInstallations")}
          </label>
        )}
        <span className="spacer" />
        <button className="btn btn-sm" onClick={saveCurrent}>
          {t("saveSearch")}
        </button>
        <button className="btn btn-sm" onClick={exportCurrent} disabled={empty}>
          {t("exportCsv")}
        </button>
      </div>

      {(saved.data?.length ?? 0) > 0 && (
        <div className="row" style={{ gap: 6, flexWrap: "wrap", alignItems: "center" }}>
          <span className="muted small">{t("savedLabel")}</span>
          {saved.data!.map((ss) => (
            <span key={ss.id} className="pill" style={{ gap: 8 }}>
              <span style={{ cursor: "pointer" }} onClick={() => loadSearch(ss)}>
                {ss.name}
              </span>
              <span style={{ cursor: "pointer", opacity: 0.6 }} title="Delete" onClick={() => deleteSearch(ss.id)}>
                ×
              </span>
            </span>
          ))}
        </div>
      )}

      <div className="card row" style={{ gap: 8, flexWrap: "wrap", alignItems: "flex-end" }}>
        <label className="field" style={{ marginBottom: 0, flex: 1, minWidth: 220 }}>
          <span>{t("textLabel")}</span>
          <input
            className="input"
            value={text}
            placeholder={source === "audit" ? "action / summary / user…" : "command / output / message…"}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") submit();
            }}
          />
        </label>
        <label className="field" style={{ marginBottom: 0 }}>
          <span>{t("range")}</span>
          <select className="input" value={range} onChange={(e) => setRange(e.target.value)}>
            <option value="24h">24h</option>
            <option value="7d">7d</option>
            <option value="30d">30d</option>
          </select>
        </label>
        {source === "exec" && (
          <label className="field" style={{ marginBottom: 0 }}>
            <span>{t("status")}</span>
            <select className="input" value={status} onChange={(e) => setStatus(e.target.value)}>
              <option value="">any</option>
              <option value="ok">ok</option>
              <option value="failed">failed</option>
              <option value="running">running</option>
            </select>
          </label>
        )}
        {source === "logs" && (
          <label className="field" style={{ marginBottom: 0 }}>
            <span>{t("level")}</span>
            <select className="input" value={level} onChange={(e) => setLevel(e.target.value)}>
              <option value="">any</option>
              <option>ERROR</option>
              <option>PANIC</option>
              <option>INFO</option>
              <option>NOTICE</option>
              <option>DEBUG</option>
              <option>USER</option>
            </select>
          </label>
        )}
        <button className="btn btn-sm btn-primary" onClick={submit}>
          Search
        </button>
      </div>

      {skipped.length > 0 && (
        <div className="banner" style={{ background: "var(--amber-bg)", color: "var(--amber)" }}>
          Skipped (unreachable): {skipped.join(", ")}
        </div>
      )}

      {q.isLoading ? (
        <div className="muted">{t("searching")}</div>
      ) : q.error ? (
        <div className="banner error">{(q.error as Error).message}</div>
      ) : source === "exec" ? (
        <ResultTable head={[...(allInst ? [t("installations")] : []), t("time"), t("status"), t("kind"), t("worker"), t("command")]} empty={empty}>
          {(rows as Run[]).map((r, i) => (
            <tr key={i}>
              {allInst && <td className="small">{r.installation_name}</td>}
              <td className="small">{new Date(r.last_run).toLocaleString()}</td>
              <td>
                {r.finished === null ? (
                  <span className="pill warn">running</span>
                ) : r.return_code === 0 || r.return_code === null ? (
                  <span className="pill ok">ok</span>
                ) : (
                  <span className="pill fail">rc {r.return_code}</span>
                )}
              </td>
              <td>{r.kind}</td>
              <td className="muted small">{r.client_name}</td>
              <td className="mono muted" style={ellipsis}>{r.command}</td>
            </tr>
          ))}
        </ResultTable>
      ) : source === "logs" ? (
        <ResultTable head={[...(allInst ? [t("installations")] : []), t("time"), t("level"), t("worker"), t("message")]} empty={empty}>
          {(rows as LogEntry[]).map((r, i) => (
            <tr key={i}>
              {allInst && <td className="small">{r.installation_name}</td>}
              <td className="small">{new Date(r.ts).toLocaleString()}</td>
              <td>{r.log_level}</td>
              <td className="muted small">{r.client_name ?? ""}</td>
              <td className="mono muted" style={ellipsis}>{r.message}</td>
            </tr>
          ))}
        </ResultTable>
      ) : (
        <ResultTable head={[t("time"), t("user"), t("action"), t("target"), t("summaryLabel")]} empty={empty}>
          {(rows as AuditRow[]).map((r) => (
            <tr key={r.id}>
              <td className="small">{new Date(r.ts).toLocaleString()}</td>
              <td className="muted small">{r.user_email}</td>
              <td>{r.action}</td>
              <td className="muted small">{[r.target_kind, r.target_id].filter(Boolean).join(" ")}</td>
              <td className="muted">{r.summary}</td>
            </tr>
          ))}
        </ResultTable>
      )}
    </div>
  );
}
