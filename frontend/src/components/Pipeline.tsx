import type { PipelineModel } from "../lib/pipeline";
import { kindColor } from "../lib/pipeline";

export function Pipeline({ model, onError, running }: { model: PipelineModel; onError: string | null; running?: boolean }) {
  const showOnError = !!(onError && onError.trim() !== "");
  return (
    <div className="card">
      <h2>Pipeline</h2>
      <div className="small muted" style={{ marginBottom: 12 }}>
        Runs top to bottom in one transaction. SQL steps roll back together; PROGRAM, BUILTIN and autonomous steps cannot.
      </div>
      <div style={{ display: "flex", gap: 20, alignItems: "flex-start" }}>
        <div style={{ flex: 1, border: "1px dashed var(--border-strong)", borderRadius: "var(--radius)", padding: 14 }}>
          <div className="row small muted" style={{ marginBottom: 10 }}>
            <span>one transaction</span>
            {running && <span className="pill live" style={{ marginLeft: 8 }}>running now</span>}
          </div>
          {model.steps.map((s, i) => (
            <div key={s.taskId}>
              <div className="card" style={{ borderLeft: `3px solid ${kindColor(s.kind)}`, padding: "10px 12px" }}>
                <div className="row">
                  <span className="dot" style={{ background: kindColor(s.kind) }} />
                  <strong>{s.name}</strong>
                  <span className="muted small">{s.kind}</span>
                  <span className="spacer" />
                  {s.paramCount > 0 && (
                    <span className="pill dim small">
                      {s.paramCount} param{s.paramCount > 1 ? "s" : ""}
                    </span>
                  )}
                  {!s.canRollback && <span className="pill warn small">no rollback</span>}
                  {s.ignoreError && <span className="pill warn small">ignore_error</span>}
                </div>
                <div className="mono muted" style={{ marginTop: 4, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
                  {s.commandPreview}
                </div>
              </div>
              {i < model.steps.length - 1 && (
                <div className="small muted" style={{ textAlign: "center", padding: "3px 0" }}>
                  ↓ {s.ignoreError ? "continue on error" : "on error: stop"}
                </div>
              )}
            </div>
          ))}
          {model.steps.length === 0 && <div className="muted small">No tasks.</div>}
        </div>
        {showOnError && (
          <div style={{ width: 220 }}>
            <div className="card" style={{ borderLeft: "3px solid var(--red)" }}>
              <div className="row small">
                <span className="dot" style={{ background: "var(--red)" }} />
                <strong>on_error</strong>
              </div>
              <div className="mono muted" style={{ marginTop: 6, whiteSpace: "pre-wrap", wordBreak: "break-word" }}>
                {onError}
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
