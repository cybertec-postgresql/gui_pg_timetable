import { useState, useEffect, type CSSProperties } from "react";
import { useI18n } from "../i18n";

const cellBtn: CSSProperties = {
  whiteSpace: "nowrap",
  overflow: "hidden",
  textOverflow: "ellipsis",
  display: "block",
  textAlign: "left",
  background: "none",
  border: "none",
  padding: 0,
  cursor: "pointer",
  fontFamily: "var(--font-mono, monospace)",
  fontSize: "0.82rem",
  color: "var(--muted)",
  textDecorationLine: "underline",
  textDecorationStyle: "dotted",
  textUnderlineOffset: "3px",
};

// CodeCell renders a truncated, monospaced snippet (a command or log message)
// that opens the full text — nicely formatted — in a modal when clicked. Long
// SQL/output rarely fits a table cell, so we show a preview and expand on demand.
export function CodeCell({ text, maxWidth = 420, titleKey = "command" }: { text?: string | null; maxWidth?: number; titleKey?: string }) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const s = (text ?? "").trim();
  if (!s) return <span className="muted">—</span>;
  return (
    <>
      <button type="button" title={t("viewFull")} onClick={() => setOpen(true)} style={{ ...cellBtn, maxWidth }}>
        {s}
      </button>
      {open && <CodeModal text={s} titleKey={titleKey} onClose={() => setOpen(false)} />}
    </>
  );
}

export function CodeModal({ text, titleKey = "command", onClose }: { text: string; titleKey?: string; onClose: () => void }) {
  const { t } = useI18n();
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      /* clipboard unavailable */
    }
  };

  return (
    <div
      onClick={onClose}
      style={{ position: "fixed", inset: 0, background: "rgba(0,0,0,0.5)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 1000, padding: 24 }}
    >
      <div
        className="card"
        onClick={(e) => e.stopPropagation()}
        style={{ margin: 0, width: "100%", maxWidth: 880, maxHeight: "82vh", display: "flex", flexDirection: "column", gap: 10 }}
      >
        <div className="row" style={{ alignItems: "center" }}>
          <strong>{t(titleKey)}</strong>
          <span className="spacer" />
          <button className="btn btn-sm" onClick={copy}>
            {copied ? t("copied") : t("copy")}
          </button>
          <button className="btn btn-sm" onClick={onClose}>
            {t("close")}
          </button>
        </div>
        <pre
          style={{
            margin: 0,
            whiteSpace: "pre-wrap",
            wordBreak: "break-word",
            fontFamily: "var(--font-mono, monospace)",
            fontSize: 13,
            lineHeight: 1.55,
            background: "var(--border)",
            padding: 14,
            borderRadius: 8,
            overflow: "auto",
            flex: 1,
          }}
        >
          {text}
        </pre>
      </div>
    </div>
  );
}
