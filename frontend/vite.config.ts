import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";

// https://vitejs.dev/config/
export default defineConfig(({mode}) => ({
  base: mode === 'electron' ? './' : '/',
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: mode === 'electron' ? [vue()] : [vue(), wails("./bindings")],
  build: mode === 'electron' ? {outDir:'dist-electron',rollupOptions:{input:{main:'index.html',hud:'hud.html'}}} : undefined,
}));
