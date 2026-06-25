import { useQuery } from "@tanstack/react-query";
import { api } from "./api";
import { Login } from "./components/Login";
import { Shell } from "./components/Shell";

export function App() {
  const me = useQuery({ queryKey: ["me"], queryFn: api.me });

  if (me.isLoading) {
    return <div className="login-wrap muted">Loading…</div>;
  }
  if (me.error || !me.data) {
    return <Login />;
  }
  return <Shell user={me.data} />;
}
