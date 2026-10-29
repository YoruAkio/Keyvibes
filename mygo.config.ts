import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "keyvibes",
  identifier: "com.example.keyvibes",
  version: "0.1.4",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  // Go app package and where the generated TS client lives.
  main: "./src/go",
  bindings: "src/vite/mygo.ts",
  out: "build",
});
