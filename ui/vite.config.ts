import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    // Straight into the Go embed directory. emptyOutDir stays false so the
    // tracked dist/.gitkeep survives a build: //go:embed all:dist needs a
    // non-empty directory in a fresh clone. ship check (ui.embed) does the
    // stale-asset cleanup instead.
    outDir: "../backend/web/dist",
    emptyOutDir: false,
  },
  server: {
    host: "127.0.0.1",
    // BACKEND_API_TARGET: another server. Read off globalThis: the config is
    // type-checked without Node's types.
    proxy: {
      "/api":
        (
          globalThis as {
            process?: { env: Record<string, string | undefined> };
          }
        ).process?.env.BACKEND_API_TARGET ?? "http://127.0.0.1:8080",
    },
  },
  test: {
    environment: "jsdom",
    // Testing Library registers its automatic cleanup through the global
    // afterEach hook; without globals each render stacks on the previous
    // test's DOM.
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
    // Hang guards, not expectations: a test waits on what it asserts, and a
    // busy machine must not turn that wait red.
    testTimeout: 60_000,
    hookTimeout: 60_000,
    coverage: {
      provider: "v8",
      reporter: ["text-summary", "lcov"],
      reportsDirectory: "../coverage/ui",
      // Explicit, so an untested module is not silently invisible to the
      // ratio the gate reads.
      include: ["src/**/*.{ts,tsx}"],
      exclude: [
        "src/main.tsx",
        "src/test/**",
        "src/**/*.d.ts",
        "src/**/*.test.{ts,tsx}",
      ],
    },
  },
});
