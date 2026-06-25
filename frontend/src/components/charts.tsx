import type { ExecBucket, FailingChain, KindCount } from "../types";
import { kindColor } from "../lib/pipeline";
import { useI18n } from "../i18n";

function Empty() {
  const { t } = useI18n();
  return <div className="muted small">{t("noData")}</div>;
}

// niceCeil rounds an axis maximum up to a clean 1/2/5×10ⁿ value.
function niceCeil(v: number): number {
  if (v <= 5) return 5;
  const pow = Math.pow(10, Math.floor(Math.log10(v)));
  const n = v / pow;
  const step = n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10;
  return step * pow;
}

export function ExecutionsChart({ data }: { data: ExecBucket[] }) {
  const { t } = useI18n();
  if (data.length === 0) return <Empty />;

  const totals = data.map((d) => d.ok + d.failed + d.running);
  const yMax = niceCeil(Math.max(1, ...totals));
  const anyFailed = data.some((d) => d.failed > 0);
  const anyRunning = data.some((d) => d.running > 0);
  const grand = totals.reduce((s, n) => s + n, 0);

  // viewBox geometry (scales uniformly to the container width)
  const W = 720,
    H = 168,
    mL = 30,
    mR = 8,
    mT = 8,
    mB = 22;
  const plotW = W - mL - mR,
    plotH = H - mT - mB,
    baseY = mT + plotH;
  const slot = plotW / data.length;
  const bw = Math.max(1, Math.min(slot * 0.72, 30));
  const yOf = (v: number) => (v / yMax) * plotH;

  const stepMs = data.length > 1 ? new Date(data[1].bucket).getTime() - new Date(data[0].bucket).getTime() : 3600_000;
  const daily = stepMs >= 23 * 3600_000;
  const fmt = (iso: string) => {
    const d = new Date(iso);
    return daily
      ? `${d.getMonth() + 1}/${d.getDate()}`
      : `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
  };
  const labelEvery = Math.max(1, Math.ceil(data.length / 6));
  const ticks = [0, yMax / 2, yMax];

  return (
    <div>
      <svg viewBox={`0 0 ${W} ${H}`} style={{ display: "block", width: "100%" }}>
        {ticks.map((tk, i) => {
          const y = baseY - yOf(tk);
          return (
            <g key={"t" + i}>
              <line x1={mL} y1={y} x2={W - mR} y2={y} stroke="var(--border)" strokeWidth={0.5} />
              <text x={mL - 4} y={y + 3} fontSize={9} fill="var(--muted)" textAnchor="end">
                {Math.round(tk)}
              </text>
            </g>
          );
        })}
        {data.map((d, i) => {
          const x = mL + i * slot + (slot - bw) / 2;
          const okH = yOf(d.ok),
            failH = yOf(d.failed),
            runH = yOf(d.running);
          const okY = baseY - okH;
          const failY = okY - failH;
          const runY = failY - runH;
          const total = d.ok + d.failed + d.running;
          const tip =
            `${fmt(d.bucket)} · ${total}` +
            (d.ok ? ` · ${d.ok} ${t("ok")}` : "") +
            (d.failed ? ` · ${d.failed} ${t("failed")}` : "") +
            (d.running ? ` · ${d.running} ${t("running")}` : "");
          return (
            <g key={i}>
              {okH > 0 && <rect x={x} y={okY} width={bw} height={okH} fill="var(--green)" />}
              {failH > 0 && <rect x={x} y={failY} width={bw} height={failH} fill="var(--red)" />}
              {runH > 0 && <rect x={x} y={runY} width={bw} height={runH} fill="var(--amber)" />}
              <rect x={x} y={mT} width={bw} height={plotH} fill="transparent">
                <title>{tip}</title>
              </rect>
              {i % labelEvery === 0 && (
                <text x={x + bw / 2} y={H - 6} fontSize={9} fill="var(--muted)" textAnchor="middle">
                  {fmt(d.bucket)}
                </text>
              )}
            </g>
          );
        })}
        <line x1={mL} y1={baseY} x2={W - mR} y2={baseY} stroke="var(--border-strong)" strokeWidth={0.75} />
      </svg>
      <div className="row small" style={{ gap: 14, marginTop: 8, alignItems: "center" }}>
        <span className="muted">{grand} {t("total").toLowerCase()}</span>
        <span className="spacer" />
        <span className="row" style={{ gap: 5 }}>
          <span className="dot" style={{ background: "var(--green)" }} /> {t("ok")}
        </span>
        {anyFailed && (
          <span className="row" style={{ gap: 5 }}>
            <span className="dot" style={{ background: "var(--red)" }} /> {t("failed")}
          </span>
        )}
        {anyRunning && (
          <span className="row" style={{ gap: 5 }}>
            <span className="dot" style={{ background: "var(--amber)" }} /> {t("running")}
          </span>
        )}
      </div>
    </div>
  );
}

export function KindDonut({ data }: { data: KindCount[] }) {
  const { t } = useI18n();
  if (data.length === 0) return <Empty />;
  const total = data.reduce((s, d) => s + d.count, 0) || 1;
  const r = 16;
  const circ = 2 * Math.PI * r;
  let acc = 0;
  return (
    <div className="row" style={{ gap: 18 }}>
      <svg viewBox="0 0 40 40" style={{ width: 104, height: 104 }}>
        <circle cx="20" cy="20" r={r} fill="none" stroke="var(--border)" strokeWidth="6" />
        {data.map((d, i) => {
          const dash = (d.count / total) * circ;
          const seg = (
            <circle
              key={i}
              cx="20"
              cy="20"
              r={r}
              fill="none"
              stroke={kindColor(d.kind)}
              strokeWidth="6"
              strokeDasharray={`${dash} ${circ - dash}`}
              strokeDashoffset={-acc}
              transform="rotate(-90 20 20)"
            />
          );
          acc += dash;
          return seg;
        })}
        <text x="20" y="20.5" fontSize="8" fontWeight="600" textAnchor="middle" fill="var(--text)">
          {total}
        </text>
        <text x="20" y="25.5" fontSize="3.4" textAnchor="middle" fill="var(--muted)">
          {t("tasks")}
        </text>
      </svg>
      <div className="grid" style={{ gap: 6 }}>
        {data.map((d) => (
          <div key={d.kind} className="row small" style={{ gap: 6 }}>
            <span className="dot" style={{ background: kindColor(d.kind) }} />
            <strong>{d.kind}</strong>
            <span className="muted">
              {d.count} · {Math.round((d.count / total) * 100)}%
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}

export function TopFailing({ data }: { data: FailingChain[] }) {
  const { t } = useI18n();
  if (data.length === 0)
    return (
      <div className="row small" style={{ gap: 8, color: "var(--green)", alignItems: "center" }}>
        <span style={{ fontSize: 16 }}>✓</span>
        <span>{t("allHealthy")}</span>
      </div>
    );
  const max = Math.max(...data.map((d) => d.failures));
  return (
    <div className="grid" style={{ gap: 10 }}>
      {data.map((d) => (
        <div key={d.chain_id}>
          <div className="row small">
            <span>{d.name}</span>
            <span className="spacer" />
            <span className="muted">
              {d.failures} / {d.total}
            </span>
          </div>
          <div style={{ height: 6, background: "var(--border)", borderRadius: 3, marginTop: 4 }}>
            <div style={{ width: `${(d.failures / max) * 100}%`, height: 6, background: "var(--red)", borderRadius: 3 }} />
          </div>
        </div>
      ))}
    </div>
  );
}
