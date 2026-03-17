import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      // Proxy REST calls to avoid CORS issues in dev
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
      // Proxy WebSocket
      "/ws": {
        target:  "ws://localhost:8080",
        ws:      true,
        changeOrigin: true,
      },
    },
  },
});
