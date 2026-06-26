import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../api";
import { useI18n, LANGS, type Lang } from "../i18n";
import type { User } from "../types";
import { Dashboard } from "./Dashboard";
import { Chains } from "./Chains";
import { ChainDetail } from "./ChainDetail";
import { Runs } from "./Runs";
import { Live } from "./Live";
import { Search } from "./Search";
import { Installations } from "./Installations";
import { ChainBuilder } from "./ChainBuilder";
import { Users } from "./Users";
import { Schedule } from "./Schedule";
import { Alerts } from "./Alerts";
import { applyTheme, getTheme, type Theme } from "../lib/theme";
import { DOCS, DocLink } from "../lib/docs";

type View = "dashboard" | "chains" | "runs" | "live" | "schedule" | "search" | "alerts" | "installations" | "users";

export function Shell({ user }: { user: User }) {
  const { t, lang, setLang } = useI18n();
  const qc = useQueryClient();
  const insts = useQuery({ queryKey: ["installations"], queryFn: api.installations });
  const [view, setView] = useState<View>("dashboard");
  const [instId, setInstId] = useState<number | null>(null);
  const [chainId, setChainId] = useState<number | null>(null);
  const [editing, setEditing] = useState<number | "new" | null>(null);
  const [theme, setThemeState] = useState<Theme>(getTheme());

  const cycleTheme = () => {
    const next: Theme = theme === "auto" ? "light" : theme === "light" ? "dark" : "auto";
    setThemeState(next);
    applyTheme(next);
  };
  const themeLabel = theme === "auto" ? "◐ Auto" : theme === "light" ? "☀ Light" : "🌙 Dark";

  const installations = insts.data ?? [];
  const current = instId ?? installations[0]?.id ?? null;
  const currentInst = installations.find((i) => i.id === current);
  // Effective role on the selected installation: global role elevated by any grant.
  const effRole = currentInst?.effective_role ?? user.role;
  const canOperate = effRole === "operator" || effRole === "admin";
  const canManage = effRole === "admin";
  const isProd = currentInst?.is_prod ?? false;

  const nav = (v: View) => {
    setView(v);
    setChainId(null);
    setEditing(null);
  };

  const mainView = () => {
    if (view === "users" && user.role === "admin") return <Users me={user} />;
    if (view === "alerts") return <Alerts isAdmin={user.role === "admin"} />;
    if (current === null) {
      return user.role === "admin" ? (
        <Installations onChange={() => insts.refetch()} />
      ) : (
        <div className="card muted">{t("noInstallations")}</div>
      );
    }
    if (editing !== null) {
      const editingId = typeof editing === "number" ? editing : null;
      return (
        <ChainBuilder
          instId={current}
          chainId={editingId}
          onClose={(saved) => {
            setEditing(null);
            if (saved !== null) setChainId(saved);
            else if (editingId !== null) setChainId(editingId);
          }}
        />
      );
    }
    if (view === "installations") return <Installations onChange={() => insts.refetch()} />;
    if (chainId !== null)
      return (
        <ChainDetail
          instId={current}
          chainId={chainId}
          canOperate={canOperate}
          canManage={canManage}
          isProd={isProd}
          onBack={() => setChainId(null)}
          onEdit={() => setEditing(chainId)}
          onDeleted={() => setChainId(null)}
        />
      );
    if (view === "dashboard") return <Dashboard instId={current} />;
    if (view === "chains")
      return <Chains instId={current} canOperate={canOperate} canManage={canManage} isProd={isProd} onOpen={setChainId} onNew={() => setEditing("new")} />;
    if (view === "runs") return <Runs instId={current} aiEnabled={user.ai_enabled ?? false} />;
    if (view === "schedule") return <Schedule instId={current} />;
    if (view === "search") return <Search instId={current} />;
    return <Live instId={current} />;
  };

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">
          <span className="dot" /> pg_timetable Studio
        </div>
        {(["dashboard", "chains", "runs", "live", "schedule", "search", "alerts"] as View[]).map((v) => (
          <button
            key={v}
            className={"nav-item" + (view === v && chainId === null ? " active" : "")}
            onClick={() => nav(v)}
            disabled={current === null}
          >
            {t(v)}
          </button>
        ))}
        <div className="spacer" />
        {user.role === "admin" && (
          <button className={"nav-item" + (view === "installations" ? " active" : "")} onClick={() => nav("installations")}>
            {t("installations")}
          </button>
        )}
        {user.role === "admin" && (
          <button className={"nav-item" + (view === "users" ? " active" : "")} onClick={() => nav("users")}>
            {t("users")}
          </button>
        )}
        <div style={{ marginTop: 14, paddingTop: 12, borderTop: "1px solid var(--border)", display: "grid", gap: 6 }}>
          <DocLink href={DOCS.home}>pg_timetable docs</DocLink>
          <DocLink href={DOCS.repo}>pg_timetable on GitHub</DocLink>
        </div>
      </aside>

      <div className="main">
        <header className="topbar">
          <select
            className="input"
            style={{ width: 220 }}
            value={current ?? ""}
            onChange={(e) => {
              setInstId(Number(e.target.value));
              setChainId(null);
            }}
            disabled={installations.length === 0}
          >
            {installations.length === 0 && <option value="">No installations</option>}
            {installations.map((i) => (
              <option key={i.id} value={i.id}>
                {i.name}
                {i.is_prod ? " (prod)" : ""}
              </option>
            ))}
          </select>
          <div className="spacer" />
          <button className="btn btn-sm" onClick={cycleTheme} title="Theme: auto / light / dark">
            {themeLabel}
          </button>
          <select
            className="input"
            style={{ width: "auto" }}
            value={lang}
            onChange={(e) => setLang(e.target.value as Lang)}
            title={t("language")}
          >
            {LANGS.map((l) => (
              <option key={l.code} value={l.code}>
                {l.label}
              </option>
            ))}
          </select>
          <span className="muted small">
            {user.email} · {user.role}
          </span>
          <button
            className="btn btn-sm"
            onClick={async () => {
              await api.logout();
              qc.clear();
            }}
          >
            {t("logout")}
          </button>
        </header>
        <main className="content">{mainView()}</main>
      </div>
    </div>
  );
}
