import react from "@vitejs/plugin-react"
import { defineConfig } from "vitest/config"

// Component tests run in jsdom and sit next to what they test. The older checks in tests/*.test.mjs run under node --test.
export default defineConfig({
    plugins: [react()],
    test: {
        environment: "jsdom",
        pool: "vmThreads",
        include: ["packages/components/src/**/*.test.tsx", "src/**/*.test.{ts,tsx}"],
        setupFiles: ["./vitest.setup.ts"],
    },
})
