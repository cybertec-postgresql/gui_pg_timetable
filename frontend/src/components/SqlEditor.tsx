import { useEffect, useRef } from "react";
import { EditorView, keymap, placeholder as cmPlaceholder } from "@codemirror/view";
import { EditorState } from "@codemirror/state";
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { syntaxHighlighting, HighlightStyle } from "@codemirror/language";
import { tags as tg } from "@lezer/highlight";
import { sql, PostgreSQL } from "@codemirror/lang-sql";
import { linter, lintGutter, type Diagnostic } from "@codemirror/lint";
import { PgParser } from "@supabase/pg-parser";

// Real PostgreSQL grammar (libpg_query) compiled to WASM, loaded lazily on the
// first validation so the ~MB blob isn't fetched until someone edits SQL.
let _parser: PgParser | null = null;
const getParser = () => (_parser ??= new PgParser());

async function pgLint(view: EditorView): Promise<Diagnostic[]> {
  const code = view.state.doc.toString();
  if (!code.trim()) return [];
  let res;
  try {
    res = await getParser().parse(code);
  } catch {
    return []; // never let a parser hiccup break typing
  }
  if (!res.error) return [];
  const len = code.length;
  let from = typeof res.error.position === "number" && res.error.position >= 0 ? res.error.position : 0;
  from = Math.min(from, len);
  let to = Math.min(from + 1, len);
  if (from >= len && len > 0) {
    from = len - 1; // error reported at end-of-input: underline the last char
    to = len;
  }
  return [{ from, to, severity: "error", message: res.error.message || "SQL syntax error" }];
}

// Token colours map to the app's theme variables, so highlighting follows
// light/dark automatically (the vars already flip per data-theme).
const highlightStyle = HighlightStyle.define([
  { tag: tg.keyword, color: "var(--accent)", fontWeight: "600" },
  { tag: [tg.string, tg.special(tg.string)], color: "var(--green)" },
  { tag: [tg.number, tg.bool, tg.null], color: "var(--amber)" },
  { tag: [tg.lineComment, tg.blockComment], color: "var(--muted)", fontStyle: "italic" },
  { tag: [tg.typeName, tg.standard(tg.name)], color: "var(--builtin)" },
  { tag: [tg.function(tg.variableName), tg.labelName], color: "var(--program)" },
  { tag: tg.operator, color: "var(--muted)" },
  { tag: tg.variableName, color: "var(--text)" },
  { tag: [tg.punctuation, tg.separator, tg.paren, tg.bracket], color: "var(--muted)" },
]);

const baseTheme = EditorView.theme({
  "&": { backgroundColor: "transparent", color: "var(--text)" },
  ".cm-scroller": { fontFamily: 'ui-monospace, "SF Mono", Menlo, monospace', fontSize: "12.5px", lineHeight: "1.5" },
  ".cm-content": { padding: "8px 10px", caretColor: "var(--text)" },
  "&.cm-focused": { outline: "none" },
  ".cm-gutters": { backgroundColor: "transparent", color: "var(--muted)", border: "none", borderRight: "1px solid var(--border)" },
  ".cm-activeLine, .cm-activeLineGutter": { backgroundColor: "transparent" },
  "&.cm-focused .cm-selectionBackground, .cm-selectionBackground, & ::selection": { backgroundColor: "var(--accent-bg)" },
  ".cm-cursor, .cm-dropCursor": { borderLeftColor: "var(--text)" },
  ".cm-lintRange-error": { textDecoration: "underline wavy var(--red)" },
  ".cm-tooltip": { backgroundColor: "var(--surface)", color: "var(--text)", border: "1px solid var(--border-strong)", borderRadius: "var(--radius-sm)", boxShadow: "0 6px 18px rgba(0,0,0,0.18)" },
  ".cm-diagnostic": { padding: "5px 9px", fontFamily: "system-ui, sans-serif", fontSize: "12px" },
  ".cm-diagnostic-error": { borderLeft: "3px solid var(--red)" },
});

interface Props {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  minHeight?: number;
  invalid?: boolean;
}

export function SqlEditor({ value, onChange, placeholder, minHeight = 160, invalid }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;

  // Create the editor once.
  useEffect(() => {
    if (!host.current) return;
    const state = EditorState.create({
      doc: value,
      extensions: [
        history(),
        keymap.of([...defaultKeymap, ...historyKeymap, indentWithTab]),
        EditorView.lineWrapping,
        sql({ dialect: PostgreSQL, upperCaseKeywords: false }),
        syntaxHighlighting(highlightStyle),
        linter(pgLint, { delay: 300 }),
        lintGutter(),
        cmPlaceholder(placeholder ?? ""),
        baseTheme,
        EditorView.theme({ ".cm-content, .cm-gutter": { minHeight: `${minHeight}px` } }),
        EditorView.updateListener.of((u) => {
          if (u.docChanged) onChangeRef.current(u.state.doc.toString());
        }),
      ],
    });
    const v = new EditorView({ state, parent: host.current });
    view.current = v;
    return () => {
      v.destroy();
      view.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Push external value changes (form reset, task reorder) into the editor
  // without clobbering the user's own edits.
  useEffect(() => {
    const v = view.current;
    if (v && value !== v.state.doc.toString()) {
      v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: value } });
    }
  }, [value]);

  return (
    <div
      ref={host}
      className="sql-editor"
      style={{
        border: `1px solid ${invalid ? "var(--red)" : "var(--border-strong)"}`,
        borderRadius: "var(--radius-sm)",
        background: "var(--surface)",
        overflow: "auto",
        resize: "vertical", // let the user drag it taller, like a textarea
      }}
    />
  );
}
