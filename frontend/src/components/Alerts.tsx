import { useState, type FormEvent } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "../api";
import type { AlertChannel } from "../types";

const ellipsis = { maxWidth: 360, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" as const };

export function Alerts({ isAdmin }: { isAdmin: boolean }) {
  const feed = useQuery({ queryKey: ["alerts"], queryFn: api.alerts, refetchInterval: 8000 });
  const channels = useQuery({ queryKey: ["alert-channels"], queryFn: api.alertChannels, enabled: isAdmin });
  const [form, setForm] = useState({ name: "", kind: "webhook", target: "" });
  const [msg, setMsg] = useState("");
  const [msgOk, setMsgOk] = useState(true);
  const [busy, setBusy] = useState("");

  const alerts = feed.data ?? [];
  const note = (text: string, ok: boolean) => { setMsg(text); setMsgOk(ok); };

  async function addChannel(e: FormEvent) {
    e.preventDefault();
    setBusy("add");
    setMsg("");
    try {
      await api.createAlertChannel(form);
      setForm({ name: "", kind: "webhook", target: "" });
      await channels.refetch();
      note("Channel added.", true);
    } catch (err) {
      note((err as Error).message, false);
    } finally {
      setBusy("");
    }
  }
  async function testCh(c: AlertChannel) {
    setBusy("test" + c.id);
    setMsg("");
    try {
      const r = await api.testAlertChannel(c.id);
      note(r.ok ? `Test notification delivered to “${c.name}”.` : `“${c.name}” failed: ${r.error}`, r.ok);
    } catch (err) {
      note((err as Error).message, false);
    } finally {
      setBusy("");
    }
  }
  async function toggle(c: AlertChannel) {
    await api.updateAlertChannel(c.id, !c.enabled);
    channels.refetch();
  }
  async function del(c: AlertChannel) {
    if (!window.confirm(`Delete channel “${c.name}”?`)) return;
    await api.deleteAlertChannel(c.id);
    channels.refetch();
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="row">
        <h1>Alerts</h1>
        <span className="muted small" style={{ marginLeft: 8 }}>chain failures across all installations</span>
      </div>
      {msg && <div className={"banner " + (msgOk ? "info" : "error")}>{msg}</div>}

      {isAdmin && (
        <div className="card grid" style={{ gap: 10 }}>
          <h2>Notification channels</h2>
          <div className="muted small">
            Deliver new failures to a webhook or a Slack incoming-webhook URL. The in-app feed below records every failure regardless of channels.
          </div>
          {(channels.data ?? []).map((c) => (
            <div key={c.id} className="row" style={{ gap: 8, padding: "6px 0", borderBottom: "1px solid var(--border)" }}>
              <span className={"pill " + (c.enabled ? "ok" : "dim")}>{c.kind}</span>
              <strong>{c.name}</strong>
              <span className="muted small mono" style={ellipsis}>{c.target}</span>
              <span className="spacer" />
              <button className="btn btn-sm" disabled={busy === "test" + c.id} onClick={() => testCh(c)}>
                {busy === "test" + c.id ? "Testing…" : "Test"}
              </button>
              <button className="btn btn-sm" onClick={() => toggle(c)}>{c.enabled ? "Disable" : "Enable"}</button>
              <button className="btn btn-sm btn-danger" onClick={() => del(c)}>Delete</button>
            </div>
          ))}
          {(channels.data?.length ?? 0) === 0 && <div className="muted small">No channels yet — add one below (optional; the feed works without any).</div>}
          <form className="row" style={{ gap: 8, flexWrap: "wrap", alignItems: "flex-end" }} onSubmit={addChannel}>
            <label className="field" style={{ marginBottom: 0 }}>
              <span>Name</span>
              <input className="input" style={{ width: 160 }} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
            </label>
            <label className="field" style={{ marginBottom: 0 }}>
              <span>Kind</span>
              <select className="input" style={{ width: 120 }} value={form.kind} onChange={(e) => setForm({ ...form, kind: e.target.value })}>
                <option value="webhook">Webhook</option>
                <option value="slack">Slack</option>
              </select>
            </label>
            <label className="field" style={{ marginBottom: 0, flex: 1, minWidth: 240 }}>
              <span>URL</span>
              <input className="input" placeholder="https://hooks.slack.com/services/…" value={form.target} onChange={(e) => setForm({ ...form, target: e.target.value })} required />
            </label>
            <button className="btn btn-primary" disabled={busy === "add"}>{busy === "add" ? "Adding…" : "Add channel"}</button>
          </form>
        </div>
      )}

      <div className="card" style={{ padding: 0 }}>
        <table className="tbl">
          <thead>
            <tr>
              <th>Time</th>
              <th>Installation</th>
              <th>Chain</th>
              <th>Step</th>
              <th>Message</th>
              <th>Sent</th>
            </tr>
          </thead>
          <tbody>
            {feed.isLoading ? (
              <tr><td colSpan={6} className="muted" style={{ padding: 16 }}>Loading…</td></tr>
            ) : alerts.length === 0 ? (
              <tr><td colSpan={6} className="muted" style={{ padding: 16 }}>No failures recorded yet. New non-ignored failures appear here within ~30s.</td></tr>
            ) : (
              alerts.map((a) => (
                <tr key={a.id}>
                  <td className="small">{new Date(a.occurred_at).toLocaleString()}</td>
                  <td className="small">{a.installation_name}</td>
                  <td>{a.chain_name ?? (a.chain_id != null ? "#" + a.chain_id : "—")}</td>
                  <td className="muted small">{a.task_name ?? "—"}</td>
                  <td className="small">{a.message}</td>
                  <td>{a.delivered ? <span className="pill ok">sent</span> : <span className="pill dim">in-app</span>}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
