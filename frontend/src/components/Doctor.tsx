import { useQuery } from "@tanstack/react-query";
import { api } from "../api";

const glyph = (s: string) => (s === "pass" ? "✓" : s === "fail" ? "✕" : s === "warn" ? "!" : "·");
const color = (s: string) => (s === "pass" ? "var(--green)" : s === "fail" ? "var(--red)" : s === "warn" ? "var(--amber)" : "var(--muted)");

export function Doctor({ instId, chainId }: { instId: number; chainId: number }) {
  const q = useQuery({ queryKey: ["doctor", instId, chainId], queryFn: () => api.doctor(instId, chainId) });
  if (q.isLoading || !q.data) return <div className="card muted">Diagnosing…</div>;
  const d = q.data;
  return (
    <div className="card grid" style={{ gap: 10 }}>
      <h2>Why didn't it run?</h2>
      <div className={"banner " + (d.ok ? "info" : "error")}>{d.verdict}</div>
      <div className="grid" style={{ gap: 2 }}>
        {d.checks.map((c, i) => (
          <div key={i} className="row" style={{ gap: 10, padding: "5px 0", borderBottom: "1px solid var(--border)" }}>
            <span style={{ color: color(c.status), fontWeight: 500, width: 16, textAlign: "center" }}>{glyph(c.status)}</span>
            <strong style={{ minWidth: 230 }}>{c.name}</strong>
            <span className="muted small">{c.detail}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
