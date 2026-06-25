import { useState, Fragment, type ReactNode } from "react";
import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { api } from "../api";
import { useI18n } from "../i18n";
import type { Run } from "../types";

function RunStatus({ r }: { r: Run }) {
  if (r.finished === null) return <span className="pill warn">running</span>;
  if (r.return_code === 0 || r.return_code === null) return <span className="pill ok">ok</span>;
  return <span className="pill fail">rc {r.return_code}</span>;
}

const ellipsis = { maxWidth: 300, whiteSpace: "nowrap" as const, overflow: "hidden", textOverflow: "ellipsis" };

const isFailed = (r: Run) => r.finished !== null && r.return_code !== null && r.return_code !== 0;
const runKey = (r: Run) => `${r.chain_id ?? ""}:${r.task_id ?? ""}:${r.txid}`;

// Minimal, XSS-safe Markdown → React (no innerHTML): bold, inline code, headings, bullet lists.
function inlineMd(text: string, base: string): ReactNode[] {
  const out: ReactNode[] = [];
  const re = /(\*\*[^*]+\*\*|`[^`]+`)/g;
  let last = 0;
  let m: RegExpExecArray | null;
  let i = 0;
  while ((m = re.exec(text)) !== null) {
    if (m.index > last) out.push(text.slice(last, m.index));
    const tok = m[0];
    if (tok.startsWith("**")) out.push(<strong key={base + i}>{tok.slice(2, -2)}</strong>);
    else out.push(<code key={base + i}>{tok.slice(1, -1)}</code>);
    last = m.index + tok.length;
    i++;
  }
  if (last < text.length) out.push(text.slice(last));
  return out;
}

function Markdown({ text }: { text: string }) {
  const blocks: ReactNode[] = [];
  let bullets: string[] = [];
  let code: string[] | null = null; // non-null while inside a ``` fence
  const flushBullets = () => {
    if (bullets.length) {
      const at = blocks.length;
      blocks.push(
        <ul key={"ul" + at} style={{ margin: "4px 0", paddingLeft: 18 }}>
          {bullets.map((li, j) => (
            <li key={j} style={{ margin: "2px 0" }}>{inlineMd(li, `u${at}-${j}-`)}</li>
          ))}
        </ul>,
      );
      bullets = [];
    }
  };
  const pushCode = (lines: string[]) => {
    const at = blocks.length;
    blocks.push(
      <pre key={"c" + at} style={{ margin: "6px 0", padding: "8px 10px", background: "var(--border)", borderRadius: 6, overflowX: "auto", fontSize: 12 }}>
        <code>{lines.join("\n")}</code>
      </pre>,
    );
  };
  for (const raw of text.split("\n")) {
    if (raw.trim().startsWith("```")) {
      if (code !== null) { pushCode(code); code = null; }
      else { flushBullets(); code = []; }
      continue;
    }
    if (code !== null) { code.push(raw); continue; }
    const t = raw.trim();
    if (/^[-*]\s+/.test(t)) { bullets.push(t.replace(/^[-*]\s+/, "")); continue; }
    flushBullets();
    if (!t) continue;
    const at = blocks.length;
    if (/^#{1,6}\s+/.test(t)) {
      blocks.push(<p key={at} style={{ fontWeight: 600, margin: "8px 0 2px" }}>{inlineMd(t.replace(/^#{1,6}\s+/, ""), `h${at}-`)}</p>);
    } else {
      blocks.push(<p key={at} style={{ margin: "4px 0" }}>{inlineMd(t, `p${at}-`)}</p>);
    }
  }
  flushBullets();
  if (code !== null && code.length) pushCode(code); // unterminated fence
  return <div style={{ fontSize: 13, lineHeight: 1.5 }}>{blocks}</div>;
}

type ExplainState = { loading: boolean; text?: string; error?: string; model?: string };

export function Runs({ instId, aiEnabled }: { instId: number; aiEnabled: boolean }) {
  const { t } = useI18n();
  const [range, setRange] = useState("24h");
  const [status, setStatus] = useState("");
  const [limit, setLimit] = useState(100);
  const [offset, setOffset] = useState(0);
  const [chainInput, setChainInput] = useState("");
  const [chain, setChain] = useState("");
  const [textInput, setTextInput] = useState("");
  const [text, setText] = useState("");
  const [explain, setExplain] = useState<Record<string, ExplainState>>({});

  const q = useQuery({
    queryKey: ["runs", instId, range, status, chain, text, limit, offset],
    queryFn: () => {
      const p = new URLSearchParams({ range, limit: String(limit), offset: String(offset) });
      if (status) p.set("status", status);
      if (chain) p.set("chain_name", chain);
      if (text) p.set("q", text);
      return api.runs(instId, p.toString());
    },
    placeholderData: keepPreviousData,
    refetchInterval: offset === 0 ? 15000 : false,
  });

  const runs = q.data ?? [];
  const applyFilters = () => {
    setChain(chainInput);
    setText(textInput);
    setOffset(0);
  };

  const askExplain = async (r: Run) => {
    const k = runKey(r);
    setExplain((m) => ({ ...m, [k]: { loading: true } }));
    try {
      const res = await api.explainRun(instId, { chain_id: r.chain_id, task_id: r.task_id, txid: r.txid });
      setExplain((m) => ({ ...m, [k]: { loading: false, text: res.explanation, model: res.model } }));
    } catch (e) {
      setExplain((m) => ({ ...m, [k]: { loading: false, error: e instanceof Error ? e.message : "Request failed" } }));
    }
  };
  const dismiss = (k: string) =>
    setExplain((m) => {
      const n = { ...m };
      delete n[k];
      return n;
    });

  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="card row" style={{ gap: 8, flexWrap: "wrap", alignItems: "flex-end" }}>
        <label className="field" style={{ marginBottom: 0 }}>
          <span>{t("chain")}</span>
          <input
            className="input"
            style={{ width: 170 }}
            placeholder={t("chain") + "…"}
            value={chainInput}
            onChange={(e) => setChainInput(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && applyFilters()}
          />
        </label>
        <label className="field" style={{ marginBottom: 0, flex: 1, minWidth: 180 }}>
          <span>{t("command")}</span>
          <input
            className="input"
            placeholder={t("command").toLowerCase() + " / output…"}
            value={textInput}
            onChange={(e) => setTextInput(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && applyFilters()}
          />
        </label>
        <label className="field" style={{ marginBottom: 0 }}>
          <span>{t("status")}</span>
          <select className="input" value={status} onChange={(e) => { setStatus(e.target.value); setOffset(0); }}>
            <option value="">{t("any")}</option>
            <option value="ok">{t("ok")}</option>
            <option value="failed">{t("failed")}</option>
            <option value="running">{t("running")}</option>
          </select>
        </label>
        <label className="field" style={{ marginBottom: 0 }}>
          <span>{t("range")}</span>
          <select className="input" value={range} onChange={(e) => { setRange(e.target.value); setOffset(0); }}>
            <option value="24h">24h</option>
            <option value="7d">7d</option>
            <option value="30d">30d</option>
          </select>
        </label>
        <label className="field" style={{ marginBottom: 0 }}>
          <span>Limit</span>
          <select className="input" value={limit} onChange={(e) => { setLimit(Number(e.target.value)); setOffset(0); }}>
            <option value={50}>50</option>
            <option value={100}>100</option>
            <option value={200}>200</option>
          </select>
        </label>
        <button className="btn btn-sm btn-primary" onClick={applyFilters}>
          {t("search")}
        </button>
      </div>

      <div className="card" style={{ padding: 0 }}>
        <table className="tbl">
          <thead>
            <tr>
              <th>{t("time")}</th>
              <th>{t("chain")}</th>
              <th>{t("step")}</th>
              <th>{t("kind")}</th>
              <th>{t("status")}</th>
              <th>{t("duration")}</th>
              <th>{t("worker")}</th>
              <th>{t("command")}</th>
            </tr>
          </thead>
          <tbody>
            {q.isLoading ? (
              <tr>
                <td colSpan={8} className="muted" style={{ padding: 16 }}>{t("loading")}</td>
              </tr>
            ) : runs.length === 0 ? (
              <tr>
                <td colSpan={8} className="muted" style={{ padding: 16 }}>{t("noResults")}</td>
              </tr>
            ) : (
              runs.map((r, i) => {
                const k = runKey(r);
                const ex = explain[k];
                return (
                  <Fragment key={i}>
                    <tr>
                      <td className="small">{new Date(r.last_run).toLocaleString()}</td>
                      <td>{r.chain_name ? <strong>{r.chain_name}</strong> : <span className="muted small">#{r.chain_id ?? "?"}</span>}</td>
                      <td className="muted small">{r.task_name ?? "—"}</td>
                      <td>{r.kind}</td>
                      <td>
                        <div className="row" style={{ gap: 6 }}>
                          <RunStatus r={r} />
                          {aiEnabled && isFailed(r) && !ex && (
                            <button className="btn btn-sm" title="Explain this failure with AI" onClick={() => askExplain(r)}>
                              ✨ {t("explain")}
                            </button>
                          )}
                        </div>
                      </td>
                      <td className="small muted">
                        {r.duration_ms != null ? Math.round(r.duration_ms) + " ms" : r.finished === null ? "running" : "—"}
                      </td>
                      <td className="muted small">{r.client_name}</td>
                      <td className="mono muted" style={ellipsis}>
                        {r.command}
                      </td>
                    </tr>
                    {ex && (
                      <tr>
                        <td colSpan={8} style={{ background: "var(--accent-bg)", padding: 12 }}>
                          <div className="row" style={{ marginBottom: 6, alignItems: "center" }}>
                            <strong>✨ {t("aiExplanation")}</strong>
                            {ex.model && <span className="muted small" style={{ marginLeft: 8 }}>{ex.model}</span>}
                            <span className="spacer" />
                            {!ex.loading && (
                              <button className="btn btn-sm" onClick={() => askExplain(r)} title="Regenerate" style={{ marginRight: 6 }}>
                                ↻
                              </button>
                            )}
                            <button className="btn btn-sm" onClick={() => dismiss(k)}>
                              {t("dismiss")}
                            </button>
                          </div>
                          {ex.loading ? (
                            <div className="muted small">{t("analyzingFailure")}</div>
                          ) : ex.error ? (
                            <div className="banner error" style={{ margin: 0 }}>{ex.error}</div>
                          ) : (
                            <Markdown text={ex.text ?? ""} />
                          )}
                        </td>
                      </tr>
                    )}
                  </Fragment>
                );
              })
            )}
          </tbody>
        </table>
      </div>

      <div className="row" style={{ gap: 8, alignItems: "center" }}>
        <span className="muted small">
          {runs.length === 0 ? 0 : offset + 1}–{offset + runs.length}
        </span>
        <span className="spacer" />
        <button className="btn btn-sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - limit))}>
          ‹ Prev
        </button>
        <button className="btn btn-sm" disabled={runs.length < limit} onClick={() => setOffset(offset + limit)}>
          Next ›
        </button>
      </div>
    </div>
  );
}
