package timetable

import (
	"fmt"
	"strconv"
	"strings"
)

func sqlStr(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func sqlBool(b bool) string  { return strconv.FormatBool(b) }
func sqlStrPtr(p *string) string {
	if p == nil || *p == "" {
		return "NULL"
	}
	return sqlStr(*p)
}
func sqlIntPtr(p *int) string {
	if p == nil {
		return "NULL"
	}
	return strconv.Itoa(*p)
}

// ExportChainSQL renders a chain as a runnable psql script: a DO block of
// INSERTs into schema.chain/task/parameter that recreates it. It mirrors the
// exact columns CreateChain writes, so it round-trips against the same target
// (pg_timetable keeps chains as table rows — this is its native form).
func ExportChainSQL(schema string, spec ChainSpec) string {
	chain := tbl(schema, "chain")
	task := tbl(schema, "task")
	parameter := tbl(schema, "parameter")

	var b strings.Builder
	fmt.Fprintf(&b, "-- pg_timetable Studio export · chain %s\n", spec.ChainName)
	b.WriteString("-- Apply with: psql \"<dsn>\" -f <file>.sql\n")
	b.WriteString("DO $$\nDECLARE\n  v_chain bigint;\n  v_task  bigint;\nBEGIN\n")
	fmt.Fprintf(&b, "  INSERT INTO %s (chain_name, run_at, max_instances, timeout, live, self_destruct, exclusive_execution, client_name, on_error)\n", chain)
	fmt.Fprintf(&b, "  VALUES (%s, %s, %s, %d, %s, %s, %s, %s, %s)\n  RETURNING chain_id INTO v_chain;\n",
		sqlStr(spec.ChainName), sqlStrPtr(spec.RunAt), sqlIntPtr(spec.MaxInstances), spec.Timeout,
		sqlBool(spec.Live), sqlBool(spec.SelfDestruct), sqlBool(spec.ExclusiveExecution),
		sqlStrPtr(spec.ClientName), sqlStrPtr(spec.OnError))

	for i, t := range spec.Tasks {
		kind := t.Kind
		if kind == "" {
			kind = "SQL"
		}
		fmt.Fprintf(&b, "\n  INSERT INTO %s (chain_id, task_order, task_name, kind, command, run_as, database_connection, ignore_error, autonomous, timeout)\n", task)
		fmt.Fprintf(&b, "  VALUES (v_chain, %d, %s, %s, %s, %s, %s, %s, %s, %d)\n  RETURNING task_id INTO v_task;\n",
			(i+1)*10, sqlStrPtr(t.TaskName), sqlStr(kind), sqlStr(t.Command),
			sqlStrPtr(t.RunAs), sqlStrPtr(t.DatabaseConnection), sqlBool(t.IgnoreError), sqlBool(t.Autonomous), t.Timeout)
		order := 0
		for _, p := range t.Parameters {
			if len(p.Value) == 0 {
				continue
			}
			order++
			fmt.Fprintf(&b, "  INSERT INTO %s (task_id, order_id, value) VALUES (v_task, %d, %s::jsonb);\n",
				parameter, order, sqlStr(string(p.Value)))
		}
	}
	b.WriteString("END $$;\n")
	return b.String()
}
