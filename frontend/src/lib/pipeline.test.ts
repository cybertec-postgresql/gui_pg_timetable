import { describe, it, expect } from "vitest";
import { buildPipeline, describeSchedule, kindColor } from "./pipeline";
import type { ChainDetail } from "../types";

const demoEtl: ChainDetail = {
  chain_id: 1, chain_name: "demo-etl", run_at: "@every 5 minutes", max_instances: null,
  timeout: 0, live: true, self_destruct: false, exclusive_execution: false,
  client_name: null, on_error: "SELECT pg_notify('etl','chain failed')",
  tasks: [
    { task_id: 1, task_order: 10, task_name: "announce", kind: "BUILTIN", command: "Log", run_as: null, database_connection: null, ignore_error: false, autonomous: false, timeout: 0, parameters: [{ order_id: 1, value: "demo-etl started" }] },
    { task_id: 2, task_order: 20, task_name: "aggregate", kind: "SQL", command: "SELECT count(*) FROM pg_class", run_as: null, database_connection: null, ignore_error: false, autonomous: false, timeout: 0, parameters: [] },
    { task_id: 3, task_order: 30, task_name: "cooldown", kind: "BUILTIN", command: "Sleep", run_as: null, database_connection: null, ignore_error: true, autonomous: false, timeout: 0, parameters: [{ order_id: 1, value: 2 }] },
  ],
};

describe("buildPipeline", () => {
  it("maps tasks in order with derived props", () => {
    const m = buildPipeline(demoEtl);
    expect(m.steps.map((s) => s.kind)).toEqual(["BUILTIN", "SQL", "BUILTIN"]);
    expect(m.hasOnError).toBe(true);
    expect(m.scheduleKind).toBe("every");
    expect(m.scheduleLabel).toBe("Every 5 minutes");
  });

  it("computes rollback ability (only non-autonomous SQL rolls back)", () => {
    const m = buildPipeline(demoEtl);
    expect(m.steps[0].canRollback).toBe(false); // BUILTIN
    expect(m.steps[1].canRollback).toBe(true); // SQL
  });

  it("reflects per-step error policy and parameter counts", () => {
    const m = buildPipeline(demoEtl);
    expect(m.steps[0].onErrorLabel).toBe("stop chain");
    expect(m.steps[2].onErrorLabel).toBe("continue on error");
    expect(m.steps[0].paramCount).toBe(1);
    expect(m.steps[1].paramCount).toBe(0);
  });
});

describe("describeSchedule", () => {
  it("classifies every schedule kind", () => {
    expect(describeSchedule(null).kind).toBe("ondemand");
    expect(describeSchedule("@reboot").kind).toBe("reboot");
    expect(describeSchedule("@after 5 minutes").kind).toBe("after");
    expect(describeSchedule("0 2 * * *")).toEqual({ label: "0 2 * * *", kind: "cron" });
  });
});

describe("kindColor", () => {
  it("maps known kinds and falls back", () => {
    expect(kindColor("SQL")).toContain("--sql");
    expect(kindColor("BUILTIN")).toContain("--builtin");
    expect(kindColor("zzz")).toContain("--muted");
  });
});
