import { useState, type FormEvent } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { api, ApiError } from "../api";
import { useI18n } from "../i18n";

// pg_timetable scheduler mark — a clock badge (fixed brand colors so it reads
// the same in light and dark).
function Logo() {
  return (
    <svg viewBox="0 0 56 56" width="60" height="60" role="img" aria-label="pg_timetable" className="login-logo-svg">
      <defs>
        <linearGradient id="ptlg" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#3a90d1" />
          <stop offset="1" stopColor="#134f7d" />
        </linearGradient>
      </defs>
      <rect x="0" y="0" width="56" height="56" rx="15" fill="url(#ptlg)" />
      <g stroke="#fff" strokeWidth="2.4" strokeLinecap="round" fill="none" opacity="0.96">
        <circle cx="28" cy="29" r="14" />
        <path d="M28 17.5 V19.5" />
        <path d="M39.5 29 H37.5" />
        <path d="M28 40.5 V38.5" />
        <path d="M16.5 29 H18.5" />
        <path d="M28 29 V21" />
        <path d="M28 29 L34 32" />
      </g>
      <circle cx="28" cy="29" r="2.3" fill="#fff" />
    </svg>
  );
}

export function Login() {
  const { t } = useI18n();
  const qc = useQueryClient();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await api.login(email, password);
      await qc.invalidateQueries({ queryKey: ["me"] });
    } catch (e) {
      setErr(e instanceof ApiError ? e.message : "Login failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="login-wrap">
      <div className="login-card">
        <div className="login-head">
          <Logo />
          <h1 className="login-title">
            pg_timetable <span>Studio</span>
          </h1>
          <p className="login-sub">Open-source GUI for pg_timetable</p>
        </div>
        <form onSubmit={submit}>
          {err && <div className="banner error">{err}</div>}
          <label className="field">
            <span>{t("email")}</span>
            <input className="input" type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoFocus />
          </label>
          <label className="field">
            <span>{t("password")}</span>
            <input className="input" type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </label>
          <button className="btn btn-primary login-submit" disabled={busy}>
            {busy ? "…" : t("login")}
          </button>
        </form>
        <div className="login-foot">PostgreSQL License · by CYBERTEC</div>
      </div>
    </div>
  );
}
