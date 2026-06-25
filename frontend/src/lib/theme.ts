export type Theme = "auto" | "light" | "dark";

const KEY = "pgtt-theme";

export function getTheme(): Theme {
  const t = localStorage.getItem(KEY);
  return t === "light" || t === "dark" ? t : "auto";
}

// applyTheme sets data-theme on <html> ("auto" follows the OS) and persists it.
export function applyTheme(t: Theme) {
  const el = document.documentElement;
  if (t === "auto") el.removeAttribute("data-theme");
  else el.setAttribute("data-theme", t);
  localStorage.setItem(KEY, t);
}
