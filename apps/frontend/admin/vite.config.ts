import { fileURLToPath, URL } from "node:url";

import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// index.html and the footer show it; the deploy sets the release tag.
process.env.VITE_APP_VERSION ??= "dev";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "~": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: { port: 5174, strictPort: true },
  build: { target: "es2022", sourcemap: "hidden" },
});
