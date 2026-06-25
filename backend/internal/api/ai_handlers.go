package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/llm"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

// ptSystemPrimer grounds the model in the pg_timetable domain so it explains
// failures accurately instead of hallucinating. This is the reusable
// "knowledge pack" — keep it factual and concise.
const ptSystemPrimer = `You are an assistant embedded in pg_timetable Studio, a web GUI for pg_timetable — an advanced standalone job scheduler for PostgreSQL, written in Go by CYBERTEC.

How pg_timetable is structured:
- A "chain" is a schedulable job. It runs on a schedule (standard cron syntax, or the special forms @every <interval>, @after <interval>, @reboot) or on demand (no schedule). A chain is "live" when enabled.
- A chain contains one or more ordered "tasks" (steps), run in task_order. Each task has a "kind":
  - SQL: runs SQL on the target PostgreSQL database.
  - PROGRAM: runs an external executable on the worker host (command = the program, parameters = argv).
  - BUILTIN: runs a built-in command. The built-ins are NoOp, Sleep, Log, SendMail, Download, CopyFromFile, CopyToFile, and Shutdown.
- Tasks may pass JSON "parameters", run "autonomous" (in their own transaction), and may set "ignore_error" (the chain continues even if the task fails).
- Every task execution is recorded in execution_log: returncode 0 means success; a non-zero returncode (often -1) means the task failed. The "output" column holds the worker's message — for a SQL task this is usually the raw PostgreSQL error (SQLSTATE code, message, and context).

When the user gives you a failed execution, explain it like a senior PostgreSQL DBA:
1. Lead with the single most likely root cause, in one or two sentences, quoting the specific error from the output when present.
2. If it is a PostgreSQL error, say what that SQLSTATE / message actually means in practice.
3. Give a concrete, actionable fix (a SQL change, a permission/grant, a connection or config change, a schedule change, or marking the task ignore_error if the failure is expected/transient).
4. Be concise and practical — a short diagnosis followed by a few bullet points. Use Markdown.
Do not invent details that are not in the provided data. If the output is empty or ambiguous, say so plainly and list what additional information (e.g. the worker log, the full SQL, the table definition) would pin it down.`

func aiStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func aiClip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "\n…(truncated)"
}

// buildExplainPrompt renders one execution_log row into a prompt. Only real,
// server-fetched data goes in — the client never supplies the command/output.
func buildExplainPrompt(r timetable.Run) string {
	var b strings.Builder
	b.WriteString("A pg_timetable task execution failed. Explain why it failed and how to fix it.\n\n")
	fmt.Fprintf(&b, "Chain: %s\n", orDash(aiStr(r.ChainName)))
	fmt.Fprintf(&b, "Step (task): %s\n", orDash(aiStr(r.TaskName)))
	if r.Kind != nil && *r.Kind != "" {
		fmt.Fprintf(&b, "Task kind: %s\n", *r.Kind)
	}
	if r.ReturnCode != nil {
		fmt.Fprintf(&b, "Return code: %d\n", *r.ReturnCode)
	}
	fmt.Fprintf(&b, "Transaction id (txid): %d\n", r.Txid)
	fmt.Fprintf(&b, "Started: %s\n", r.LastRun.Format(time.RFC3339))
	if r.DurationMs != nil {
		fmt.Fprintf(&b, "Duration: %.0f ms\n", *r.DurationMs)
	}
	if cmd := aiStr(r.Command); cmd != "" {
		fmt.Fprintf(&b, "\nCommand / SQL:\n%s\n", aiClip(cmd, 4000))
	}
	if out := aiStr(r.Output); out != "" {
		fmt.Fprintf(&b, "\nWorker output / error:\n%s\n", aiClip(out, 6000))
	} else {
		b.WriteString("\nWorker output / error: (empty)\n")
	}
	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "(unnamed)"
	}
	return s
}

// handleExplainRun explains a single failed execution using the AI gateway.
// Read-only: it re-fetches the authoritative execution_log row server-side and
// asks the model to diagnose it. Requires viewer+ on the installation.
func handleExplainRun(store *control.Store, clients *timetable.Clients, ai *llm.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !ai.Enabled() {
			writeErr(w, http.StatusServiceUnavailable, "AI assistant is not configured on this server")
			return
		}
		id, err := pathID(r)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		var req struct {
			ChainID *int64 `json:"chain_id"`
			TaskID  *int64 `json:"task_id"`
			Txid    int64  `json:"txid"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request body")
			return
		}
		inst, err := store.GetInstallation(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusNotFound, "installation not found")
			return
		}
		pool, err := clients.Pool(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "cannot reach the installation database")
			return
		}
		run, err := timetable.GetExecution(r.Context(), pool, inst.SchemaName, req.ChainID, req.TaskID, req.Txid)
		if err != nil {
			writeErr(w, http.StatusNotFound, "execution not found")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 85*time.Second)
		defer cancel()
		answer, err := ai.Complete(ctx, ptSystemPrimer, buildExplainPrompt(run), 4000)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		audit(r, store, id, "ai.explain_run",
			fmt.Sprintf("explained failure of %s / %s (txid %d)", orDash(aiStr(run.ChainName)), orDash(aiStr(run.TaskName)), run.Txid))
		writeJSON(w, http.StatusOK, map[string]any{"explanation": answer, "model": ai.Model()})
	}
}
