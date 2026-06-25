import { useState, useEffect, type MouseEvent } from "react";
import { useQuery, useQueryClient, keepPreviousData } from "@tanstack/react-query";
import { api } from "../api";
import { useI18n } from "../i18n";
import { describeSchedule } from "../lib/pipeline";
import type { ChainListItem, ChainSpec } from "../types";

interface Props {
  instId: number;
  canOperate: boolean;
  canManage: boolean;
  isProd: boolean;
  onOpen: (cid: number) => void;
  onNew: () => void;
}

function StateBadge({ c }: { c: ChainListItem }) {
  if (c.run_at === null) return <span className="pill dim">on-demand</span>;
  return c.live ? <span className="pill live">live</span> : <span className="pill dim">paused</span>;
}

function LastRun({ c }: { c: ChainListItem }) {
  const failed = c.last_return_code != null && c.last_return_code !== 0;
  return (
    <span className="row" style={{ gap: 6 }}>
      <span className={"pill " + (failed ? "fail" : "ok")}>{failed ? "failed" : "ok"}</span>
      <span className="muted small">{new Date(c.last_run!).toLocaleString()}</span>
    </span>
  );
}

export function Chains({ instId, canOperate, canManage, isProd, onOpen, onNew }: Props) {
  const { t } = useI18n();
  const qc = useQueryClient();
  const [busy, setBusy] = useState(0);
  const [msg, setMsg] = useState("");
  const [msgOk, setMsgOk] = useState(false);
  const notify = (text: string, ok = false) => {
    setMsg(text);
    setMsgOk(ok);
  };
  const [importing, setImporting] = useState(false);
  const [importText, setImportText] = useState("");
  const [searchInput, setSearchInput] = useState("");
  const [search, setSearch] = useState("");
  const [offset, setOffset] = useState(0);
  const limit = 50;

  const q = useQuery({
    queryKey: ["chains", instId, search, offset],
    queryFn: () => api.chains(instId, search, offset, limit),
    placeholderData: keepPreviousData,
  });

  const refresh = () => {
    for (const key of [["chains", instId], ["overview", instId], ["live", instId]]) {
      qc.invalidateQueries({ queryKey: key });
    }
  };

  // Live, debounced search — results update as you type (no button).
  useEffect(() => {
    const h = setTimeout(() => {
      setSearch(searchInput.trim());
      setOffset(0);
    }, 300);
    return () => clearTimeout(h);
  }, [searchInput]);

  async function op(e: MouseEvent, cid: number, fn: () => Promise<string | void>, confirmText?: string) {
    e.stopPropagation();
    if (confirmText && !window.confirm(confirmText)) return;
    setBusy(cid);
    setMsg("");
    try {
      const ok = await fn();
      if (ok) notify(ok, true);
      refresh();
    } catch (err) {
      notify((err as Error).message, false);
    } finally {
      setBusy(0);
    }
  }

  if (q.isLoading) return <div className="muted">{t("loading")}</div>;
  if (q.error) return <div className="banner error">{(q.error as Error).message}</div>;
  const chains = q.data?.chains ?? [];
  const total = q.data?.total ?? 0;

  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="row" style={{ gap: 8, alignItems: "center" }}>
        <input
          className="input"
          style={{ maxWidth: 320 }}
          placeholder={t("search") + "…"}
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
          autoFocus
        />
        {searchInput && (
          <button className="btn btn-sm" title="Clear" onClick={() => setSearchInput("")}>
            ×
          </button>
        )}
        <span className="muted small">
          {total} {t("chains").toLowerCase()}
        </span>
        <span className="spacer" />
        {canManage && (
          <button className="btn btn-sm" onClick={() => setImporting((v) => !v)}>
            {t("import")}
          </button>
        )}
        {canManage && (
          <button className="btn btn-sm btn-primary" onClick={onNew}>
            + {t("newChain")}
          </button>
        )}
      </div>
      {importing && canManage && (
        <div className="card grid" style={{ gap: 8 }}>
          <strong>{t("import")} (JSON)</strong>
          <div className="muted small">Paste a chain exported from any installation. It's created as a draft (live = false).</div>
          <textarea
            className="input"
            style={{ minHeight: 120, fontFamily: "var(--font-mono, monospace)" }}
            placeholder='{ "chain_name": "...", "tasks": [ ... ] }'
            value={importText}
            onChange={(e) => setImportText(e.target.value)}
          />
          <div className="row">
            <span className="spacer" />
            <button className="btn btn-sm" onClick={() => { setImporting(false); setImportText(""); }}>
              {t("cancel")}
            </button>
            <button
              className="btn btn-sm btn-primary"
              onClick={async () => {
                let spec: ChainSpec;
                try {
                  spec = JSON.parse(importText) as ChainSpec;
                } catch {
                  notify("Import: not valid JSON.", false);
                  return;
                }
                if (!spec || !spec.chain_name) {
                  notify("Import: missing chain_name.", false);
                  return;
                }
                spec.live = false;
                setMsg("");
                try {
                  await api.createChain(instId, spec);
                  setImporting(false);
                  setImportText("");
                  refresh();
                } catch (e) {
                  notify((e as Error).message, false);
                }
              }}
            >
              Create from JSON
            </button>
          </div>
        </div>
      )}
      {msg && <div className={"banner " + (msgOk ? "info" : "error")}>{msg}</div>}
      <div className="card" style={{ padding: 0 }}>
        <table className="tbl">
          <thead>
            <tr>
              <th>{t("name")}</th>
              <th>{t("schedule")}</th>
              <th>{t("state")}</th>
              <th>{t("tasks")}</th>
              <th>{t("worker")}</th>
              <th>{t("lastRun")}</th>
              {canOperate && <th></th>}
            </tr>
          </thead>
          <tbody>
            {chains.map((c) => (
              <tr key={c.chain_id} className="clickable" onClick={() => onOpen(c.chain_id)}>
                <td>
                  <strong>{c.chain_name}</strong> {c.exclusive_execution && <span className="pill warn">exclusive</span>}
                </td>
                <td>{describeSchedule(c.run_at).label}</td>
                <td>
                  <StateBadge c={c} />
                </td>
                <td>{c.task_count}</td>
                <td className="muted">{c.client_name ?? "any"}</td>
                <td>{c.last_run ? <LastRun c={c} /> : <span className="muted small">never</span>}</td>
                {canOperate && (
                  <td>
                    <div className="row" style={{ justifyContent: "flex-end" }}>
                      <button
                        className="btn btn-sm"
                        disabled={busy === c.chain_id}
                        onClick={(e) =>
                          op(
                            e,
                            c.chain_id,
                            async () => {
                              const r = await api.runChain(instId, c.chain_id);
                              return `Triggered "${c.chain_name}" on ${r.worker ?? "worker"}.`;
                            },
                            isProd ? `Run "${c.chain_name}" on PRODUCTION now?` : undefined,
                          )
                        }
                      >
                        Run
                      </button>
                      {c.run_at !== null &&
                        (c.live ? (
                          <button
                            className="btn btn-sm"
                            disabled={busy === c.chain_id}
                            onClick={(e) =>
                              op(
                                e,
                                c.chain_id,
                                async () => {
                                  await api.setChainLive(instId, c.chain_id, false);
                                  return `Paused "${c.chain_name}".`;
                                },
                                isProd ? `Pause "${c.chain_name}" on PRODUCTION?` : undefined,
                              )
                            }
                          >
                            Pause
                          </button>
                        ) : (
                          <button
                            className="btn btn-sm"
                            disabled={busy === c.chain_id}
                            onClick={(e) =>
                              op(e, c.chain_id, async () => {
                                await api.setChainLive(instId, c.chain_id, true);
                                return `Resumed "${c.chain_name}".`;
                              })
                            }
                          >
                            Resume
                          </button>
                        ))}
                    </div>
                  </td>
                )}
              </tr>
            ))}
            {chains.length === 0 && (
              <tr>
                <td colSpan={canOperate ? 7 : 6} className="muted" style={{ padding: 16 }}>
                  No chains in this installation.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <div className="row" style={{ gap: 8, alignItems: "center" }}>
        <span className="muted small">
          {total === 0 ? 0 : offset + 1}–{offset + chains.length} / {total}
        </span>
        <span className="spacer" />
        <button className="btn btn-sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - limit))}>
          ‹ Prev
        </button>
        <button className="btn btn-sm" disabled={offset + limit >= total} onClick={() => setOffset(offset + limit)}>
          Next ›
        </button>
      </div>
    </div>
  );
}
