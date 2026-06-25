import type { ReactNode } from "react";

// Canonical pg_timetable resources — the scheduler this GUI manages. Centralized
// so links stay correct in one place. (pg_timetable's docs moved from
// readthedocs to GitHub Pages with v6; these are the URLs its own README uses.)
export const DOCS = {
  home: "https://cybertec-postgresql.github.io/pg_timetable/",
  gettingStarted: "https://cybertec-postgresql.github.io/pg_timetable/latest/basic_jobs/",
  builtinTasks: "https://cybertec-postgresql.github.io/pg_timetable/latest/components/",
  installation: "https://cybertec-postgresql.github.io/pg_timetable/latest/installation/",
  repo: "https://github.com/cybertec-postgresql/pg_timetable",
  product: "https://www.cybertec-postgresql.com/en/products/pg_timetable/",
} as const;

// A small, theme-aware external link to pg_timetable documentation.
export function DocLink({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer noopener"
      style={{ color: "var(--muted)", fontSize: "0.78rem", textDecoration: "none", fontWeight: 400 }}
    >
      {children} ↗
    </a>
  );
}
