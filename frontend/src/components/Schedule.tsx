import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useI18n } from "../i18n";
import { api } from "../api";

const WINDOWS = [
  { label: "6h", hours: 6 },
  { label: "24h", hours: 24 },
  { label: "72h", hours: 72 },
];

function tickStepHours(hours: number): number {
  if (hours <= 6) return 1;
  if (hours <= 24) return 3;
  if (hours <= 72) return 6;
  return 12;
}

function fmtTick(d: Date, hours: number): string {
  const hh = d.getHours().toString().padStart(2, "0");
  const mm = d.getMinutes().toString().padStart(2, "0");
  if (hours > 24) return `${d.getMonth() + 1}/${d.getDate()} ${hh}:${mm}`;
  return `${hh}:${mm}`;
}

export function Schedule({ instId }: { instId: number }) {
  const { t } = useI18n();
  const [hours, setHours] = useState(24);
  const q = useQuery({ queryKey: ["schedule", instId, hours], queryFn: () => api.schedule(instId, hours) });

  const chains = q.data?.chains ?? [];
  const scheduled = chains.filter((c) => c.kind === "cron" || c.kind === "every");
  const triggered = chains.filter((c) => c.kind === "after" || c.kind === "reboot");
  const onDemand = chains.filter((c) => c.kind === "ondemand");
  const totalRuns = scheduled.reduce((s, c) => s + (c.next_runs?.length ?? 0), 0);

  const now = Date.now();
  const windowMs = hours * 3600_000;

  // SVG geometry
  const W = 960;
  const labelW = 160;
  const rightPad = 16;
  const top = 34;
  const rowH = 26;
  const timelineW = W - labelW - rightPad;
  const svgH = top + Math.max(scheduled.length, 1) * rowH + 12;
  const xFor = (t: number) => labelW + ((t - now) / windowMs) * timelineW;

  const step = tickStepHours(hours);
  const ticks: number[] = [];
  for (let h = 0; h <= hours; h += step) ticks.push(h);

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="row">
        <h2 style={{ margin: 0 }}>{t("upcomingRuns")}</h2>
        <span className="muted small">
          {scheduled.length} scheduled · {totalRuns} run(s) in the next {hours}h
        </span>
        <span className="spacer" />
        {WINDOWS.map((wnd) => (
          <button key={wnd.hours} className={"btn btn-sm" + (hours === wnd.hours ? " btn-primary" : "")} onClick={() => setHours(wnd.hours)}>
            {wnd.label}
          </button>
        ))}
      </div>

      <div className="card" style={{ overflowX: "auto" }}>
        {q.isLoading ? (
          <div className="muted">{t("loading")}</div>
        ) : scheduled.length === 0 ? (
          <div className="muted">No time-scheduled chains.</div>
        ) : (
          <svg viewBox={`0 0 ${W} ${svgH}`} width="100%" style={{ minWidth: 640 }}>
            {ticks.map((h) => {
              const x = labelW + (h / hours) * timelineW;
              const t = new Date(now + h * 3600_000);
              return (
                <g key={h}>
                  <line x1={x} y1={top - 6} x2={x} y2={svgH - 6} stroke="var(--border)" strokeWidth={1} />
                  <text x={x} y={top - 12} fontSize={10} fill="var(--muted)" textAnchor="middle">
                    {fmtTick(t, hours)}
                  </text>
                </g>
              );
            })}
            <line x1={labelW} y1={top - 6} x2={labelW} y2={svgH - 6} stroke="var(--accent)" strokeWidth={1.5} />

            {scheduled.map((c, i) => {
              const y = top + i * rowH + rowH / 2;
              const color = c.live ? "var(--accent)" : "var(--muted)";
              return (
                <g key={c.chain_id}>
                  <text x={8} y={y + 3} fontSize={12} fill="var(--text)" opacity={c.live ? 1 : 0.55}>
                    {c.chain_name.length > 22 ? c.chain_name.slice(0, 21) + "…" : c.chain_name}
                  </text>
                  <line x1={labelW} y1={y} x2={W - rightPad} y2={y} stroke="var(--border)" strokeWidth={1} strokeDasharray="2 3" />
                  {(c.next_runs ?? []).map((iso, j) => {
                    const x = xFor(new Date(iso).getTime());
                    if (x < labelW - 1 || x > W - rightPad + 1) return null;
                    return (
                      <circle key={j} cx={x} cy={y} r={3} fill={color}>
                        <title>{`${c.chain_name} · ${new Date(iso).toLocaleString()}`}</title>
                      </circle>
                    );
                  })}
                  {c.capped && (
                    <text x={W - rightPad} y={y - 5} fontSize={9} fill="var(--muted)" textAnchor="end">
                      +more
                    </text>
                  )}
                </g>
              );
            })}
          </svg>
        )}
      </div>

      {(triggered.length > 0 || onDemand.length > 0) && (
        <div className="card">
          <div className="muted small" style={{ marginBottom: 8 }}>{t("notTimeScheduled")}</div>
          <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
            {triggered.map((c) => (
              <span key={c.chain_id} className="pill">
                {c.chain_name} · {c.run_at || c.kind}
              </span>
            ))}
            {onDemand.map((c) => (
              <span key={c.chain_id} className="pill dim">
                {c.chain_name} · on-demand
              </span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
