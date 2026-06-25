import { useState, type FormEvent } from "react";
import { useQuery } from "@tanstack/react-query";
import { api, ApiError } from "../api";
import { useI18n } from "../i18n";
import type { User } from "../types";
import { UserGrants } from "./UserGrants";

const ROLES = ["viewer", "operator", "admin"] as const;

export function Users({ me }: { me: User }) {
  const { t } = useI18n();
  const q = useQuery({ queryKey: ["users"], queryFn: api.users });
  const [form, setForm] = useState({ email: "", display_name: "", role: "viewer", password: "" });
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");
  const [grantsFor, setGrantsFor] = useState<User | null>(null);

  async function add(e: FormEvent) {
    e.preventDefault();
    setErr("");
    setMsg("");
    setBusy("add");
    try {
      await api.createUser(form);
      setForm({ email: "", display_name: "", role: "viewer", password: "" });
      await q.refetch();
    } catch (e) {
      setErr(e instanceof ApiError ? e.message : "Create failed");
    } finally {
      setBusy("");
    }
  }

  async function update(id: number, body: { role?: string; disabled?: boolean }) {
    setErr("");
    setMsg("");
    setBusy("u" + id);
    try {
      await api.updateUser(id, body);
      await q.refetch();
    } catch (e) {
      setErr(e instanceof ApiError ? e.message : "Update failed");
    } finally {
      setBusy("");
    }
  }

  async function revoke(id: number) {
    setErr("");
    setMsg("");
    setBusy("r" + id);
    try {
      const r = await api.revokeUserSessions(id);
      setMsg(`Revoked ${r.revoked} active session(s).`);
    } catch (e) {
      setErr(e instanceof ApiError ? e.message : "Revoke failed");
    } finally {
      setBusy("");
    }
  }

  const list = q.data ?? [];

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid" style={{ gap: 16, gridTemplateColumns: "1fr 320px" }}>
        <div className="card" style={{ padding: 0 }}>
        <table className="tbl">
          <thead>
            <tr>
              <th>{t("email")}</th>
              <th>{t("role")}</th>
              <th>{t("state")}</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {list.map((u) => {
              const self = u.email === me.email;
              return (
                <tr key={u.id}>
                  <td>
                    <strong>{u.email}</strong>
                    {self && <span className="muted small"> (you)</span>}
                    {u.display_name && <div className="muted small">{u.display_name}</div>}
                  </td>
                  <td>
                    <select
                      className="input"
                      style={{ width: 130 }}
                      value={u.role}
                      disabled={self || busy === "u" + u.id}
                      onChange={(e) => update(u.id, { role: e.target.value })}
                    >
                      {ROLES.map((r) => (
                        <option key={r} value={r}>
                          {r}
                        </option>
                      ))}
                    </select>
                  </td>
                  <td>{u.disabled ? <span className="pill dim">{t("disabledState")}</span> : <span className="pill ok">{t("active")}</span>}</td>
                  <td>
                    <div className="row">
                      <button className="btn btn-sm" onClick={() => setGrantsFor(u)}>
                        {t("access")}
                      </button>
                      <button className="btn btn-sm" disabled={self || busy === "r" + u.id} onClick={() => revoke(u.id)}>
                        {t("signOut")}
                      </button>
                      <button className="btn btn-sm" disabled={self || busy === "u" + u.id} onClick={() => update(u.id, { disabled: !u.disabled })}>
                        {u.disabled ? t("enable") : t("disable")}
                      </button>
                    </div>
                  </td>
                </tr>
              );
            })}
            {list.length === 0 && (
              <tr>
                <td colSpan={4} className="muted" style={{ padding: 16 }}>
                  No users.
                </td>
              </tr>
            )}
          </tbody>
        </table>
        {msg && <div className="banner info" style={{ margin: 12 }}>{msg}</div>}
      </div>

      <form className="card" onSubmit={add}>
        <h2>{t("addUser")}</h2>
        {err && <div className="banner error">{err}</div>}
        <label className="field">
          <span>{t("email")}</span>
          <input className="input" type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required />
        </label>
        <label className="field">
          <span>{t("displayName")}</span>
          <input className="input" value={form.display_name} onChange={(e) => setForm({ ...form, display_name: e.target.value })} />
        </label>
        <label className="field">
          <span>{t("role")}</span>
          <select className="input" value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}>
            {ROLES.map((r) => (
              <option key={r} value={r}>
                {r}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          <span>{t("password")}</span>
          <input className="input" type="password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} required />
        </label>
        <button className="btn btn-primary" disabled={busy === "add"}>
          {t("addUser")}
        </button>
      </form>
      </div>
      {grantsFor && <UserGrants user={grantsFor} onClose={() => setGrantsFor(null)} />}
    </div>
  );
}
