import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "Keyvibes",
  identifier: "com.example.keyvibes",
  version: "0.5.4",
  updates: {
    publicKey: "2/sqti0GxDz+owYJMY8z18rhDdFnIRrwZ0cRVM7F+m4=",
    github: process.env.GITHUB_REPOSITORY || "YoruAkio/Keyvibes",
    privateKey: "~/.config/mygo/update-keys/mygo-update.key",
  },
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
