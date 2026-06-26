import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The build is written into the Go module so it can be embedded via go:embed.
// In dev, `npm run dev` proxies API calls to the Go server on :8088.
export default defineConfig({
  plugins: [react()],
  // @supabase/pg-parser ships its own WASM and locates it via import.meta.url.
  // Keep it out of esbuild's dep pre-bundling so that URL resolves correctly in
  // dev (otherwise the .wasm request falls through to the SPA and returns HTML).
  optimizeDeps: { exclude: ["@supabase/pg-parser"] },
  build: {
    outDir: "../backend/internal/web/dist",
    emptyOutDir: true,
  },
  server: {
    proxy: {
      "/api": "http://localhost:8088",
      "/health": "http://localhost:8088",
    },
  },
});
