// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
import { defineConfig } from "../../src/factorforge/operations/console/web/node_modules/vitest/dist/config.js";
import { fileURLToPath } from "node:url";
const root = fileURLToPath(new URL("../..", import.meta.url));
export default defineConfig({
  root,
  test: { include: ["tests/web/*.test.ts"], environment: "node" },
  resolve: {
    alias: {
      react: fileURLToPath(
        new URL(
          "../../src/factorforge/operations/console/web/node_modules/react",
          import.meta.url,
        ),
      ),
      "lightweight-charts": fileURLToPath(
        new URL(
          "../../src/factorforge/operations/console/web/node_modules/lightweight-charts/dist/lightweight-charts.production.mjs",
          import.meta.url,
        ),
      ),
    },
  },
});
