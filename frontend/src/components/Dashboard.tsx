import { useQuery } from "@tanstack/react-query";
import { api } from "../api";
import { useI18n } from "../i18n";
import { ExecutionsChart, KindDonut, TopFailing } from "./charts";

function Kpi({ label, num, suffix, tone }: { label: string; num?: number; suffix?: string; tone?: "danger" | "good" }) {
  const color = tone === "danger" ? "var(--red)" : tone === "good" ? "var(--green)" : undefined;
  return (
    <div className="kpi">
      <div className="label">{label}</div>
      <div className="num" style={color ? { color } : undefined}>
        {num ?? "—"}
        {num != null && suffix}
      </div>
    </div>
  );
}

export function Dashboard({ instId }: { instId: number }) {
  const { t } = useI18n();
  const ov = useQuery({ queryKey: ["overview", instId], queryFn: () => api.overview(instId), refetchInterval: 10000 });
  const ex = useQuery({ queryKey: ["exec", instId], queryFn: () => api.executions(instId) });
  const tk = useQuery({ queryKey: ["tasks", instId], queryFn: () => api.tasksByKind(instId) });
  const tf = useQuery({ queryKey: ["topfail", instId], queryFn: () => api.topFailing(instId) });
  const o = ov.data;
  const successPct = o && o.runs_24h > 0 ? Math.round(((o.runs_24h - o.failures_24h) / o.runs_24h) * 100) : undefined;

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid kpis">
        <Kpi label={t("liveChains")} num={o?.chains_live} />
        <Kpi label={t("paused")} num={o?.chains_paused} />
        <Kpi label={t("onDemand")} num={o?.chains_on_demand} />
        <Kpi label={t("runs24h")} num={o?.runs_24h} />
        <Kpi label={t("failures24h")} num={o?.failures_24h} tone={(o?.failures_24h ?? 0) > 0 ? "danger" : undefined} />
        <Kpi label={t("successRate")} num={successPct} suffix="%" tone={successPct === 100 ? "good" : undefined} />
        <Kpi label={t("workers")} num={o?.workers_online} />
      </div>
      <div className="grid" style={{ gridTemplateColumns: "2fr 1fr" }}>
        <div className="card">
          <h2>{t("executions24h")}</h2>
          {ex.data ? <ExecutionsChart data={ex.data} /> : <div className="muted small">{t("loading")}</div>}
        </div>
        <div className="card">
          <h2>{t("tasksByKind")}</h2>
          {tk.data ? <KindDonut data={tk.data} /> : <div className="muted small">{t("loading")}</div>}
        </div>
      </div>
      <div className="card">
        <h2>{t("topFailing")}</h2>
        {tf.data ? <TopFailing data={tf.data} /> : <div className="muted small">{t("loading")}</div>}
      </div>
    </div>
  );
}
