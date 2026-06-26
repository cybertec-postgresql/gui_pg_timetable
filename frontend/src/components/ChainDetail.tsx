import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../api";
import { useI18n } from "../i18n";
import { buildPipeline } from "../lib/pipeline";
import { Pipeline } from "./Pipeline";
import { Doctor } from "./Doctor";
import { RunHistory } from "./RunHistory";

interface Props {
  instId: number;
  chainId: number;
  canOperate: boolean;
  canManage: boolean;
  isProd: boolean;
  onBack: () => void;
  onEdit: () => void;
  onDeleted: () => void;
}

export function ChainDetail({ instId, chainId, canOperate, canManage, isProd, onBack, onEdit, onDeleted }: Props) {
  const { t } = useI18n();
  const qc = useQueryClient();
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [showDoctor, setShowDoctor] = useState(false);

  const q = useQuery({ queryKey: ["chain", instId, chainId], queryFn: () => api.chain(instId, chainId) });
  const nr = useQuery({ queryKey: ["nextruns", instId, chainId], queryFn: () => api.nextRuns(instId, chainId, 5) });
  const live = useQuery({ queryKey: ["live", instId], queryFn: () => api.live(instId), refetchInterval: 4000 });

  const refresh = () => {
    for (const key of [["chain", instId, chainId], ["chains", instId], ["live", instId], ["runs", instId], ["overview", instId]]) {
      qc.invalidateQueries({ queryKey: key });
    }
  };

  async function act(label: string, fn: () => Promise<void>, confirmText?: string) {
    if (confirmText && !window.confirm(confirmText)) return;
    setBusy(true);
    setMsg("");
    try {
      await fn();
      setMsg(label);
      refresh();
    } catch (e) {
      setMsg((e as Error).message);
    } finally {
      setBusy(false);
    }
  }

  if (q.isLoading || !q.data) return <div className="muted">Loading…</div>;
  const chain = q.data;
  const model = buildPipeline(chain);
  const running = (live.data?.active_chains ?? []).some((a) => a.chain_id === chain.chain_id);

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="row">
        <button className="btn btn-sm" onClick={onBack}>
          ← {t("back")}
        </button>
        <h1 style={{ marginLeft: 8 }}>{chain.chain_name}</h1>
        {chain.run_at === null ? (
          <span className="pill dim">on-demand</span>
        ) : chain.live ? (
          <span className="pill live">live</span>
        ) : (
          <span className="pill dim">paused</span>
        )}
        {running && <span className="pill live">running now</span>}
        <span className="spacer" />
        <button className="btn btn-sm" onClick={() => setShowDoctor((s) => !s)}>
          {showDoctor ? t("close") : t("diagnose")}
        </button>
        <button
          className="btn btn-sm"
          onClick={async () => {
            try {
              const spec = await api.exportChain(instId, chainId);
              const url = URL.createObjectURL(new Blob([JSON.stringify(spec, null, 2)], { type: "application/json" }));
              const a = document.createElement("a");
              a.href = url;
              a.download = `${spec.chain_name}.json`;
              a.click();
              URL.revokeObjectURL(url);
            } catch (e) {
              setMsg((e as Error).message);
            }
          }}
        >
          {t("exportJson")}
        </button>
        <button
          className="btn btn-sm"
          onClick={async () => {
            try {
              const sql = await api.exportChainSQL(instId, chainId);
              const url = URL.createObjectURL(new Blob([sql], { type: "text/plain" }));
              const a = document.createElement("a");
              a.href = url;
              a.download = `${chain.chain_name}.sql`;
              a.click();
              URL.revokeObjectURL(url);
            } catch (e) {
              setMsg((e as Error).message);
            }
          }}
        >
          {t("exportSql")}
        </button>
        {canOperate && (
          <div className="row">
            <button
              className="btn btn-sm btn-primary"
              disabled={busy}
              onClick={() =>
                act(
                  `Triggered.`,
                  async () => {
                    const r = await api.runChain(instId, chainId);
                    setMsg(`Triggered on ${r.worker ?? "worker"}.`);
                  },
                  isProd ? "Run this chain now on a PRODUCTION installation?" : undefined,
                )
              }
            >
              {t("runNow")}
            </button>
            {running && (
              <button className="btn btn-sm" disabled={busy} onClick={() => act("Stop requested.", () => api.stopChain(instId, chainId).then(() => {}))}>
                {t("stop")}
              </button>
            )}
            {chain.run_at !== null &&
              (chain.live ? (
                <button
                  className="btn btn-sm"
                  disabled={busy}
                  onClick={() => act("Paused.", () => api.setChainLive(instId, chainId, false).then(() => {}), isProd ? "Pause this chain on a PRODUCTION installation?" : undefined)}
                >
                  {t("pause")}
                </button>
              ) : (
                <button className="btn btn-sm" disabled={busy} onClick={() => act("Resumed.", () => api.setChainLive(instId, chainId, true).then(() => {}))}>
                  {t("resume")}
                </button>
              ))}
          </div>
        )}
        {canManage && (
          <div className="row">
            <button className="btn btn-sm" disabled={busy} onClick={onEdit}>
              {t("edit")}
            </button>
            <button
              className="btn btn-sm"
              disabled={busy}
              onClick={async () => {
                const newName = window.prompt("Name for the cloned chain:", `${chain.chain_name}-copy`);
                if (!newName) return;
                setBusy(true);
                setMsg("");
                try {
                  const spec = await api.exportChain(instId, chainId);
                  spec.chain_name = newName;
                  spec.live = false;
                  await api.createChain(instId, spec);
                  qc.invalidateQueries({ queryKey: ["chains", instId] });
                  onBack();
                } catch (e) {
                  setMsg((e as Error).message);
                  setBusy(false);
                }
              }}
            >
              {t("clone")}
            </button>
            <button
              className="btn btn-sm btn-danger"
              disabled={busy}
              onClick={async () => {
                if (!window.confirm(`Delete chain "${chain.chain_name}"? This cannot be undone.`)) return;
                setBusy(true);
                try {
                  await api.deleteChain(instId, chainId);
                  qc.invalidateQueries({ queryKey: ["chains", instId] });
                  onDeleted();
                } catch (e) {
                  setMsg((e as Error).message);
                  setBusy(false);
                }
              }}
            >
              {t("del")}
            </button>
          </div>
        )}
      </div>
      {msg && <div className="banner info">{msg}</div>}

      <div className="card">
        <div className="row small muted" style={{ gap: 18, flexWrap: "wrap" }}>
          <span>
            <strong style={{ color: "var(--text)" }}>{model.scheduleLabel}</strong> · {model.scheduleKind}
          </span>
          <span>worker: {chain.client_name ?? "any"}</span>
          <span>max instances: {chain.max_instances ?? "∞"}</span>
          <span>timeout: {chain.timeout || "—"}</span>
          {chain.exclusive_execution && <span className="pill warn">exclusive</span>}
          {chain.self_destruct && <span className="pill warn">self-destruct</span>}
        </div>
        {nr.data?.next_runs && nr.data.next_runs.length > 0 && (
          <div className="small muted" style={{ marginTop: 8 }}>
            Next (server time, estimated): {nr.data.next_runs.slice(0, 3).map((s) => new Date(s).toLocaleString()).join("  ·  ")}
          </div>
        )}
      </div>

      {showDoctor && <Doctor instId={instId} chainId={chainId} />}
      <Pipeline model={model} onError={chain.on_error} running={running} />
      <RunHistory instId={instId} chainId={chainId} tasks={chain.tasks} onError={chain.on_error} />
    </div>
  );
}
