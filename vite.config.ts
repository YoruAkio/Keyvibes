import { defineConfig } from "vite";

export default defineConfig({
  // The frontend lives in src/vite; `dist` feeds mygo's frontendDist.
  root: "src/vite",
  build: { outDir: "../../dist", emptyOutDir: true },
  server: {
    // The app loads this address during `mygo dev` (devUrl in mygo.json).
    port: 5173,
    strictPort: true,
    // The development app and the packaged builds are not the page's.
    watch: { ignored: ["**/.mygo/**", "**/build/**"] },
  },
});
