import { useState, type FormEvent } from "react";
import { useQuery } from "@tanstack/react-query";
import { api, ApiError } from "../api";
import { useI18n } from "../i18n";

export function Installations({ onChange }: { onChange: () => void }) {
  const { t } = useI18n();
  const q = useQuery({ queryKey: ["installations"], queryFn: api.installations });
  const [form, setForm] = useState({ name: "", dsn: "", schema_name: "timetable", is_prod: false });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");

  async function add(e: FormEvent) {
    e.preventDefault();
    setErr("");
    setBusy("add");
    try {
      await api.createInstallation(form);
      setForm({ name: "", dsn: "", schema_name: "timetable", is_prod: false });
      await q.refetch();
      onChange();
    } catch (e) {
      setErr(e instanceof ApiError ? e.message : "Create failed");
    } finally {
      setBusy("");
    }
  }

  async function test(id: number) {
    setBusy("test" + id);
    setMsg("");
    try {
      const r = await api.testInstallation(id);
      setMsg(r.ok ? `OK · ${r.schema?.chains} chains · PostgreSQL ${r.schema?.postgres_version}` : `Failed: ${r.error ?? "unknown"}`);
    } catch (e) {
      setMsg((e as Error).message);
    } finally {
      setBusy("");
    }
  }

  async function remove(id: number) {
    if (!window.confirm("Remove this installation? (the target database is not touched)")) return;
    setBusy("del" + id);
    try {
      await api.deleteInstallation(id);
      await q.refetch();
      onChange();
    } finally {
      setBusy("");
    }
  }

  const list = q.data ?? [];

  return (
    <div className="grid" style={{ gap: 16, gridTemplateColumns: "1fr 360px" }}>
      <div className="card" style={{ padding: 0 }}>
        <table className="tbl">
          <thead>
            <tr>
              <th>{t("name")}</th>
              <th>Schema</th>
              <th>Prod</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {list.map((i) => (
              <tr key={i.id}>
                <td>
                  <strong>{i.name}</strong>
                  <div className="muted small">{i.slug}</div>
                </td>
                <td className="mono">{i.schema_name}</td>
                <td>{i.is_prod ? <span className="pill warn">prod</span> : <span className="muted">—</span>}</td>
                <td>
                  <div className="row">
                    <button className="btn btn-sm" disabled={busy === "test" + i.id} onClick={() => test(i.id)}>
                      {t("test")}
                    </button>
                    <button className="btn btn-sm btn-danger" disabled={busy === "del" + i.id} onClick={() => remove(i.id)}>
                      {t("remove")}
                    </button>
                  </div>
                </td>
              </tr>
            ))}
            {list.length === 0 && (
              <tr>
                <td colSpan={4} className="muted" style={{ padding: 16 }}>
                  {t("noInstallations")}
                </td>
              </tr>
            )}
          </tbody>
        </table>
        {msg && <div className="banner info" style={{ margin: 12 }}>{msg}</div>}
      </div>

      <form className="card" onSubmit={add}>
        <h2>{t("addInstallation")}</h2>
        {err && <div className="banner error">{err}</div>}
        <label className="field">
          <span>{t("name")}</span>
          <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
        </label>
        <label className="field">
          <span>Connection DSN</span>
          <input
            className="input"
            placeholder="postgres://user:pass@host:5432/db"
            value={form.dsn}
            onChange={(e) => setForm({ ...form, dsn: e.target.value })}
            required
          />
        </label>
        <label className="field">
          <span>Schema</span>
          <input className="input" value={form.schema_name} onChange={(e) => setForm({ ...form, schema_name: e.target.value })} />
        </label>
        <label className="row small" style={{ gap: 6, marginBottom: 12 }}>
          <input type="checkbox" checked={form.is_prod} onChange={(e) => setForm({ ...form, is_prod: e.target.checked })} /> Production
        </label>
        <button className="btn btn-primary" disabled={busy === "add"}>
          {busy === "add" ? "Validating connection…" : t("addInstallation")}
        </button>
      </form>
    </div>
  );
}
