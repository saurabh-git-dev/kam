// Runs before the web app is served, built or tested: without the generated API client, tsc and vite would fail on
// every import of it. It only looks; generating needs Go and Java, so pnpm generate does that.
import { existsSync } from "node:fs"

if (!existsSync(new URL("../src/generated/index.ts", import.meta.url))) {
  console.error("The API client is not generated. Run pnpm generate in ui/ (needs Go and Java).")
  process.exit(1)
}
