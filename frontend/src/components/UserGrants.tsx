import { useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../api";
import type { User } from "../types";

const ROLES = ["viewer", "operator", "admin"] as const;

export function UserGrants({ user, onClose }: { user: User; onClose: () => void }) {
  const qc = useQueryClient();
  const insts = useQuery({ queryKey: ["installations"], queryFn: api.installations });
  const grants = useQuery({ queryKey: ["grants", user.id], queryFn: () => api.userGrants(user.id) });

  const granted = new Map((grants.data ?? []).map((g) => [g.installation_id, g.role]));

  async function change(instId: number, value: string) {
    if (value === "") await api.deleteGrant(user.id, instId);
    else await api.setGrant(user.id, instId, value);
    // grants change the effective_role surfaced in the installations list too
    qc.invalidateQueries({ queryKey: ["grants", user.id] });
    qc.invalidateQueries({ queryKey: ["installations"] });
  }

  return (
    <div className="card grid" style={{ gap: 10 }}>
      <div className="row">
        <strong>Per-installation access · {user.email}</strong>
        <span className="muted small">global role: {user.role}</span>
        <span className="spacer" />
        <button className="btn btn-sm" onClick={onClose}>
          Close
        </button>
      </div>
      <div className="muted small">Grants only elevate — the effective role is the higher of the global role and the grant.</div>
      <table className="tbl">
        <thead>
          <tr>
            <th>Installation</th>
            <th>Granted role</th>
          </tr>
        </thead>
        <tbody>
          {(insts.data ?? []).map((i) => (
            <tr key={i.id}>
              <td>
                <strong>{i.name}</strong>
                {i.is_prod && (
                  <span className="pill warn" style={{ marginLeft: 8 }}>
                    prod
                  </span>
                )}
              </td>
              <td>
                <select
                  className="input"
                  style={{ width: 180 }}
                  value={granted.get(i.id) ?? ""}
                  onChange={(e) => change(i.id, e.target.value)}
                >
                  <option value="">— (global: {user.role})</option>
                  {ROLES.map((r) => (
                    <option key={r} value={r}>
                      {r}
                    </option>
                  ))}
                </select>
              </td>
            </tr>
          ))}
          {(insts.data ?? []).length === 0 && (
            <tr>
              <td colSpan={2} className="muted" style={{ padding: 16 }}>
                No installations.
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}
